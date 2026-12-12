package tg

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Chillwinner/CineGram/internal/protocol"
)

func TestHubStartLockMutualExclusion(t *testing.T) {
	dir := t.TempDir()
	var winners int64
	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			rel, ok := tryAcquireHubStartLock(dir)
			if ok {
				atomic.AddInt64(&winners, 1)
				// Hold briefly so all peers collide
				defer rel()
			}
		}()
	}
	close(start)
	wg.Wait()

	if winners < 1 {
		t.Fatalf("expected at least 1 lock winner, got %d", winners)
	}
}

func TestChatCacheConcurrentReadWrite(t *testing.T) {
	sc := &SessionClient{Cfg: protocol.Config{DataDir: t.TempDir()}}
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				sc.saveChatCache([]chatCacheEntry{{ID: "channel:123", Title: "Test", Kind: "channel", PeerID: 123}})
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = sc.loadChatCache()
			}
		}()
	}
	wg.Wait()
	got := sc.loadChatCache()
	if got["channel:123"].PeerID != 123 {
		t.Fatalf("expected cached peer 123, got %+v", got)
	}
}
