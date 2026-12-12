package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Chillwinner/CineGram/internal/cinevec"
	"github.com/Chillwinner/CineGram/internal/protocol"
)

type Runner struct {
	Cfg      protocol.Config
	CV       *cinevec.Client
	HTTP     *http.Client
	BoundUID int64
}

func New(cfg protocol.Config) *Runner {
	transport := &http.Transport{}
	if cfg.ProxyURL != "" {
		if u, err := url.Parse(cfg.ProxyURL); err == nil {
			transport.Proxy = http.ProxyURL(u)
		}
	}
	r := &Runner{
		Cfg:      cfg,
		CV:       cinevec.New(cfg.APIURL, cfg.APIToken),
		HTTP:     &http.Client{Timeout: 45 * time.Second, Transport: transport},
		BoundUID: cfg.BotAllowedUserID,
	}
	if r.BoundUID == 0 {
		if b, err := os.ReadFile(r.boundFile()); err == nil {
			if id, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil {
				r.BoundUID = id
			}
		}
	}
	return r
}

func (r *Runner) boundFile() string {
	return filepath.Join(r.Cfg.DataDir, "bot_bound_uid.txt")
}

func (r *Runner) apiURL(method string) string {
	return fmt.Sprintf("https://api.telegram.org/bot%s/%s", r.Cfg.BotToken, method)
}

func (r *Runner) sendMessage(chatID int64, text string) {
	body, _ := json.Marshal(map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"disable_web_page_preview": false,
	})
	resp, err := r.HTTP.Post(r.apiURL("sendMessage"), "application/json", bytes.NewReader(body))
	if err == nil {
		_ = resp.Body.Close()
	}
}

func (r *Runner) downloadBotFile(fileID string) ([]byte, error) {
	resp, err := r.HTTP.Get(r.apiURL("getFile") + "?file_id=" + url.QueryEscape(fileID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var parsed struct {
		OK     bool `json:"ok"`
		Result struct {
			FilePath string `json:"file_path"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || !parsed.OK {
		return nil, fmt.Errorf("无法获取 Bot 文件路径")
	}
	dlURL := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", r.Cfg.BotToken, parsed.Result.FilePath)
	fResp, err := r.HTTP.Get(dlURL)
	if err != nil {
		return nil, err
	}
	defer fResp.Body.Close()
	return io.ReadAll(io.LimitReader(fResp.Body, 20*1024*1024))
}

func formatHits(title string, hits []cinevec.SearchHit) string {
	if len(hits) == 0 {
		return title + "\n未找到匹配结果。"
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s（共 %d 条）\n", title, len(hits)))
	for i, h := range hits {
		if i >= 6 {
			break
		}
		tc := ""
		if h.Kind == "video" && h.TimeSeconds > 0 {
			tc = fmt.Sprintf(" @ %.1fs", h.TimeSeconds)
		}
		line := fmt.Sprintf("%d. %s%s (%.3f)", i+1, h.DisplayName, tc, h.Score)
		if h.SourceURL != "" {
			line += "\n   " + h.SourceURL
		}
		sb.WriteString(line + "\n")
	}
	return sb.String()
}

func (r *Runner) Run(ctx context.Context) error {
	if r.Cfg.BotToken == "" {
		return fmt.Errorf("未配置 bot_token，请在高级设置中填入 @BotFather Token")
	}
	fmt.Println("[cinegram-bot] started lightweight Go search daemon")
	var offset int64 = 0
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		u := fmt.Sprintf("%s?timeout=25&offset=%d", r.apiURL("getUpdates"), offset)
		resp, err := r.HTTP.Get(u)
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}
		var upd struct {
			OK     bool `json:"ok"`
			Result []struct {
				UpdateID int64 `json:"update_id"`
				Message  *struct {
					Chat struct {
						ID int64 `json:"id"`
					} `json:"chat"`
					From struct {
						ID int64 `json:"id"`
					} `json:"from"`
					Text    string `json:"text"`
					Caption string `json:"caption"`
					Photo   []struct {
						FileID string `json:"file_id"`
					} `json:"photo"`
				} `json:"message"`
			} `json:"result"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&upd)
		_ = resp.Body.Close()

		for _, item := range upd.Result {
			offset = item.UpdateID + 1
			msg := item.Message
			if msg == nil {
				continue
			}
			// Auto-bind first user on /start if no whitelist configured
			if r.BoundUID == 0 && strings.HasPrefix(strings.TrimSpace(msg.Text), "/start") {
				r.BoundUID = msg.From.ID
				_ = os.WriteFile(r.boundFile(), []byte(strconv.FormatInt(r.BoundUID, 10)), 0o600)
				r.sendMessage(msg.Chat.ID, fmt.Sprintf("CineGram 搜库 Bot 已绑定到你的账号（ID: %d）。\n指令：\n/s <描述> 语义搜画面\n/m <关键词/标签> 按名或标签搜\n发送照片 搜相似画面（附带 /f 按人脸搜）", r.BoundUID))
				continue
			}
			if r.BoundUID != 0 && msg.From.ID != r.BoundUID {
				continue
			}
			txt := strings.TrimSpace(msg.Text)
			if len(msg.Photo) > 0 {
				photo := msg.Photo[len(msg.Photo)-1]
				imgBytes, err := r.downloadBotFile(photo.FileID)
				if err != nil {
					r.sendMessage(msg.Chat.ID, "读取图片失败: "+err.Error())
					continue
				}
				endpoint := "/api/v1/search/image"
				label := "相似画面检索"
				if strings.HasPrefix(strings.TrimSpace(msg.Caption), "/f") {
					endpoint = "/api/v1/search/face"
					label = "人脸检索"
				}
				hits, err := r.CV.SearchImage(endpoint, imgBytes, 6)
				if err != nil {
					r.sendMessage(msg.Chat.ID, "检索失败: "+err.Error())
				} else {
					r.sendMessage(msg.Chat.ID, formatHits(label, hits))
				}
				continue
			}
			if strings.HasPrefix(txt, "/s ") {
				q := strings.TrimSpace(strings.TrimPrefix(txt, "/s "))
				hits, err := r.CV.SearchText("/api/v1/search/text", q, 6)
				if err != nil {
					r.sendMessage(msg.Chat.ID, "语义搜索失败: "+err.Error())
				} else {
					r.sendMessage(msg.Chat.ID, formatHits("语义搜索: "+q, hits))
				}
			} else if strings.HasPrefix(txt, "/m ") {
				q := strings.TrimSpace(strings.TrimPrefix(txt, "/m "))
				hits, err := r.CV.SearchText("/api/v1/search/metadata", q, 6)
				if err != nil {
					r.sendMessage(msg.Chat.ID, "标签搜索失败: "+err.Error())
				} else {
					r.sendMessage(msg.Chat.ID, formatHits("关键词/标签: "+q, hits))
				}
			} else if txt == "/start" || txt == "/help" {
				r.sendMessage(msg.Chat.ID, "CineGram 搜库指令：\n/s <描述> 语义搜画面\n/m <关键词/标签> 按名或标签搜\n发送图片 搜相似画面（配文 /f 按人脸搜）")
			}
		}
	}
}
