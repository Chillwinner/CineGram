package tg

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/telegram/dcs"
	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	qrcode "github.com/skip2/go-qrcode"
	"golang.org/x/net/proxy"

	"github.com/Chillwinner/CineGram/internal/cinevec"
	"github.com/Chillwinner/CineGram/internal/protocol"
)

var hashtagRe = regexp.MustCompile(`#([\p{L}\p{N}_]{1,32})`)
var tmeLinkRe = regexp.MustCompile(`https?://(?:t\.me|telegram\.me)/(?:c/(\d+)|([A-Za-z0-9_]+))/(\d+)`)

type SessionClient struct {
	Cfg          protocol.Config
	sharedClient *telegram.Client
}

func NewSessionClient(cfg protocol.Config) *SessionClient {
	return &SessionClient{Cfg: cfg}
}

func (s *SessionClient) sessionPath() string {
	return filepath.Join(s.Cfg.DataDir, "session.json")
}

func (s *SessionClient) qrTokenPath() string {
	return filepath.Join(s.Cfg.DataDir, "qr_pending.json")
}

func dialHTTPConnect(ctx context.Context, proxyHost, targetAddr string, user *url.Userinfo) (net.Conn, error) {
	d := &net.Dialer{Timeout: 8 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", proxyHost)
	if err != nil {
		return nil, err
	}
	req := &http.Request{
		Method: http.MethodConnect,
		URL:    &url.URL{Opaque: targetAddr},
		Host:   targetAddr,
		Header: make(http.Header),
	}
	if user != nil {
		pwd, _ := user.Password()
		cred := base64.StdEncoding.EncodeToString([]byte(user.Username() + ":" + pwd))
		req.Header.Set("Proxy-Authorization", "Basic "+cred)
	}
	if err := req.Write(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_ = conn.Close()
		return nil, fmt.Errorf("HTTP proxy CONNECT failed: %s", resp.Status)
	}
	return conn, nil
}

func (s *SessionClient) resolveProxyURL() string {
	if s.Cfg.ProxyURL != "" {
		raw := strings.TrimSpace(s.Cfg.ProxyURL)
		if !strings.Contains(raw, "://") {
			return "http://" + raw
		}
		return raw
	}
	for _, k := range []string{"ALL_PROXY", "HTTPS_PROXY", "HTTP_PROXY", "all_proxy", "https_proxy", "http_proxy"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return detectSystemProxy()
}

func (s *SessionClient) buildOptions() telegram.Options {
	opts := telegram.Options{
		SessionStorage: &telegram.FileSessionStorage{Path: s.sessionPath()},
		DialTimeout:    8 * time.Second,
	}
	proxyURL := s.resolveProxyURL()
	if proxyURL != "" {
		if u, err := url.Parse(proxyURL); err == nil {
			switch strings.ToLower(u.Scheme) {
			case "socks5", "socks5h":
				var authObj *proxy.Auth
				if u.User != nil {
					pwd, _ := u.User.Password()
					authObj = &proxy.Auth{User: u.User.Username(), Password: pwd}
				}
				if dialer, err := proxy.SOCKS5("tcp", u.Host, authObj, &net.Dialer{Timeout: 8 * time.Second}); err == nil {
					opts.Resolver = dcs.Plain(dcs.PlainOptions{
						Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
							return dialer.Dial(network, addr)
						},
					})
				}
			case "http", "https":
				proxyHost := u.Host
				user := u.User
				opts.Resolver = dcs.Plain(dcs.PlainOptions{
					Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
						return dialHTTPConnect(ctx, proxyHost, addr, user)
					},
				})
			}
		}
	}
	return opts
}

func (s *SessionClient) run(ctx context.Context, fn func(ctx context.Context, client *telegram.Client) error) error {
	if s.sharedClient != nil {
		return fn(ctx, s.sharedClient)
	}
	client := telegram.NewClient(s.Cfg.TGAppID, s.Cfg.TGAppHash, s.buildOptions())
	return client.Run(ctx, func(ctx context.Context) error {
		return fn(ctx, client)
	})
}

func (s *SessionClient) accountPath() string {
	return filepath.Join(s.Cfg.DataDir, "account.txt")
}

func (s *SessionClient) saveAccount(acc string) {
	if strings.TrimSpace(acc) != "" {
		_ = os.WriteFile(s.accountPath(), []byte(strings.TrimSpace(acc)), 0o600)
	}
}

func (s *SessionClient) AuthLogout(ctx context.Context) (map[string]any, error) {
	// Best-effort remote logout with short timeout, then always wipe local session & cache
	lctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_ = s.run(lctx, func(ctx context.Context, client *telegram.Client) error {
		_, err := client.API().AuthLogOut(ctx)
		return err
	})
	_ = os.Remove(s.sessionPath())
	_ = os.Remove(s.accountPath())
	_ = os.Remove(s.chatCachePath())
	_ = os.Remove(s.qrTokenPath())
	return map[string]any{"authenticated": false}, nil
}

func (s *SessionClient) AuthStatus(ctx context.Context) (map[string]any, error) {
	raw, err := os.ReadFile(s.sessionPath())
	if err != nil || len(raw) < 64 {
		return map[string]any{"authenticated": false}, nil
	}
	var parsed map[string]any
	if json.Unmarshal(raw, &parsed) != nil {
		return map[string]any{"authenticated": false}, nil
	}
	// Check gotd session JSON has non-empty Data.AuthKey -> instant 0ms login check without hitting Telegram on every page refresh!
	if dataObj, ok := parsed["Data"].(map[string]any); ok {
		if ak, ok2 := dataObj["AuthKey"].(string); ok2 && len(ak) > 20 {
			acc := "Telegram"
			if b, err := os.ReadFile(s.accountPath()); err == nil && strings.TrimSpace(string(b)) != "" {
				acc = strings.TrimSpace(string(b))
			}
			return map[string]any{"authenticated": true, "account": acc}, nil
		}
	}
	return map[string]any{"authenticated": false}, nil
}

func (s *SessionClient) AuthQRLogin(ctx context.Context) error {
	qctx, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()

	dispatcher := tg.NewUpdateDispatcher()
	loggedIn := qrlogin.OnLoginToken(dispatcher)
	opts := s.buildOptions()
	opts.UpdateHandler = dispatcher

	client := telegram.NewClient(s.Cfg.TGAppID, s.Cfg.TGAppHash, opts)
	return client.Run(qctx, func(ctx context.Context) error {
		st, err := client.Auth().Status(ctx)
		if err == nil && st.Authorized {
			acc := "Telegram"
			if st.User != nil && st.User.Username != "" {
				acc = "@" + st.User.Username
			}
			protocol.EmitResult(map[string]any{"authenticated": true, "account": acc})
			return nil
		}

		protocol.EmitProgress(0.15, "正在向 Telegram 请求登录二维码...")
		qr := qrlogin.NewQR(client.API(), s.Cfg.TGAppID, s.Cfg.TGAppHash, qrlogin.Options{
			Migrate: client.MigrateTo,
		})
		authorization, err := qr.Auth(ctx, loggedIn, func(ctx context.Context, token qrlogin.Token) error {
			pngBytes, encErr := qrcode.Encode(token.URL(), qrcode.Medium, 256)
			if encErr != nil {
				return encErr
			}
			protocol.EmitProgress(0.5, "等待手机 Telegram 扫码确认（每 25 秒自动刷新防过期）...")
			protocol.EmitResult(map[string]any{
				"authenticated": false,
				"qr_data_url":   "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes),
				"message":       "请用手机 Telegram 扫描二维码，扫完自动登录",
			})
			return nil
		})
		if err != nil {
			if tgerr.Is(err, "SESSION_PASSWORD_NEEDED") {
				protocol.EmitProgress(0.85, "该账号开启了两步验证，请输入 2FA 密码")
				protocol.EmitResult(map[string]any{
					"authenticated": false,
					"need_2fa":      true,
					"message":       "扫码已通过，请输入 Telegram 两步验证（2FA）密码完成登录",
				})
				return nil
			}
			return err
		}
		acc := "Telegram"
		if authorization != nil {
			if u, ok := authorization.User.(*tg.User); ok {
				if u.Username != "" {
					acc = "@" + u.Username
				} else if u.FirstName != "" {
					acc = u.FirstName
				}
			}
		}
		s.saveAccount(acc)
		protocol.EmitProgress(1.0, "登录成功: "+acc)
		protocol.EmitResult(map[string]any{"authenticated": true, "account": acc})
		return nil
	})
}

func (s *SessionClient) Auth2FAVerify(ctx context.Context, password string) (map[string]any, error) {
	var out map[string]any
	err := s.run(ctx, func(ctx context.Context, client *telegram.Client) error {
		authRes, err := client.Auth().Password(ctx, password)
		if err != nil {
			return err
		}
		acc := "Telegram"
		if authRes != nil {
			if u, ok := authRes.User.(*tg.User); ok && u.Username != "" {
				acc = "@" + u.Username
			}
		}
		out = map[string]any{"authenticated": true, "account": acc}
		return nil
	})
	return out, err
}

func (s *SessionClient) AuthQRStart(ctx context.Context) (map[string]any, error) {
	qctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var out map[string]any
	err := s.run(qctx, func(ctx context.Context, client *telegram.Client) error {
		res, err := client.API().AuthExportLoginToken(ctx, &tg.AuthExportLoginTokenRequest{
			APIID:   s.Cfg.TGAppID,
			APIHash: s.Cfg.TGAppHash,
		})
		if err != nil {
			return err
		}
		switch v := res.(type) {
		case *tg.AuthLoginToken:
			b64 := base64.RawURLEncoding.EncodeToString(v.Token)
			loginURL := "tg://login?token=" + b64
			pngBytes, err := qrcode.Encode(loginURL, qrcode.Medium, 256)
			if err != nil {
				return err
			}
			_ = os.WriteFile(s.qrTokenPath(), v.Token, 0o600)
			out = map[string]any{
				"authenticated": false,
				"qr_data_url":   "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes),
				"expires":       v.Expires,
			}
		case *tg.AuthLoginTokenSuccess:
			out = map[string]any{"authenticated": true, "account": "Telegram"}
		default:
			return fmt.Errorf("收到未知登录响应类型")
		}
		return nil
	})
	return out, err
}

func (s *SessionClient) AuthQRPoll(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := s.run(ctx, func(ctx context.Context, client *telegram.Client) error {
		res, err := client.API().AuthExportLoginToken(ctx, &tg.AuthExportLoginTokenRequest{
			APIID:   s.Cfg.TGAppID,
			APIHash: s.Cfg.TGAppHash,
		})
		if err != nil {
			return err
		}
		switch v := res.(type) {
		case *tg.AuthLoginTokenSuccess:
			_ = os.Remove(s.qrTokenPath())
			out = map[string]any{"authenticated": true, "account": "Telegram"}
		case *tg.AuthLoginTokenMigrateTo:
			imp, err := client.API().AuthImportLoginToken(ctx, v.Token)
			if err != nil {
				return err
			}
			if _, ok := imp.(*tg.AuthLoginTokenSuccess); ok {
				_ = os.Remove(s.qrTokenPath())
				out = map[string]any{"authenticated": true, "account": "Telegram"}
				return nil
			}
			out = map[string]any{"authenticated": false, "message": "请在手机端确认登录后再点确认"}
		case *tg.AuthLoginToken:
			b64 := base64.RawURLEncoding.EncodeToString(v.Token)
			pngBytes, _ := qrcode.Encode("tg://login?token="+b64, qrcode.Medium, 256)
			out = map[string]any{
				"authenticated": false,
				"qr_data_url":   "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes),
				"message":       "尚未完成扫码确认，请用手机 Telegram 扫描二维码后重试",
			}
		}
		return nil
	})
	return out, err
}

func (s *SessionClient) AuthPhoneSend(ctx context.Context, phone string) (map[string]any, error) {
	var out map[string]any
	err := s.run(ctx, func(ctx context.Context, client *telegram.Client) error {
		sent, err := client.Auth().SendCode(ctx, phone, auth.SendCodeOptions{})
		if err != nil {
			return err
		}
		sc, ok := sent.(*tg.AuthSentCode)
		if !ok {
			return fmt.Errorf("验证码发送响应异常")
		}
		out = map[string]any{
			"authenticated":   false,
			"need_code":       true,
			"phone_code_hash": sc.PhoneCodeHash,
		}
		return nil
	})
	return out, err
}

func (s *SessionClient) AuthPhoneVerify(ctx context.Context, phone, code, password, hash string) (map[string]any, error) {
	var out map[string]any
	err := s.run(ctx, func(ctx context.Context, client *telegram.Client) error {
		_, err := client.Auth().SignIn(ctx, phone, code, hash)
		if errors.Is(err, auth.ErrPasswordAuthNeeded) {
			if password == "" {
				out = map[string]any{"authenticated": false, "need_2fa": true, "phone_code_hash": hash}
				return nil
			}
			if _, err = client.Auth().Password(ctx, password); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		out = map[string]any{"authenticated": true, "account": phone}
		return nil
	})
	return out, err
}

type chatCacheEntry struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Username   string `json:"username,omitempty"`
	Kind       string `json:"kind"`
	AccessHash int64  `json:"access_hash,omitempty"`
	PeerID     int64  `json:"peer_id"`
}

var chatCacheMu sync.RWMutex

func (s *SessionClient) chatCachePath() string {
	return filepath.Join(s.Cfg.DataDir, "chats_cache.json")
}

func (s *SessionClient) saveChatCache(entries []chatCacheEntry) {
	b, _ := json.Marshal(entries)
	chatCacheMu.Lock()
	defer chatCacheMu.Unlock()
	_ = writeFileAtomic(s.chatCachePath(), b, 0o600)
}

func (s *SessionClient) loadChatCache() map[string]chatCacheEntry {
	out := make(map[string]chatCacheEntry)
	chatCacheMu.RLock()
	b, err := os.ReadFile(s.chatCachePath())
	chatCacheMu.RUnlock()
	if err != nil {
		return out
	}
	var list []chatCacheEntry
	if json.Unmarshal(b, &list) == nil {
		for _, c := range list {
			out[c.ID] = c
		}
	}
	return out
}

func (s *SessionClient) ListChats(ctx context.Context, forceRefresh bool) (map[string]any, error) {
	if !forceRefresh {
		if b, err := os.ReadFile(s.chatCachePath()); err == nil && len(b) > 4 {
			var cached []chatCacheEntry
			if json.Unmarshal(b, &cached) == nil && len(cached) > 0 {
				return map[string]any{"chats": cached, "cached": true}, nil
			}
		}
	}
	var entries []chatCacheEntry
	err := s.run(ctx, func(ctx context.Context, client *telegram.Client) error {
		res, err := client.API().MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
			OffsetPeer: &tg.InputPeerEmpty{},
			Limit:      100,
		})
		if err != nil {
			return err
		}
		var chats []tg.ChatClass
		switch d := res.(type) {
		case *tg.MessagesDialogs:
			chats = d.Chats
		case *tg.MessagesDialogsSlice:
			chats = d.Chats
		}
		for _, ch := range chats {
			switch c := ch.(type) {
			case *tg.Channel:
				entries = append(entries, chatCacheEntry{
					ID:         fmt.Sprintf("channel:%d", c.ID),
					Title:      c.Title,
					Username:   c.Username,
					Kind:       "channel",
					AccessHash: c.AccessHash,
					PeerID:     c.ID,
				})
			case *tg.Chat:
				entries = append(entries, chatCacheEntry{
					ID:     fmt.Sprintf("chat:%d", c.ID),
					Title:  c.Title,
					Kind:   "chat",
					PeerID: c.ID,
				})
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.saveChatCache(entries)
	return map[string]any{"chats": entries}, nil
}

func (s *SessionClient) inputPeerFor(chatID string) (tg.InputPeerClass, chatCacheEntry, error) {
	cache := s.loadChatCache()
	entry, ok := cache[chatID]
	if !ok {
		return nil, chatCacheEntry{}, fmt.Errorf("未找到群组缓存，请先刷新群组列表")
	}
	if entry.Kind == "channel" {
		return &tg.InputPeerChannel{ChannelID: entry.PeerID, AccessHash: entry.AccessHash}, entry, nil
	}
	return &tg.InputPeerChat{ChatID: entry.PeerID}, entry, nil
}

func messageMediaInfo(msg *tg.Message, entry chatCacheEntry, minBytes int64) (kind string, title string, dur float64, size int64, ok bool) {
	if msg.Media == nil {
		return "", "", 0, 0, false
	}
	switch m := msg.Media.(type) {
	case *tg.MessageMediaPhoto:
		if p, okP := m.Photo.(*tg.Photo); okP {
			for _, sz := range p.Sizes {
				switch ps := sz.(type) {
				case *tg.PhotoSize:
					if int64(ps.Size) > size {
						size = int64(ps.Size)
					}
				case *tg.PhotoSizeProgressive:
					for _, b := range ps.Sizes {
						if int64(b) > size {
							size = int64(b)
						}
					}
				case *tg.PhotoCachedSize:
					if int64(len(ps.Bytes)) > size {
						size = int64(len(ps.Bytes))
					}
				}
			}
			if minBytes > 0 && size > 0 && size < minBytes {
				return "", "", 0, 0, false
			}
			return "image", fmt.Sprintf("photo_%d.jpg", msg.ID), 0, size, true
		}
	case *tg.MessageMediaDocument:
		if doc, okD := m.Document.(*tg.Document); okD {
			size = doc.Size
			mime := strings.ToLower(doc.MimeType)
			fname := ""
			hasVideoAttr := false
			isSticker := false
			for _, attr := range doc.Attributes {
				switch a := attr.(type) {
				case *tg.DocumentAttributeFilename:
					if a.FileName != "" {
						fname = a.FileName
					}
				case *tg.DocumentAttributeVideo:
					hasVideoAttr = true
					dur = a.Duration
				case *tg.DocumentAttributeSticker:
					isSticker = true
				}
			}
			if isSticker {
				return "", "", 0, 0, false
			}
			ext := strings.ToLower(filepath.Ext(fname))
			isVid := hasVideoAttr || strings.HasPrefix(mime, "video/") || ext == ".mp4" || ext == ".mov" || ext == ".mkv" || ext == ".webm" || ext == ".avi"
			isImg := (strings.HasPrefix(mime, "image/") && !strings.Contains(mime, "webp")) || ext == ".jpg" || ext == ".jpeg" || ext == ".png"
			if !isVid && !isImg {
				return "", "", 0, 0, false
			}
			if isImg && minBytes > 0 && size > 0 && size < minBytes {
				return "", "", 0, 0, false
			}
			if fname == "" {
				if isVid {
					fname = fmt.Sprintf("video_%d.mp4", msg.ID)
				} else {
					fname = fmt.Sprintf("image_%d.jpg", msg.ID)
				}
			}
			if isVid {
				return "video", fname, dur, size, true
			}
			return "image", fname, 0, size, true
		}
	}
	return "", "", 0, 0, false
}

func messageSourceURL(entry chatCacheEntry, msgID int) string {
	if entry.Username != "" {
		return fmt.Sprintf("https://t.me/%s/%d", entry.Username, msgID)
	}
	return fmt.Sprintf("https://t.me/c/%d/%d", entry.PeerID, msgID)
}

func extractTags(caption string, defaults []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, t := range defaults {
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	for _, m := range hashtagRe.FindAllStringSubmatch(caption, -1) {
		if len(m) > 1 && !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// cleanDescription strips extracted #hashtags and cleans redundant blank lines so the remaining
// prose paragraph is stored cleanly as the asset's plot/description for semantic search.
func cleanDescription(raw string) string {
	stripped := hashtagRe.ReplaceAllString(raw, "")
	lines := strings.Split(strings.ReplaceAll(stripped, "\r\n", "\n"), "\n")
	var out []string
	for _, line := range lines {
		cleaned := strings.Join(strings.Fields(line), " ")
		cleaned = strings.TrimSpace(cleaned)
		if cleaned != "" {
			out = append(out, cleaned)
		}
	}
	return strings.Join(out, "\n")
}

func (s *SessionClient) ListMedia(ctx context.Context, chatID, mediaType string, limit int, offsetID int) (map[string]any, error) {
	if limit <= 0 || limit > 80 {
		limit = 24
	}
	peer, entry, err := s.inputPeerFor(chatID)
	if err != nil {
		return nil, err
	}
	// Preview browser should show ALL real photos/videos (use minimal 10KB threshold so nothing is mysteriously hidden)
	minBytes := int64(10 * 1024)
	var candidates []map[string]any
	var matchedMsgs []*tg.Message
	nextOffset := 0

	err = s.run(ctx, func(ctx context.Context, client *telegram.Client) error {
		curOffset := offsetID
		for page := 0; page < 5 && len(candidates) < limit; page++ {
			res, err := client.API().MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
				Peer:     peer,
				OffsetID: curOffset,
				Limit:    100,
			})
			if err != nil {
				return err
			}
			var msgs []tg.MessageClass
			switch h := res.(type) {
			case *tg.MessagesMessages:
				msgs = h.Messages
			case *tg.MessagesMessagesSlice:
				msgs = h.Messages
			case *tg.MessagesChannelMessages:
				msgs = h.Messages
			}
			if len(msgs) == 0 {
				nextOffset = 0
				break
			}
			lastID := 0
			for _, mc := range msgs {
				msg, ok := mc.(*tg.Message)
				if !ok {
					if sv, okS := mc.(*tg.MessageService); okS {
						lastID = sv.ID
					}
					continue
				}
				lastID = msg.ID
				kind, title, dur, size, valid := messageMediaInfo(msg, entry, minBytes)
				if !valid {
					continue
				}
				if mediaType == "video" && kind != "video" {
					continue
				}
				if mediaType == "image" && kind != "image" {
					continue
				}
				refID := fmt.Sprintf("tg:%d:%d", entry.PeerID, msg.ID)
				candidates = append(candidates, map[string]any{
					"ref_id":           refID,
					"message_id":       msg.ID,
					"chat_id":          chatID,
					"title":            title,
					"kind":             kind,
					"duration_seconds": dur,
					"size_bytes":       size,
					"source_url":       messageSourceURL(entry, msg.ID),
					"caption":          msg.Message,
					"date":             time.Unix(int64(msg.Date), 0).Format(time.RFC3339),
				})
				matchedMsgs = append(matchedMsgs, msg)
				if len(candidates) >= limit {
					break
				}
			}
			// Emit found cards immediately after each page with 0ms inline stripped thumbs so UI responds in <1s!
			if len(candidates) > 0 {
				for idx := range candidates {
					if candidates[idx]["thumb_data_url"] == nil && idx < len(matchedMsgs) {
						var sizes []tg.PhotoSizeClass
						switch med := matchedMsgs[idx].Media.(type) {
						case *tg.MessageMediaPhoto:
							if p, okP := med.Photo.(*tg.Photo); okP {
								sizes = p.Sizes
							}
						case *tg.MessageMediaDocument:
							if d, okD := med.Document.(*tg.Document); okD {
								sizes = d.Thumbs
							}
						}
						if inline, _ := inlineThumbDataURL(sizes); inline != "" {
							candidates[idx]["thumb_data_url"] = inline
						}
					}
				}
				protocol.EmitResultCtx(ctx, map[string]any{"candidates": candidates, "next_offset_id": lastID})
			}
			if lastID == 0 || lastID == curOffset {
				nextOffset = 0
				break
			}
			curOffset = lastID
			nextOffset = lastID
			if len(msgs) < 100 {
				nextOffset = 0
				break
			}
		}
		if len(candidates) > 0 {
			fetchCandidateThumbs(ctx, client, matchedMsgs, candidates, func() {
				protocol.EmitResultCtx(ctx, map[string]any{"candidates": candidates, "next_offset_id": nextOffset})
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"candidates": candidates, "next_offset_id": nextOffset}, nil
}

func (s *SessionClient) DownloadAndImport(ctx context.Context, chatID string, msgIDs []int, recentDays int, mediaType string) error {
	peer, entry, err := s.inputPeerFor(chatID)
	if err != nil {
		return err
	}
	cv := cinevec.New(s.Cfg.APIURL, s.Cfg.APIToken)
	// When user explicitly picks specific message IDs, NEVER drop them due to MinFileKB!
	minBytes := int64(s.Cfg.MinFileKB) * 1024
	if len(msgIDs) > 0 {
		minBytes = 0
	}
	threads := s.Cfg.DownloadThreads
	if threads < 1 {
		threads = 8
	}
	tracker := newTGPipelineTracker("cinegram", func(data any) {
		protocol.EmitPipelineCtx(ctx, data)
	})
	tracker.SetScanning(true, 0)

	return s.run(ctx, func(ctx context.Context, client *telegram.Client) error {
		protocol.EmitProgressCtx(ctx, 0.05, "正在获取消息列表...")
		var targetMsgs []*tg.Message
		var allContextMsgs []*tg.Message
		if len(msgIDs) > 0 {
			// Also fetch immediate neighbor IDs (id-1, id+1) so album captions or a preceding text intro are preserved
			fetchSet := make(map[int]bool, len(msgIDs)*3)
			var ids []tg.InputMessageClass
			for _, id := range msgIDs {
				for _, cand := range []int{id - 1, id, id + 1} {
					if cand > 0 && !fetchSet[cand] {
						fetchSet[cand] = true
						ids = append(ids, &tg.InputMessageID{ID: cand})
					}
				}
			}
			var msgs []tg.MessageClass
			if entry.Kind == "channel" {
				res, err := client.API().ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
					Channel: &tg.InputChannel{ChannelID: entry.PeerID, AccessHash: entry.AccessHash},
					ID:      ids,
				})
				if err != nil {
					return err
				}
				switch cm := res.(type) {
				case *tg.MessagesChannelMessages:
					msgs = cm.Messages
				case *tg.MessagesMessages:
					msgs = cm.Messages
				case *tg.MessagesMessagesSlice:
					msgs = cm.Messages
				}
			} else {
				res, err := client.API().MessagesGetMessages(ctx, ids)
				if err != nil {
					return err
				}
				switch mm := res.(type) {
				case *tg.MessagesMessages:
					msgs = mm.Messages
				case *tg.MessagesMessagesSlice:
					msgs = mm.Messages
				case *tg.MessagesChannelMessages:
					msgs = mm.Messages
				}
			}
			wantID := make(map[int]bool, len(msgIDs))
			for _, id := range msgIDs {
				wantID[id] = true
			}
			for _, mc := range msgs {
				if m, ok := mc.(*tg.Message); ok {
					allContextMsgs = append(allContextMsgs, m)
					if wantID[m.ID] {
						targetMsgs = append(targetMsgs, m)
					}
				}
			}
		} else {
			var cutoff int64 = 0
			if recentDays > 0 {
				cutoff = time.Now().AddDate(0, 0, -recentDays).Unix()
			}
			curOffset := 0
			for page := 0; page < 100; page++ {
				res, err := client.API().MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
					Peer:     peer,
					OffsetID: curOffset,
					Limit:    100,
				})
				if err != nil {
					return err
				}
				var msgs []tg.MessageClass
				switch h := res.(type) {
				case *tg.MessagesMessages:
					msgs = h.Messages
				case *tg.MessagesMessagesSlice:
					msgs = h.Messages
				case *tg.MessagesChannelMessages:
					msgs = h.Messages
				}
				if len(msgs) == 0 {
					break
				}
				lastID := 0
				reachedCutoff := false
				for _, mc := range msgs {
					m, ok := mc.(*tg.Message)
					if !ok {
						if sv, okS := mc.(*tg.MessageService); okS {
							lastID = sv.ID
						}
						continue
					}
					lastID = m.ID
					if cutoff > 0 && int64(m.Date) < cutoff {
						reachedCutoff = true
						break
					}
					targetMsgs = append(targetMsgs, m)
				}
				protocol.EmitProgressCtx(ctx, 0.08, fmt.Sprintf("已扫描 %d 条历史消息...", len(targetMsgs)))
				if reachedCutoff || len(msgs) < 100 || lastID == 0 || lastID == curOffset {
					break
				}
				curOffset = lastID
			}
		}

		if len(allContextMsgs) == 0 {
			allContextMsgs = targetMsgs
		}

		// Group captions by album GroupedID and index neighbor plain-text messages (e.g. text intro right before video)
		albumCaptions := make(map[int64]string)
		msgByID := make(map[int]*tg.Message, len(allContextMsgs))
		for _, m := range allContextMsgs {
			msgByID[m.ID] = m
			if m.GroupedID != 0 && strings.TrimSpace(m.Message) != "" {
				albumCaptions[m.GroupedID] = m.Message
			}
		}

		type jobItem struct {
			msg   *tg.Message
			kind  string
			title string
			dur   float64
			refID string
		}
		var queue []jobItem
		var refIDs []string
		for _, m := range targetMsgs {
			kind, title, dur, _, valid := messageMediaInfo(m, entry, minBytes)
			if !valid {
				continue
			}
			// Only apply mediaType filter during bulk sync; explicitly picked items are always kept
			if len(msgIDs) == 0 {
				if mediaType == "video" && kind != "video" {
					continue
				}
				if mediaType == "image" && kind != "image" {
					continue
				}
			}
			refID := fmt.Sprintf("tg:%d:%d", entry.PeerID, m.ID)
			queue = append(queue, jobItem{msg: m, kind: kind, title: title, dur: dur, refID: refID})
			refIDs = append(refIDs, refID)
		}

		if len(queue) == 0 {
			tracker.SetScanning(false, 0)
			protocol.EmitProgressCtx(ctx, 1.0, "未找到可下载的媒体文件（可能消息已删除或低于过滤体积）")
			protocol.EmitResultCtx(ctx, map[string]any{"imported": 0, "skipped": 0, "pipeline": tracker.Snapshot()})
			return nil
		}

		existing := cv.CheckExisting(refIDs)
		var todo []jobItem
		var todoSeeds []tgPipelineSeed
		var skippedSeeds []tgPipelineSeed
		for _, it := range queue {
			var sz int64
			if med, ok := it.msg.Media.(*tg.MessageMediaDocument); ok {
				if d, okD := med.Document.(*tg.Document); okD {
					sz = d.Size
				}
			}
			seed := tgPipelineSeed{ID: it.refID, Name: it.title, Size: sz}
			if !existing[it.refID] {
				todo = append(todo, it)
				todoSeeds = append(todoSeeds, seed)
			} else {
				skippedSeeds = append(skippedSeeds, seed)
			}
		}
		tracker.InitItems(todoSeeds, skippedSeeds)
		if len(todo) == 0 {
			protocol.EmitProgressCtx(ctx, 1.0, fmt.Sprintf("所有选中媒体均已入库（共跳过 %d 条）", len(queue)))
			protocol.EmitResultCtx(ctx, map[string]any{"imported": 0, "skipped": len(queue), "pipeline": tracker.Snapshot()})
			return nil
		}

		dl := downloader.NewDownloader().WithPartSize(512 * 1024)
		tmpDir, err := os.MkdirTemp("", "cinegram-dl-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmpDir)

		imported := 0
		for i, it := range todo {
			pct := 0.1 + 0.85*float64(i)/float64(len(todo))
			var loc tg.InputFileLocationClass
			isPhoto := false
			var fileSize int64
			switch med := it.msg.Media.(type) {
			case *tg.MessageMediaPhoto:
				isPhoto = true
				if p, ok := med.Photo.(*tg.Photo); ok {
					bestType := ""
					for _, sz := range p.Sizes {
						switch ps := sz.(type) {
						case *tg.PhotoSize:
							bestType = ps.Type
						case *tg.PhotoSizeProgressive:
							bestType = ps.Type
						}
					}
					loc = &tg.InputPhotoFileLocation{
						ID:            p.ID,
						AccessHash:    p.AccessHash,
						FileReference: p.FileReference,
						ThumbSize:     bestType,
					}
				}
			case *tg.MessageMediaDocument:
				if d, ok := med.Document.(*tg.Document); ok {
					fileSize = d.Size
					loc = &tg.InputDocumentFileLocation{
						ID:            d.ID,
						AccessHash:    d.AccessHash,
						FileReference: d.FileReference,
					}
				}
			}
			if loc == nil {
				continue
			}
			// Photos & small files (< 2MB) should use 1 thread to avoid gotd multi-thread hang on unknown-size chunks
			fileThreads := threads
			dlTimeout := 4 * time.Minute
			if isPhoto || (fileSize > 0 && fileSize < 2*1024*1024) {
				fileThreads = 1
				dlTimeout = 45 * time.Second
			} else if fileSize > 50*1024*1024 {
				extra := time.Duration(fileSize/(50*1024*1024)) * 2 * time.Minute
				dlTimeout += extra
				if dlTimeout > 15*time.Minute {
					dlTimeout = 15 * time.Minute
				}
			}
			dlDetail := "图片拉取"
			if !isPhoto {
				if fileSize > 0 {
					dlDetail = fmt.Sprintf("多线程(%d)拉取 · %s", fileThreads, fmtTGSize(fileSize))
				} else {
					dlDetail = fmt.Sprintf("多线程(%d)拉取", fileThreads)
				}
			}
			tracker.UpdateItem(it.refID, "download", "running", dlDetail, 0, fileSize, "", true)
			protocol.EmitProgressCtx(ctx, pct, fmt.Sprintf("多线程(%d)下载 %d/%d: %s", fileThreads, i+1, len(todo), it.title))
			outPath := filepath.Join(tmpDir, fmt.Sprintf("%d_%s", it.msg.ID, filepath.Base(it.title)))
			dlCtx, dlCancel := context.WithTimeout(ctx, dlTimeout)
			_, err := dl.Download(client.API(), loc).WithThreads(fileThreads).ToPath(dlCtx, outPath)
			dlCancel()
			if err != nil {
				tracker.UpdateItem(it.refID, "download", "failed", "Telegram 拉取失败", 0, fileSize, err.Error(), true)
				protocol.EmitLogCtx(ctx, fmt.Sprintf("下载失败 %s: %v", it.title, err))
				_ = os.Remove(outPath)
				continue
			}
			caption := strings.TrimSpace(it.msg.Message)
			if caption == "" && it.msg.GroupedID != 0 {
				caption = strings.TrimSpace(albumCaptions[it.msg.GroupedID])
			}
			if caption == "" {
				// Fallback to immediately preceding plain-text message within 120s (common channel intro + video pattern)
				if prev, ok := msgByID[it.msg.ID-1]; ok && prev.Media == nil && strings.TrimSpace(prev.Message) != "" {
					dt := it.msg.Date - prev.Date
					if dt >= -10 && dt <= 120 {
						caption = strings.TrimSpace(prev.Message)
					}
				}
			}
			meta := cinevec.ImportMeta{
				RelativePath:    it.title,
				DisplayName:     it.title,
				RefID:           it.refID,
				SourceURL:       messageSourceURL(entry, it.msg.ID),
				Description:     cleanDescription(caption),
				Tags:            extractTags(caption, s.Cfg.DefaultTags),
				PluginID:        s.Cfg.PluginID,
				StoreOriginal:   s.Cfg.StoreOriginal,
				Vectorize:       true,
				DurationSeconds: it.dur,
			}
			var localSize int64
			if st, stErr := os.Stat(outPath); stErr == nil {
				localSize = st.Size()
			}
			tracker.UpdateItem(it.refID, "upload", "running", "上传至 CineVec 并触发预处理/向量索引…", localSize, localSize, "", true)
			if err := cv.UploadImport(outPath, meta); err != nil {
				tracker.UpdateItem(it.refID, "upload", "failed", "导入本体失败", localSize, localSize, err.Error(), true)
				protocol.EmitLogCtx(ctx, fmt.Sprintf("导入 CineVec 失败 %s: %v", it.title, err))
			} else {
				imported++
				tracker.UpdateItem(it.refID, "done", "completed", "已入库", localSize, localSize, "", true)
				protocol.EmitLogCtx(ctx, fmt.Sprintf("已导入: %s", it.title))
			}
			_ = os.Remove(outPath)
		}
		snap := tracker.Snapshot()
		protocol.EmitPipelineCtx(ctx, snap)
		protocol.EmitProgressCtx(ctx, 1.0, fmt.Sprintf("完成：成功导入 %d 条（跳过已存在 %d 条）", imported, len(queue)-len(todo)))
		protocol.EmitResultCtx(ctx, map[string]any{"imported": imported, "skipped": len(queue) - len(todo), "pipeline": snap})
		return nil
	})
}

func (s *SessionClient) DownloadLinks(ctx context.Context, links []string) error {
	cache := s.loadChatCache()
	byUsername := make(map[string]chatCacheEntry)
	byPeerID := make(map[int64]chatCacheEntry)
	for _, c := range cache {
		if c.Username != "" {
			byUsername[strings.ToLower(c.Username)] = c
		}
		byPeerID[c.PeerID] = c
	}
	grouped := make(map[string][]int)
	for _, raw := range links {
		m := tmeLinkRe.FindStringSubmatch(raw)
		if len(m) < 4 {
			continue
		}
		msgID, _ := strconv.Atoi(m[3])
		if msgID <= 0 {
			continue
		}
		if m[1] != "" {
			pid, _ := strconv.ParseInt(m[1], 10, 64)
			if c, ok := byPeerID[pid]; ok {
				grouped[c.ID] = append(grouped[c.ID], msgID)
			}
		} else if m[2] != "" {
			if c, ok := byUsername[strings.ToLower(m[2])]; ok {
				grouped[c.ID] = append(grouped[c.ID], msgID)
			}
		}
	}
	if len(grouped) == 0 {
		return fmt.Errorf("未识别到已加入群组的有效 t.me 链接（请先确认已加入目标群组并加载群列表）")
	}
	for cid, ids := range grouped {
		if err := s.DownloadAndImport(ctx, cid, ids, 0, "all"); err != nil {
			return err
		}
	}
	return nil
}
