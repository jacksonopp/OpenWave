package inbox

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jacksonopp/openwaves/internal/hls"
	"github.com/jacksonopp/openwaves/internal/keystore"
)

// SC-004: TerminateStation MUST purge the store AND return within 5 seconds even
// when a downstream follower's inbox is unreachable (hangs / times out).
//
// This test calls TerminateStationBounded(ctx, ...) which is added in T008.
// Until T008 is implemented this file will not compile (expected RED state).
func TestConformance_TerminateStation_PurgesWithin5s(t *testing.T) {
	// Blocker: accepts connections, reads headers, but never writes a response.
	// A done channel lets us unblock the handler after the timed call returns,
	// so httptest.Server.Close() can drain without a 30s sleep.
	done := make(chan struct{})
	blocker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-done:
		case <-time.After(30 * time.Second):
		}
	}))
	t.Cleanup(func() {
		close(done)
		blocker.CloseClientConnections()
		blocker.Close()
	})

	hlsStore := hls.NewStore(10)
	hlsStore.Add("alice", hls.Segment{Filename: "seg0001.ts", Data: []byte("data"), SeqNum: 1})

	followerStore := NewFollowerStore()
	if err := followerStore.Add("alice", Follower{
		ActorURL: blocker.URL,
		InboxURL: blocker.URL + "/inbox",
	}); err != nil {
		t.Fatalf("failed to add follower: %v", err)
	}

	ks := keystore.NewStore(t.TempDir())

	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()

	start := time.Now()
	// TerminateStationBounded is the context-aware version added in T008.
	TerminateStationBounded(ctx, "alice", "http://example.com/stations/alice", hlsStore, followerStore, ks, nil)
	elapsed := time.Since(start)

	if segs := hlsStore.Segments("alice"); len(segs) != 0 {
		t.Errorf("SC-004: store must be cleared after TerminateStation; got %d segment(s)", len(segs))
	}

	if elapsed > 6*time.Second {
		t.Errorf("SC-004: TerminateStation must complete within 5s with unreachable follower; took %v", elapsed)
	}
}
