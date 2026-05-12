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

func TestAllowlist_MemoryStore(t *testing.T) {
	store := NewMemoryAllowlistStore()

	// Add
	if err := store.Add("station1", "http://actor1.example.com"); err != nil {
		t.Fatalf("Add: %v", err)
	}

	// Contains (present)
	found, err := store.Contains("station1", "http://actor1.example.com")
	if err != nil {
		t.Fatalf("Contains: %v", err)
	}
	if !found {
		t.Error("expected Contains to return true for added actor")
	}

	// Contains (not present)
	found, err = store.Contains("station1", "http://notinlist.example.com")
	if err != nil {
		t.Fatalf("Contains: %v", err)
	}
	if found {
		t.Error("expected Contains to return false for unlisted actor")
	}

	// List
	urls, err := store.List("station1")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(urls) != 1 || urls[0] != "http://actor1.example.com" {
		t.Errorf("expected 1 url in list, got %v", urls)
	}

	// Remove
	if err := store.Remove("station1", "http://actor1.example.com"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	found, _ = store.Contains("station1", "http://actor1.example.com")
	if found {
		t.Error("expected Contains to return false after Remove")
	}
}

func TestHandler_Follow_Allowlist_Accepted(t *testing.T) {
	var (
		acceptReceived bool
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
			acceptReceived = true
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer remote.Close()

	cfg := testConfig("allowlist")
	fs := NewMemoryStore()
	als := NewMemoryAllowlistStore()
	// Actor is in the allowlist
	_ = als.Add("teststation", remote.URL)

	router := makeRouterWithStores(cfg, fs, als, nil)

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
	if len(followers) != 1 {
		t.Fatalf("expected 1 follower, got %d", len(followers))
	}

	mu.Lock()
	defer mu.Unlock()
	if !acceptReceived {
		t.Error("expected Accept to be sent to allowlisted actor")
	}
}

func TestHandler_Follow_Allowlist_Rejected(t *testing.T) {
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

	cfg := testConfig("allowlist")
	fs := NewMemoryStore()
	als := NewMemoryAllowlistStore()
	// Actor is NOT in the allowlist

	router := makeRouterWithStores(cfg, fs, als, nil)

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
		t.Errorf("expected 0 followers for non-allowlisted actor, got %d", len(followers))
	}

	mu.Lock()
	defer mu.Unlock()
	if !rejectReceived {
		t.Error("expected Reject to be sent to non-allowlisted actor")
	}
}
