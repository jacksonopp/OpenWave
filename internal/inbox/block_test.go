package inbox

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/jacksonopp/openwaves/internal/activity"
)

func TestBlock_MemoryStore(t *testing.T) {
	store := NewMemoryBlockStore()

	// Block
	if err := store.Block("station1", "http://badactor.example.com"); err != nil {
		t.Fatalf("Block: %v", err)
	}

	// IsBlocked (true)
	blocked, err := store.IsBlocked("station1", "http://badactor.example.com")
	if err != nil {
		t.Fatalf("IsBlocked: %v", err)
	}
	if !blocked {
		t.Error("expected IsBlocked to return true for blocked actor")
	}

	// List
	urls, err := store.List("station1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(urls) != 1 || urls[0] != "http://badactor.example.com" {
		t.Errorf("expected 1 url in list, got %v", urls)
	}

	// Unblock
	if err := store.Unblock("station1", "http://badactor.example.com"); err != nil {
		t.Fatalf("Unblock: %v", err)
	}

	// IsBlocked (false after unblock)
	blocked, err = store.IsBlocked("station1", "http://badactor.example.com")
	if err != nil {
		t.Fatalf("IsBlocked: %v", err)
	}
	if blocked {
		t.Error("expected IsBlocked to return false after Unblock")
	}
}

func TestHandler_Follow_Blocked(t *testing.T) {
	var (
		rejectReceived bool
		mu             sync.Mutex
	)

	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(map[string]string{
				"inbox": "http://" + r.Host + "/inbox",
			})
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/inbox" {
			mu.Lock()
			rejectReceived = true
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer remote.Close()

	cfg := testConfig("open")
	fs := NewMemoryStore()
	bs := NewMemoryBlockStore()
	// Block the remote actor
	_ = bs.Block("teststation", remote.URL)

	router := makeRouterWithStores(cfg, fs, nil, bs)

	followBody, _ := json.Marshal(activity.Activity{
		Type:  "Follow",
		Actor: remote.URL,
	})

	rr := postInbox(router, string(followBody))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	time.Sleep(50 * time.Millisecond)

	followers, _ := fs.List("teststation")
	if len(followers) != 0 {
		t.Errorf("expected 0 followers for blocked actor, got %d", len(followers))
	}

	mu.Lock()
	defer mu.Unlock()
	if !rejectReceived {
		t.Error("expected Reject to be sent to blocked actor")
	}
}
