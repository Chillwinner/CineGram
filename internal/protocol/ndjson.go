package protocol

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type Config struct {
	APIURL           string
	APIToken         string
	PluginID         string
	DataDir          string
	ProxyURL         string
	DownloadThreads  int
	StoreOriginal    bool
	DefaultPrivate   bool
	MinFileKB        int
	DefaultTags      []string
	BotToken         string
	BotAllowedUserID int64
	TGAppID          int
	TGAppHash        string
}

// Default Telegram Desktop public test/client app credentials (overridable via Advanced Settings)
const (
	defaultTGAppID   = 2040
	defaultTGAppHash = "b18441a1ff607e10a989891a5462e627"
)

func LoadConfig() Config {
	cfg := Config{
		APIURL:          strings.TrimRight(os.Getenv("CINEVEC_API_URL"), "/"),
		APIToken:        os.Getenv("CINEVEC_API_TOKEN"),
		PluginID:        os.Getenv("CINEVEC_PLUGIN_ID"),
		DataDir:         os.Getenv("CINEVEC_PLUGIN_DATA_DIR"),
		DownloadThreads: 8,
		MinFileKB:       10,
		TGAppID:         defaultTGAppID,
		TGAppHash:       defaultTGAppHash,
	}
	if cfg.PluginID == "" {
		cfg.PluginID = "cinegram"
	}
	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(".", ".data")
	}
	_ = os.MkdirAll(cfg.DataDir, 0o755)

	raw := os.Getenv("CINEVEC_PLUGIN_CONFIG")
	if raw != "" {
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err == nil {
			if v, ok := m["proxy_url"].(string); ok {
				cfg.ProxyURL = strings.TrimSpace(v)
			}
			if v, ok := m["download_threads"].(float64); ok && int(v) > 0 {
				t := int(v)
				if t > 16 {
					t = 16
				}
				cfg.DownloadThreads = t
			}
			if v, ok := m["store_original"].(bool); ok {
				cfg.StoreOriginal = v
			}
			if v, ok := m["default_private"].(bool); ok {
				cfg.DefaultPrivate = v
			}
			if v, ok := m["min_file_kb"].(float64); ok && int(v) >= 0 {
				cfg.MinFileKB = int(v)
			}
			if v, ok := m["default_tags"].(string); ok && strings.TrimSpace(v) != "" {
				for _, part := range strings.Split(v, ",") {
					if t := strings.TrimSpace(part); t != "" {
						cfg.DefaultTags = append(cfg.DefaultTags, t)
					}
				}
			}
			if v, ok := m["bot_token"].(string); ok {
				cfg.BotToken = strings.TrimSpace(v)
			}
			if v, ok := m["bot_allowed_user_id"].(string); ok && strings.TrimSpace(v) != "" {
				if id, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
					cfg.BotAllowedUserID = id
				}
			}
			if v, ok := m["tg_api_id"].(string); ok && strings.TrimSpace(v) != "" {
				if id, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && id > 0 {
					cfg.TGAppID = id
				}
			}
			if v, ok := m["tg_api_hash"].(string); ok && strings.TrimSpace(v) != "" {
				cfg.TGAppHash = strings.TrimSpace(v)
			}
		}
	}
	return cfg
}

func ReadPayload() map[string]any {
	data, err := io.ReadAll(os.Stdin)
	if err != nil || len(data) == 0 {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		return map[string]any{}
	}
	return out
}

type EmitFunc func(obj map[string]any)

type emitterKey struct{}

var stdoutMu sync.Mutex

func WithEmitter(ctx context.Context, fn EmitFunc) context.Context {
	return context.WithValue(ctx, emitterKey{}, fn)
}

func emit(obj map[string]any) {
	b, _ := json.Marshal(obj)
	stdoutMu.Lock()
	fmt.Println(string(b))
	stdoutMu.Unlock()
}

func emitCtx(ctx context.Context, obj map[string]any) {
	if ctx != nil {
		if fn, ok := ctx.Value(emitterKey{}).(EmitFunc); ok && fn != nil {
			fn(obj)
			return
		}
	}
	emit(obj)
}

func EmitProgress(progress float64, step string) {
	emit(map[string]any{"type": "progress", "progress": progress, "step": step})
}

func EmitProgressCtx(ctx context.Context, progress float64, step string) {
	emitCtx(ctx, map[string]any{"type": "progress", "progress": progress, "step": step})
}

func EmitPipelineCtx(ctx context.Context, data any) {
	emitCtx(ctx, map[string]any{"type": "pipeline", "data": data})
}

func EmitLog(msg string) {
	emit(map[string]any{"type": "log", "message": msg})
}

func EmitLogCtx(ctx context.Context, msg string) {
	emitCtx(ctx, map[string]any{"type": "log", "message": msg})
}

func EmitResult(data any) {
	emit(map[string]any{"type": "result", "data": data})
}

func EmitResultCtx(ctx context.Context, data any) {
	emitCtx(ctx, map[string]any{"type": "result", "data": data})
}

func EmitError(msg string) {
	emit(map[string]any{"type": "error", "message": msg})
}

func EmitErrorCtx(ctx context.Context, msg string) {
	emitCtx(ctx, map[string]any{"type": "error", "message": msg})
}
