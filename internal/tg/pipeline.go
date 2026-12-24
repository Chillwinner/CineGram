package tg

import (
	"fmt"
	"sync"
	"time"
)

type tgPipelineStage struct {
	ID      string `json:"id"`
	Waiting int    `json:"waiting"`
	Running int    `json:"running"`
	Done    int    `json:"done"`
	Failed  int    `json:"failed"`
	Skipped int    `json:"skipped,omitempty"`
}

type tgPipelineItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Stage      string `json:"stage"`
	Status     string `json:"status"`
	Detail     string `json:"detail,omitempty"`
	BytesDone  int64  `json:"bytes_done,omitempty"`
	BytesTotal int64  `json:"bytes_total,omitempty"`
	Error      string `json:"error,omitempty"`
}

type tgPipelineSeed struct {
	ID   string
	Name string
	Size int64
}

type tgPipelineTracker struct {
	mu       sync.Mutex
	source   string
	total    int
	scanRun  int
	scanDone int
	items    map[string]*tgPipelineItem
	order    []string
	lastEmit time.Time
	emitFn   func(any)
}

func newTGPipelineTracker(source string, emitFn func(any)) *tgPipelineTracker {
	return &tgPipelineTracker{
		source: source,
		items:  make(map[string]*tgPipelineItem),
		emitFn: emitFn,
	}
}

func fmtTGSize(b int64) string {
	if b <= 0 {
		return "0 MB"
	}
	if b < 1024*1024 {
		return fmt.Sprintf("%.0f KB", float64(b)/1024.0)
	}
	return fmt.Sprintf("%.1f MB", float64(b)/(1024.0*1024.0))
}

func (p *tgPipelineTracker) SetScanning(running bool, total int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if running {
		p.scanRun = 1
	} else {
		p.scanRun = 0
		p.scanDone = total
	}
	p.total = total
	p.emitLocked(true)
}

func (p *tgPipelineTracker) InitItems(todo []tgPipelineSeed, skipped []tgPipelineSeed) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.scanRun = 0
	p.total = len(todo) + len(skipped)
	p.scanDone = p.total
	for _, it := range skipped {
		p.order = append(p.order, it.ID)
		p.items[it.ID] = &tgPipelineItem{
			ID:     it.ID,
			Name:   it.Name,
			Stage:  "done",
			Status: "skipped",
			Detail: "已存在，跳过",
		}
	}
	for _, it := range todo {
		p.order = append(p.order, it.ID)
		p.items[it.ID] = &tgPipelineItem{
			ID:         it.ID,
			Name:       it.Name,
			Stage:      "download",
			Status:     "waiting",
			Detail:     "等待拉取",
			BytesTotal: it.Size,
		}
	}
	p.emitLocked(true)
}

func (p *tgPipelineTracker) UpdateItem(id, stage, status, detail string, bytesDone, bytesTotal int64, errMsg string, force bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	it, ok := p.items[id]
	if !ok {
		return
	}
	it.Stage = stage
	it.Status = status
	it.Detail = detail
	if bytesDone >= 0 {
		it.BytesDone = bytesDone
	}
	if bytesTotal > 0 {
		it.BytesTotal = bytesTotal
	}
	it.Error = errMsg
	p.emitLocked(force)
}

func (p *tgPipelineTracker) Snapshot() map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.buildSnapshotLocked()
}

func (p *tgPipelineTracker) emitLocked(force bool) {
	if p.emitFn == nil {
		return
	}
	if !force && time.Since(p.lastEmit) < 250*time.Millisecond {
		return
	}
	p.lastEmit = time.Now()
	p.emitFn(p.buildSnapshotLocked())
}

func (p *tgPipelineTracker) buildSnapshotLocked() map[string]any {
	dlWait, dlRun, dlDone, dlFail := 0, 0, 0, 0
	upWait, upRun, upDone, upFail := 0, 0, 0, 0
	doneOK, doneSkip, doneFail := 0, 0, 0

	var runningItems, failedItems, doneItems, waitingItems []tgPipelineItem
	for _, id := range p.order {
		it := p.items[id]
		if it == nil {
			continue
		}
		switch it.Stage {
		case "download":
			switch it.Status {
			case "waiting":
				dlWait++
				waitingItems = append(waitingItems, *it)
			case "running":
				dlRun++
				runningItems = append(runningItems, *it)
			case "failed":
				dlFail++
				doneFail++
				failedItems = append(failedItems, *it)
			}
		case "upload":
			dlDone++
			switch it.Status {
			case "waiting":
				upWait++
				waitingItems = append(waitingItems, *it)
			case "running":
				upRun++
				runningItems = append(runningItems, *it)
			case "failed":
				upFail++
				doneFail++
				failedItems = append(failedItems, *it)
			}
		case "done":
			if it.Status == "completed" {
				dlDone++
				upDone++
				doneOK++
				doneItems = append(doneItems, *it)
			} else if it.Status == "skipped" {
				doneSkip++
				doneItems = append(doneItems, *it)
			} else if it.Status == "failed" {
				doneFail++
				failedItems = append(failedItems, *it)
			}
		}
	}

	const maxItems = 80
	capped := make([]tgPipelineItem, 0, maxItems)
	appendSlice := func(src []tgPipelineItem) {
		for _, el := range src {
			if len(capped) >= maxItems {
				return
			}
			capped = append(capped, el)
		}
	}
	appendSlice(runningItems)
	appendSlice(failedItems)
	if len(doneItems) > 25 && len(capped)+len(doneItems)+len(waitingItems) > maxItems {
		doneItems = doneItems[len(doneItems)-25:]
	}
	appendSlice(doneItems)
	appendSlice(waitingItems)

	stages := []tgPipelineStage{
		{ID: "scan", Waiting: 0, Running: p.scanRun, Done: p.scanDone, Failed: 0},
		{ID: "download", Waiting: dlWait, Running: dlRun, Done: dlDone, Failed: dlFail},
		{ID: "upload", Waiting: upWait, Running: upRun, Done: upDone, Failed: upFail},
		{ID: "done", Waiting: 0, Running: 0, Done: doneOK, Failed: doneFail, Skipped: doneSkip},
	}
	return map[string]any{
		"source":     p.source,
		"total":      p.total,
		"updated_at": time.Now().UTC().Format(time.RFC3339),
		"stages":     stages,
		"items":      capped,
	}
}
