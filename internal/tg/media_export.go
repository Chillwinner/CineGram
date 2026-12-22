package tg

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"

	"github.com/Chillwinner/CineGram/internal/cinevec"
	"github.com/Chillwinner/CineGram/internal/protocol"
)

// Telegram stripped-thumbnail standard JPEG header + footer (expands 3-byte header + raw scan into valid JPEG)
var strippedJPEGHeader = []byte{
	0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01, 0x01, 0x00, 0x00, 0x01,
	0x00, 0x01, 0x00, 0x00, 0xff, 0xdb, 0x00, 0x43, 0x00, 0x28, 0x1c, 0x1e, 0x23, 0x1e, 0x19, 0x28,
	0x23, 0x21, 0x23, 0x2d, 0x2b, 0x28, 0x30, 0x3c, 0x64, 0x41, 0x3c, 0x37, 0x37, 0x3c, 0x7b, 0x58,
	0x5d, 0x49, 0x64, 0x91, 0x80, 0x99, 0x96, 0x8f, 0x80, 0x8c, 0x8a, 0xa0, 0xb4, 0xe6, 0xc3, 0xa0,
	0xaa, 0xda, 0xad, 0x8a, 0x8c, 0xc8, 0xff, 0xcb, 0xda, 0xee, 0xf5, 0xff, 0xff, 0xff, 0x9b, 0xc1,
	0xff, 0xff, 0xff, 0xfa, 0xff, 0xe6, 0xfd, 0xff, 0xf8, 0xff, 0xdb, 0x00, 0x43, 0x01, 0x2b, 0x2d,
	0x2d, 0x3c, 0x35, 0x3c, 0x76, 0x41, 0x41, 0x76, 0xf8, 0xa5, 0x8c, 0xa5, 0xf8, 0xf8, 0xf8, 0xf8,
	0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8,
	0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8,
	0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xf8, 0xff, 0xc0,
	0x00, 0x11, 0x08, 0x00, 0x00, 0x00, 0x00, 0x03, 0x01, 0x22, 0x00, 0x02, 0x11, 0x01, 0x03, 0x11,
	0x01, 0xff, 0xc4, 0x00, 0x1f, 0x00, 0x00, 0x01, 0x05, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09,
	0x0a, 0x0b, 0xff, 0xc4, 0x00, 0xb5, 0x10, 0x00, 0x02, 0x01, 0x03, 0x03, 0x02, 0x04, 0x03, 0x05,
	0x05, 0x04, 0x04, 0x00, 0x00, 0x01, 0x7d, 0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12, 0x21,
	0x31, 0x41, 0x06, 0x13, 0x51, 0x61, 0x07, 0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xa1, 0x08, 0x23,
	0x42, 0xb1, 0xc1, 0x15, 0x52, 0xd1, 0xf0, 0x24, 0x33, 0x62, 0x72, 0x82, 0x09, 0x0a, 0x16, 0x17,
	0x18, 0x19, 0x1a, 0x25, 0x26, 0x27, 0x28, 0x29, 0x2a, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a,
	0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x5a,
	0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7a,
	0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89, 0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99,
	0x9a, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4, 0xb5, 0xb6, 0xb7,
	0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4, 0xc5, 0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xd2, 0xd3, 0xd4, 0xd5,
	0xd6, 0xd7, 0xd8, 0xd9, 0xda, 0xe1, 0xe2, 0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xf1,
	0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9, 0xfa, 0xff, 0xc4, 0x00, 0x1f, 0x01, 0x00, 0x03,
	0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01,
	0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0xff, 0xc4, 0x00, 0xb5, 0x11, 0x00,
	0x02, 0x01, 0x02, 0x04, 0x04, 0x03, 0x04, 0x07, 0x05, 0x04, 0x04, 0x00, 0x01, 0x02, 0x77, 0x00,
	0x01, 0x02, 0x03, 0x11, 0x04, 0x05, 0x21, 0x31, 0x06, 0x12, 0x41, 0x51, 0x07, 0x61, 0x71, 0x13,
	0x22, 0x32, 0x81, 0x08, 0x14, 0x42, 0x91, 0xa1, 0xb1, 0xc1, 0x09, 0x23, 0x33, 0x52, 0xf0, 0x15,
	0x62, 0x72, 0xd1, 0x0a, 0x16, 0x24, 0x34, 0xe1, 0x25, 0xf1, 0x17, 0x18, 0x19, 0x1a, 0x26, 0x27,
	0x28, 0x29, 0x2a, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49,
	0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69,
	0x6a, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7a, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88,
	0x89, 0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9a, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6,
	0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4, 0xb5, 0xb6, 0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4,
	0xc5, 0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xd2, 0xd3, 0xd4, 0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda, 0xe2,
	0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9,
	0xfa, 0xff, 0xda, 0x00, 0x0c, 0x03, 0x01, 0x00, 0x02, 0x11, 0x03, 0x11, 0x00, 0x3f, 0x00,
}

func expandStrippedThumb(raw []byte) string {
	if len(raw) < 3 || raw[0] != 0x01 {
		return ""
	}
	hdr := make([]byte, len(strippedJPEGHeader))
	copy(hdr, strippedJPEGHeader)
	hdr[164] = raw[1] // height
	hdr[166] = raw[2] // width
	var buf bytes.Buffer
	buf.Write(hdr)
	buf.Write(raw[3:])
	buf.Write([]byte{0xff, 0xd9})
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func inlineThumbDataURL(sizes []tg.PhotoSizeClass) (inline string, thumbType string) {
	for _, sz := range sizes {
		switch s := sz.(type) {
		case *tg.PhotoCachedSize:
			if len(s.Bytes) > 0 {
				inline = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(s.Bytes)
			}
		case *tg.PhotoStrippedSize:
			if inline == "" && len(s.Bytes) >= 3 {
				inline = expandStrippedThumb(s.Bytes)
			}
		case *tg.PhotoSize:
			// Prefer smallest crisp 's' (~3KB) over 'm' (~25KB) for fast grid loading
			if s.Type == "s" || (thumbType != "s" && s.Type == "m") || thumbType == "" {
				thumbType = s.Type
			}
		case *tg.PhotoSizeProgressive:
			if s.Type == "s" || (thumbType != "s" && s.Type == "m") || thumbType == "" {
				thumbType = s.Type
			}
		}
	}
	return inline, thumbType
}

// fetchCandidateThumbs downloads crisp small thumbnails concurrently within a strict 6s budget,
// calling onUpdate progressively as each thumbnail completes so the UI renders immediately!
func fetchCandidateThumbs(
	ctx context.Context,
	client *telegram.Client,
	msgs []*tg.Message,
	candidates []map[string]any,
	onUpdate func(),
) {
	tctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	dl := downloader.NewDownloader().WithPartSize(32 * 1024)
	sem := make(chan struct{}, 10)
	var mu sync.Mutex
	var wg sync.WaitGroup
	lastEmit := time.Now()

	// 1. Populate all instant 0ms inline stripped thumbnails first & emit immediately!
	type dlTask struct {
		idx int
		loc tg.InputFileLocationClass
	}
	var tasks []dlTask
	for i, msg := range msgs {
		if i >= len(candidates) || msg == nil || msg.Media == nil {
			continue
		}
		var sizes []tg.PhotoSizeClass
		var photo *tg.Photo
		var doc *tg.Document
		switch med := msg.Media.(type) {
		case *tg.MessageMediaPhoto:
			if p, ok := med.Photo.(*tg.Photo); ok {
				photo = p
				sizes = p.Sizes
			}
		case *tg.MessageMediaDocument:
			if d, ok := med.Document.(*tg.Document); ok {
				doc = d
				sizes = d.Thumbs
			}
		}
		inline, thumbType := inlineThumbDataURL(sizes)
		if inline != "" {
			candidates[i]["thumb_data_url"] = inline
		}
		if thumbType == "" {
			continue
		}
		var loc tg.InputFileLocationClass
		if photo != nil {
			loc = &tg.InputPhotoFileLocation{
				ID:            photo.ID,
				AccessHash:    photo.AccessHash,
				FileReference: photo.FileReference,
				ThumbSize:     thumbType,
			}
		} else if doc != nil {
			loc = &tg.InputDocumentFileLocation{
				ID:            doc.ID,
				AccessHash:    doc.AccessHash,
				FileReference: doc.FileReference,
				ThumbSize:     thumbType,
			}
		}
		if loc != nil {
			tasks = append(tasks, dlTask{idx: i, loc: loc})
		}
	}
	if onUpdate != nil {
		onUpdate()
	}

	// 2. Progressively stream crisp thumbnails one-by-one as each finishes
	for _, t := range tasks {
		task := t
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var buf bytes.Buffer
			if _, err := dl.Download(client.API(), task.loc).Stream(tctx, &buf); err == nil && buf.Len() > 100 {
				dataURL := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
				mu.Lock()
				candidates[task.idx]["thumb_data_url"] = dataURL
				shouldEmit := onUpdate != nil && time.Since(lastEmit) >= 180*time.Millisecond
				if shouldEmit {
					lastEmit = time.Now()
					onUpdate()
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if onUpdate != nil {
		mu.Lock()
		onUpdate()
		mu.Unlock()
	}
}

// ------------------------------------------------------------------
// Manual Telegram Desktop Export (result.json) Importer
// ------------------------------------------------------------------
type desktopExport struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	ID       int64  `json:"id"`
	Messages []struct {
		ID              int     `json:"id"`
		Type            string  `json:"type"`
		Date            string  `json:"date"`
		Photo           string  `json:"photo"`
		File            string  `json:"file"`
		MediaType       string  `json:"media_type"`
		MimeType        string  `json:"mime_type"`
		DurationSeconds float64 `json:"duration_seconds"`
		Text            any     `json:"text"`
	} `json:"messages"`
}

func flattenExportText(raw any) string {
	switch v := raw.(type) {
	case string:
		return v
	case []any:
		var sb strings.Builder
		for _, item := range v {
			switch p := item.(type) {
			case string:
				sb.WriteString(p)
			case map[string]any:
				if t, ok := p["text"].(string); ok {
					sb.WriteString(t)
				}
			}
		}
		return sb.String()
	default:
		return ""
	}
}

func ImportDesktopExport(cfg protocol.Config, exportDir string, mediaType string) error {
	cleaned := strings.TrimSpace(exportDir)
	if cleaned == "" {
		return fmt.Errorf("请填写 Telegram Desktop 导出目录路径（包含 result.json 的文件夹）")
	}
	jsonPath := cleaned
	baseDir := cleaned
	if st, err := os.Stat(cleaned); err == nil && st.IsDir() {
		jsonPath = filepath.Join(cleaned, "result.json")
	} else {
		baseDir = filepath.Dir(cleaned)
	}
	rawBytes, err := os.ReadFile(jsonPath)
	if err != nil {
		return fmt.Errorf("读取 result.json 失败: %w", err)
	}
	var exp desktopExport
	if err := json.Unmarshal(rawBytes, &exp); err != nil {
		return fmt.Errorf("解析 result.json 失败: %w", err)
	}

	type expItem struct {
		absPath string
		relName string
		refID   string
		caption string
		dur     float64
		kind    string
	}
	minBytes := int64(cfg.MinFileKB) * 1024
	var queue []expItem
	var refIDs []string

	for _, m := range exp.Messages {
		if m.Type != "message" {
			continue
		}
		rel := ""
		kind := ""
		if m.Photo != "" && !strings.HasPrefix(m.Photo, "(") {
			rel = m.Photo
			kind = "image"
		} else if m.File != "" && !strings.HasPrefix(m.File, "(") {
			mime := strings.ToLower(m.MimeType)
			ext := strings.ToLower(filepath.Ext(m.File))
			if m.MediaType == "video_file" || strings.HasPrefix(mime, "video/") || ext == ".mp4" || ext == ".mov" || ext == ".mkv" || ext == ".webm" {
				rel = m.File
				kind = "video"
			} else if strings.HasPrefix(mime, "image/") && !strings.Contains(mime, "webp") {
				rel = m.File
				kind = "image"
			}
		}
		if rel == "" {
			continue
		}
		if mediaType == "video" && kind != "video" {
			continue
		}
		if mediaType == "image" && kind != "image" {
			continue
		}
		abs := filepath.Join(baseDir, filepath.FromSlash(rel))
		info, err := os.Stat(abs)
		if err != nil || info.IsDir() {
			continue
		}
		if kind == "image" && minBytes > 0 && info.Size() < minBytes {
			continue
		}
		refID := fmt.Sprintf("tg:%d:%d", exp.ID, m.ID)
		queue = append(queue, expItem{
			absPath: abs,
			relName: filepath.Base(abs),
			refID:   refID,
			caption: flattenExportText(m.Text),
			dur:     m.DurationSeconds,
			kind:    kind,
		})
		refIDs = append(refIDs, refID)
	}

	if len(queue) == 0 {
		protocol.EmitProgress(1.0, "导出目录中未发现可导入的图片或视频")
		protocol.EmitResult(map[string]any{"imported": 0, "skipped": 0})
		return nil
	}

	cv := cinevec.New(cfg.APIURL, cfg.APIToken)
	existing := cv.CheckExisting(refIDs)
	var todo []expItem
	for _, it := range queue {
		if !existing[it.refID] {
			todo = append(todo, it)
		}
	}
	if len(todo) == 0 {
		protocol.EmitProgress(1.0, fmt.Sprintf("全部 %d 条导出媒体均已入库，已自动去重跳过", len(queue)))
		protocol.EmitResult(map[string]any{"imported": 0, "skipped": len(queue)})
		return nil
	}

	imported := 0
	for i, it := range todo {
		pct := 0.05 + 0.92*float64(i)/float64(len(todo))
		protocol.EmitProgress(pct, fmt.Sprintf("导入导出记录 %d/%d: %s", i+1, len(todo), it.relName))
		meta := cinevec.ImportMeta{
			RelativePath:    it.relName,
			DisplayName:     it.relName,
			RefID:           it.refID,
			SourceURL:       fmt.Sprintf("https://t.me/c/%d/%s", exp.ID, strings.TrimPrefix(it.refID, fmt.Sprintf("tg:%d:", exp.ID))),
			Description:     cleanDescription(it.caption),
			Tags:            extractTags(it.caption, cfg.DefaultTags),
			PluginID:        cfg.PluginID,
			StoreOriginal:   cfg.StoreOriginal,
			Vectorize:       true,
			DurationSeconds: it.dur,
		}
		if err := cv.UploadImport(it.absPath, meta); err != nil {
			protocol.EmitLog(fmt.Sprintf("导入失败 %s: %v", it.relName, err))
		} else {
			imported++
			protocol.EmitLog(fmt.Sprintf("已导入: %s", it.relName))
		}
	}
	protocol.EmitProgress(1.0, fmt.Sprintf("导出目录导入完成：成功 %d 条（跳过已存在 %d 条）", imported, len(queue)-len(todo)))
	protocol.EmitResult(map[string]any{"imported": imported, "skipped": len(queue) - len(todo)})
	return nil
}
