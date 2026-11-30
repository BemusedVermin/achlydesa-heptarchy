package kernel

import (
	"sync"
	"testing"
)

func TestNewUIDNeverRepeatsUnderConcurrentUse(t *testing.T) {
	w := NewWorld(1)
	const workers = 8
	uids := make(chan UID, workers*100)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range 100 {
				uids <- w.NewUID()
			}
		})
	}
	wg.Wait()
	close(uids)
	seen := map[UID]bool{}
	for uid := range uids {
		if uid == 0 || seen[uid] {
			t.Fatalf("UID %d handed out twice or zero", uid)
		}
		seen[uid] = true
	}
}
