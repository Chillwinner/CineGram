package tg

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gotd/td/telegram"

	"github.com/Chillwinner/CineGram/internal/protocol"
)

type hubInfo struct {
	Addr   string `json:"addr"`
	Secret string `json:"secret"`
	PID    int    `json:"pid"`
}

type hubActionReq struct {
	Action  string          `json:"action"`
	Payload map[string]any  `json:"payload"`
	Cfg     protocol.Config `json:"cfg"`
}

func hubInfoPath(dataDir string) string {
	return filepath.Join(dataDir, "session_hub.json")
}

func newDirectHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy: nil, // Never route loopback 127.0.0.1 through system HTTP proxy!
		},
	}
}

func readHubInfo(dataDir string) (*hubInfo, error) {
	b, err := os.ReadFile(hubInfoPath(dataDir))
	if err != nil {
		return nil, err
	}
	var info hubInfo
	if err := json.Unmarshal(b, &info); err != nil {
		return nil, err
	}
	if info.Addr == "" || info.Secret == "" {
		return nil, fmt.Errorf("invalid hub info")
	}
	return &info, nil
}

func isHubAlive(info *hubInfo) bool {
	if info == nil {
		return false
	}
	req, err := http.NewRequest(http.MethodGet, "http://"+info.Addr+"/health", nil)
	if err != nil {
		return false
	}
	req.Header.Set("X-Hub-Secret", info.Secret)
	resp, err := newDirectHTTPClient(1500 * time.Millisecond).Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// StopHub gracefully terminates any running shared Telegram connection hub for this data dir.
func StopHub(cfg protocol.Config) {
	info, err := readHubInfo(cfg.DataDir)
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, "http://"+info.Addr+"/shutdown", nil)
	if err == nil {
		req.Header.Set("X-Hub-Secret", info.Secret)
		if resp, err2 := newDirectHTTPClient(2 * time.Second).Do(req); err2 == nil {
			_ = resp.Body.Close()
		}
	}
	_ = os.Remove(hubInfoPath(cfg.DataDir))
	time.Sleep(200 * time.Millisecond)
}

func hubStartLockPath(dataDir string) string {
	return filepath.Join(dataDir, "session_hub.starting.lock")
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := fmt.Sprintf("%s.%d.tmp", path, time.Now().UnixNano())
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func tryAcquireHubStartLock(dataDir string) (release func(), acquired bool) {
	lockPath := hubStartLockPath(dataDir)
	// Clean stale lock older than 25 seconds
	if st, err := os.Stat(lockPath); err == nil && time.Since(st.ModTime()) > 25*time.Second {
		_ = os.Remove(lockPath)
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, false
	}
	_, _ = fmt.Fprintf(f, "%d", os.Getpid())
	_ = f.Close()
	return func() { _ = os.Remove(lockPath) }, true
}

func ensureHubRunning(cfg protocol.Config) (*hubInfo, error) {
	if info, err := readHubInfo(cfg.DataDir); err == nil && isHubAlive(info) {
		return info, nil
	}
	// Coordinate concurrent cold-start requests with an atomic lockfile so only ONE hub spawns!
	release, gotLock := tryAcquireHubStartLock(cfg.DataDir)
	if gotLock {
		defer release()
		// Double-check after acquiring lock
		if info, err := readHubInfo(cfg.DataDir); err == nil && isHubAlive(info) {
			return info, nil
		}
		exe, err := os.Executable()
		if err != nil {
			return nil, err
		}
		cmd := exec.Command(exe, "__hub")
		cmd.Env = os.Environ()
		cmd.Stdin = nil
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		_ = cmd.Process.Release()
	}

	// Wait up to 14 seconds for the single hub to connect to Telegram and publish session_hub.json
	deadline := time.Now().Add(14 * time.Second)
	for time.Now().Before(deadline) {
		if info, err := readHubInfo(cfg.DataDir); err == nil && isHubAlive(info) {
			return info, nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil, fmt.Errorf("telegram hub startup timed out")
}

// TryDispatchViaHub routes concurrent browse/download actions through a single shared
// persistent gotd/td connection so browsing never blocks on downloads and never drops auth.
func TryDispatchViaHub(ctx context.Context, cfg protocol.Config, action string, payload map[string]any) (bool, error) {
	// Only use hub when already authenticated (session.json exists)
	sessPath := filepath.Join(cfg.DataDir, "session.json")
	if st, err := os.Stat(sessPath); err != nil || st.Size() == 0 {
		return false, nil
	}
	info, err := ensureHubRunning(cfg)
	if err != nil {
		return false, nil // Fallback gracefully to direct one-shot execution
	}
	bodyBytes, err := json.Marshal(hubActionReq{
		Action:  action,
		Payload: payload,
		Cfg:     cfg,
	})
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+info.Addr+"/action", bytes.NewReader(bodyBytes))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Hub-Secret", info.Secret)

	// No fixed client timeout; individual actions manage their own timeouts & stream NDJSON lines
	resp, err := newDirectHTTPClient(0).Do(req)
	if err != nil {
		return false, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}

	scanner := bufio.NewScanner(resp.Body)
	// Allow large thumbnail payloads (up to 16 MB per NDJSON line)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			fmt.Println(line)
		}
	}
	return true, scanner.Err()
}

// RunHub maintains a single long-lived gotd/td client and multiplexes concurrent
// list_media, list_chats, download_import, and download_links requests over loopback HTTP.
func RunHub(ctx context.Context, cfg protocol.Config) error {
	baseClient := NewSessionClient(cfg)
	sessPath := baseClient.sessionPath()
	if st, err := os.Stat(sessPath); err != nil || st.Size() == 0 {
		return fmt.Errorf("no session.json found for hub")
	}

	secretBytes := make([]byte, 16)
	_, _ = rand.Read(secretBytes)
	secret := hex.EncodeToString(secretBytes)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()

	hubCtx, hubCancel := context.WithCancel(ctx)
	defer hubCancel()

	var activeCount int64
	var lastActivity atomic.Int64
	lastActivity.Store(time.Now().Unix())

	client := telegram.NewClient(cfg.TGAppID, cfg.TGAppHash, baseClient.buildOptions())
	return client.Run(hubCtx, func(runCtx context.Context) error {
		// Verify auth once on startup so we're connected & ready before publishing hub info
		if status, err := client.Auth().Status(runCtx); err != nil || !status.Authorized {
			return fmt.Errorf("hub telegram session unauthorized: %v", err)
		}

		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Hub-Secret") != secret {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		})

		mux.HandleFunc("/shutdown", func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Hub-Secret") != secret {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("bye"))
			go func() {
				time.Sleep(50 * time.Millisecond)
				hubCancel()
			}()
		})

		mux.HandleFunc("/action", func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Hub-Secret") != secret {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			var req hubActionReq
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}

			atomic.AddInt64(&activeCount, 1)
			lastActivity.Store(time.Now().Unix())
			defer func() {
				atomic.AddInt64(&activeCount, -1)
				lastActivity.Store(time.Now().Unix())
			}()

			w.Header().Set("Content-Type", "application/x-ndjson")
			w.WriteHeader(http.StatusOK)
			flusher, _ := w.(http.Flusher)
			var wmu sync.Mutex
			emitFn := func(obj map[string]any) {
				b, _ := json.Marshal(obj)
				wmu.Lock()
				_, _ = w.Write(b)
				_, _ = w.Write([]byte("\n"))
				if flusher != nil {
					flusher.Flush()
				}
				wmu.Unlock()
			}

			reqCtx := protocol.WithEmitter(r.Context(), emitFn)
			sc := &SessionClient{Cfg: req.Cfg, sharedClient: client}

			strF := func(k string) string {
				if v, ok := req.Payload[k].(string); ok {
					return v
				}
				return ""
			}
			intF := func(k string, def int) int {
				if v, ok := req.Payload[k].(float64); ok {
					return int(v)
				}
				return def
			}

			switch req.Action {
			case "list_chats":
				force, _ := req.Payload["force_refresh"].(bool)
				res, err := sc.ListChats(reqCtx, force)
				if err != nil {
					protocol.EmitErrorCtx(reqCtx, err.Error())
					return
				}
				protocol.EmitResultCtx(reqCtx, res)

			case "list_media":
				res, err := sc.ListMedia(
					reqCtx,
					strF("chat_id"),
					strF("media_type"),
					intF("limit", 36),
					intF("offset_id", 0),
				)
				if err != nil {
					protocol.EmitErrorCtx(reqCtx, err.Error())
					return
				}
				protocol.EmitResultCtx(reqCtx, res)

			case "download_import":
				var ids []int
				if rawItems, ok := req.Payload["items"].([]any); ok {
					for _, it := range rawItems {
						if mp, okM := it.(map[string]any); okM {
							if fv, okF := mp["message_id"].(float64); okF && int(fv) > 0 {
								ids = append(ids, int(fv))
							}
						}
					}
				}
				if err := sc.DownloadAndImport(
					reqCtx,
					strF("chat_id"),
					ids,
					intF("recent_days", 7),
					strF("media_type"),
				); err != nil {
					protocol.EmitErrorCtx(reqCtx, err.Error())
				}

			case "download_links":
				var links []string
				if rawLinks, ok := req.Payload["links"].([]any); ok {
					for _, it := range rawLinks {
						if s, okS := it.(string); okS && s != "" {
							links = append(links, s)
						}
					}
				}
				if err := sc.DownloadLinks(reqCtx, links); err != nil {
					protocol.EmitErrorCtx(reqCtx, err.Error())
				}

			default:
				protocol.EmitErrorCtx(reqCtx, "unsupported hub action: "+req.Action)
			}
		})

		srv := &http.Server{Handler: mux}
		info := hubInfo{
			Addr:   ln.Addr().String(),
			Secret: secret,
			PID:    os.Getpid(),
		}
		if b, err := json.Marshal(info); err == nil {
			_ = writeFileAtomic(hubInfoPath(cfg.DataDir), b, 0o600)
		}
		defer os.Remove(hubInfoPath(cfg.DataDir))

		// Idle auto-shutdown watchdog (15 minutes with zero active requests)
		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-runCtx.Done():
					return
				case <-ticker.C:
					if atomic.LoadInt64(&activeCount) == 0 && time.Since(time.Unix(lastActivity.Load(), 0)) > 15*time.Minute {
						hubCancel()
						return
					}
				}
			}
		}()

		go func() {
			<-runCtx.Done()
			sctx, scancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer scancel()
			_ = srv.Shutdown(sctx)
		}()

		err := srv.Serve(ln)
		if err == http.ErrServerClosed || runCtx.Err() != nil {
			return nil
		}
		return err
	})
}
