package tg

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

type VerifyItemInput struct {
	AssetID string `json:"asset_id"`
	RefID   string `json:"ref_id"`
	Locator string `json:"locator"`
	Name    string `json:"name"`
}

type VerifyMissingItem struct {
	AssetID string `json:"asset_id"`
	RefID   string `json:"ref_id"`
	Reason  string `json:"reason"`
}

type VerifyUncertainItem struct {
	AssetID string `json:"asset_id"`
	Name    string `json:"name"`
	Code    string `json:"code"`
	Reason  string `json:"reason"`
}

type VerifyResult struct {
	Checked     int                   `json:"checked"`
	Alive       []string              `json:"alive"`
	Missing     []VerifyMissingItem   `json:"missing"`
	Uncertain   []VerifyUncertainItem `json:"uncertain"`
	Aborted     bool                  `json:"aborted"`
	AbortReason string                `json:"abort_reason,omitempty"`
}

func parseTGRef(refID string) (int64, int, bool) {
	parts := strings.Split(strings.TrimSpace(refID), ":")
	if len(parts) != 3 || parts[0] != "tg" {
		return 0, 0, false
	}
	peerID, err1 := strconv.ParseInt(parts[1], 10, 64)
	msgID, err2 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || peerID == 0 || msgID <= 0 {
		return 0, 0, false
	}
	return peerID, msgID, true
}

func isTGAuthOrFloodErr(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	u := strings.ToUpper(err.Error())
	switch {
	case strings.Contains(u, "FLOOD_WAIT") || strings.Contains(u, "SLOWMODE_WAIT"):
		return "rate_limited", true
	case strings.Contains(u, "AUTH_KEY_UNREGISTERED") || strings.Contains(u, "SESSION_REVOKED") || strings.Contains(u, "SESSION_EXPIRED") || strings.Contains(u, "USER_DEACTIVATED"):
		return "auth_error", true
	default:
		return "", false
	}
}

func isTGChannelGoneErr(err error) bool {
	if err == nil {
		return false
	}
	u := strings.ToUpper(err.Error())
	return strings.Contains(u, "CHANNEL_PRIVATE") ||
		strings.Contains(u, "CHANNEL_INVALID") ||
		strings.Contains(u, "CHANNEL_BANNED") ||
		strings.Contains(u, "PEER_ID_INVALID")
}

// VerifySources performs throttled, batched MTProto existence checks grouped by peer_id.
// Never triggers high-frequency polling; aborts immediately on FLOOD_WAIT or session revocation.
func (s *SessionClient) VerifySources(ctx context.Context, items []VerifyItemInput) (VerifyResult, error) {
	res := VerifyResult{
		Alive:     []string{},
		Missing:   []VerifyMissingItem{},
		Uncertain: []VerifyUncertainItem{},
	}
	if len(items) == 0 {
		return res, nil
	}

	type groupedItem struct {
		item   VerifyItemInput
		peerID int64
		msgID  int
	}
	byPeer := make(map[int64][]groupedItem)
	var peerOrder []int64
	for _, it := range items {
		pid, mid, ok := parseTGRef(it.RefID)
		if !ok {
			res.Uncertain = append(res.Uncertain, VerifyUncertainItem{
				AssetID: it.AssetID, Name: it.Name, Code: "invalid_ref", Reason: "无法解析 Telegram 消息引用",
			})
			continue
		}
		if _, exists := byPeer[pid]; !exists {
			peerOrder = append(peerOrder, pid)
		}
		byPeer[pid] = append(byPeer[pid], groupedItem{item: it, peerID: pid, msgID: mid})
	}
	if len(peerOrder) == 0 {
		return res, nil
	}

	cache := s.loadChatCache()
	byPeerCache := make(map[int64]chatCacheEntry, len(cache))
	for _, c := range cache {
		byPeerCache[c.PeerID] = c
	}

	err := s.run(ctx, func(runCtx context.Context, client *telegram.Client) error {
		// 1. Confirm account session itself is alive before judging any channel/message.
		if _, selfErr := client.Self(runCtx); selfErr != nil {
			res.Aborted = true
			res.AbortReason = "Telegram 登录态已失效或网络不通，已中止检测：" + selfErr.Error()
			for _, pid := range peerOrder {
				for _, g := range byPeer[pid] {
					res.Uncertain = append(res.Uncertain, VerifyUncertainItem{
						AssetID: g.item.AssetID, Name: g.item.Name, Code: "auth_error", Reason: res.AbortReason,
					})
				}
			}
			return nil
		}

		const batchSize = 50
		batchesDone := 0

		for pIdx, pid := range peerOrder {
			group := byPeer[pid]
			entry, hasEntry := byPeerCache[pid]
			if !hasEntry {
				for _, g := range group {
					res.Uncertain = append(res.Uncertain, VerifyUncertainItem{
						AssetID: g.item.AssetID, Name: g.item.Name, Code: "cache_missing", Reason: "未在已加入群列表中找到该会话（请先在 CineGram 刷新群列表）",
					})
				}
				continue
			}

			for start := 0; start < len(group); start += batchSize {
				if batchesDone > 0 {
					select {
					case <-runCtx.Done():
						res.Aborted = true
						res.AbortReason = "检测超时或已取消"
						for _, remPID := range peerOrder[pIdx:] {
							for _, g := range byPeer[remPID] {
								res.Uncertain = append(res.Uncertain, VerifyUncertainItem{
									AssetID: g.item.AssetID, Name: g.item.Name, Code: "timeout", Reason: res.AbortReason,
								})
							}
						}
						return nil
					case <-time.After(2 * time.Second):
					}
				}
				batchesDone++

				end := start + batchSize
				if end > len(group) {
					end = len(group)
				}
				chunk := group[start:end]
				inputIDs := make([]tg.InputMessageClass, 0, len(chunk))
				for _, g := range chunk {
					inputIDs = append(inputIDs, &tg.InputMessageID{ID: g.msgID})
				}

				var rawRes tg.MessagesMessagesClass
				var rpcErr error
				if entry.Kind == "channel" || entry.Kind == "supergroup" {
					rawRes, rpcErr = client.API().ChannelsGetMessages(runCtx, &tg.ChannelsGetMessagesRequest{
						Channel: &tg.InputChannel{ChannelID: entry.PeerID, AccessHash: entry.AccessHash},
						ID:      inputIDs,
					})
				} else {
					rawRes, rpcErr = client.API().MessagesGetMessages(runCtx, inputIDs)
				}

				if rpcErr != nil {
					if code, fatal := isTGAuthOrFloodErr(rpcErr); fatal {
						res.Aborted = true
						res.AbortReason = fmt.Sprintf("触发 Telegram 保护中止（%s）：%s", code, rpcErr.Error())
						for _, remPID := range peerOrder[pIdx:] {
							for _, g := range byPeer[remPID] {
								res.Uncertain = append(res.Uncertain, VerifyUncertainItem{
									AssetID: g.item.AssetID, Name: g.item.Name, Code: code, Reason: res.AbortReason,
								})
							}
						}
						return nil
					}
					if isTGChannelGoneErr(rpcErr) {
						for _, g := range group[start:] {
							res.Checked++
							res.Missing = append(res.Missing, VerifyMissingItem{
								AssetID: g.item.AssetID, RefID: g.item.RefID, Reason: "已退群、无权访问或频道已封禁",
							})
						}
						break
					}
					for _, g := range chunk {
						res.Uncertain = append(res.Uncertain, VerifyUncertainItem{
							AssetID: g.item.AssetID, Name: g.item.Name, Code: "unreachable", Reason: rpcErr.Error(),
						})
					}
					continue
				}

				aliveMsgIDs := make(map[int]bool)
				var msgs []tg.MessageClass
				switch m := rawRes.(type) {
				case *tg.MessagesMessages:
					msgs = m.Messages
				case *tg.MessagesMessagesSlice:
					msgs = m.Messages
				case *tg.MessagesChannelMessages:
					msgs = m.Messages
				}
				for _, mc := range msgs {
					if msg, ok := mc.(*tg.Message); ok && msg.Media != nil {
						aliveMsgIDs[msg.ID] = true
					}
				}
				for _, g := range chunk {
					res.Checked++
					if aliveMsgIDs[g.msgID] {
						res.Alive = append(res.Alive, g.item.AssetID)
					} else {
						res.Missing = append(res.Missing, VerifyMissingItem{
							AssetID: g.item.AssetID, RefID: g.item.RefID, Reason: "Telegram 原消息或媒体已被删除",
						})
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		res.Aborted = true
		res.AbortReason = err.Error()
		for _, pid := range peerOrder {
			for _, g := range byPeer[pid] {
				res.Uncertain = append(res.Uncertain, VerifyUncertainItem{
					AssetID: g.item.AssetID, Name: g.item.Name, Code: "unreachable", Reason: err.Error(),
				})
			}
		}
	}
	return res, nil
}
