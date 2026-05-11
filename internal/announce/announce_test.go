package announce

import (
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/inbox"
)

const testYAML = `
domain: "example.com"
scheme: "https"
registration: "open"
keys_dir: "testkeys"
database:
  driver: sqlite
  dsn: ":memory:"
stations:
  - username: "morning-vibes"
    name: "Morning Vibes"
    summary: "A test station."
    license_territory: ["*"]
    relay_policy: "open"
`

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

func newTestAnnouncer(t *testing.T, store inbox.Store) (*Announcer, *[]string) {
	t.Helper()
	path := writeTempConfig(t, testYAML)
	cfg, err := config.LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}

	var mu sync.Mutex
	var calls []string

	a := New(store, cfg)
	a.sendFn = func(inboxURL string, _ interface{}) {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, inboxURL)
	}
	return a, &calls
}

func TestNotifyGoLive_NoFollowers(t *testing.T) {
	store := inbox.NewMemoryStore()
	a, calls := newTestAnnouncer(t, store)

	a.NotifyGoLive("morning-vibes")

	if len(*calls) != 0 {
		t.Errorf("expected 0 sends, got %d", len(*calls))
	}
}

func TestNotifyGoLive_SingleFollower(t *testing.T) {
	store := inbox.NewMemoryStore()
	_ = store.Add("morning-vibes", inbox.Follower{
		ActorURL: "https://relay.example.com/actor",
		InboxURL: "https://relay.example.com/inbox",
	})

	a, calls := newTestAnnouncer(t, store)
	a.NotifyGoLive("morning-vibes")

	if len(*calls) != 1 {
		t.Fatalf("expected 1 send, got %d", len(*calls))
	}
	if (*calls)[0] != "https://relay.example.com/inbox" {
		t.Errorf("wrong inbox URL: %q", (*calls)[0])
	}
}

func TestNotifyGoLive_MultipleFollowers(t *testing.T) {
	store := inbox.NewMemoryStore()
	for i := 0; i < 3; i++ {
		_ = store.Add("morning-vibes", inbox.Follower{
			ActorURL: fmt.Sprintf("https://server%d.example.com/actor", i),
			InboxURL: fmt.Sprintf("https://server%d.example.com/inbox", i),
		})
	}

	a, calls := newTestAnnouncer(t, store)
	a.NotifyGoLive("morning-vibes")

	if len(*calls) != 3 {
		t.Errorf("expected 3 sends, got %d", len(*calls))
	}
}

func TestNotifyGoLive_StationIsolation(t *testing.T) {
	store := inbox.NewMemoryStore()
	_ = store.Add("morning-vibes", inbox.Follower{
		ActorURL: "https://relay.example.com/actor",
		InboxURL: "https://relay.example.com/inbox",
	})
	_ = store.Add("other-station", inbox.Follower{
		ActorURL: "https://other.example.com/actor",
		InboxURL: "https://other.example.com/inbox",
	})

	a, calls := newTestAnnouncer(t, store)
	a.NotifyGoLive("morning-vibes")

	if len(*calls) != 1 {
		t.Fatalf("expected 1 send (only morning-vibes followers), got %d", len(*calls))
	}
	if (*calls)[0] != "https://relay.example.com/inbox" {
		t.Errorf("wrong inbox URL: %q", (*calls)[0])
	}
}

// errStore returns an error from List to simulate a DB failure.
type errStore struct{}

func (e errStore) Add(string, inbox.Follower) error          { return nil }
func (e errStore) Remove(string, string) error               { return nil }
func (e errStore) List(string) ([]inbox.Follower, error)     { return nil, fmt.Errorf("db error") }

func TestNotifyGoLive_StoreError(t *testing.T) {
	a, calls := newTestAnnouncer(t, errStore{})
	a.NotifyGoLive("morning-vibes") // should log and not panic

	if len(*calls) != 0 {
		t.Errorf("expected no sends on store error, got %d", len(*calls))
	}
}
