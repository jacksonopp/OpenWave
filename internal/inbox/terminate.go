package inbox

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/jacksonopp/openwaves/internal/activity"
	"github.com/jacksonopp/openwaves/internal/hls"
	"github.com/jacksonopp/openwaves/internal/httpsig"
	"github.com/jacksonopp/openwaves/internal/keystore"
)

// terminatePropagateTimeout is the maximum time to wait for downstream followers
// to acknowledge a TerminateStream propagation.
const terminatePropagateTimeout = 5 * time.Second

// TerminateStation clears the HLS store for username, propagates TerminateStream
// to all known followers, and calls onTerminate if non-nil.
// This is called by both the inbox handler and the admin handler.
// If ks is non-nil, outgoing TerminateStream activities are HTTP-signed.
func TerminateStation(username, stationURL string, hlsStore *hls.Store, followerStore Store, ks *keystore.Store, onTerminate func(string)) {
	TerminateStationBounded(context.Background(), username, stationURL, hlsStore, followerStore, ks, onTerminate)
}

// TerminateStationBounded purges the HLS store for username immediately (synchronous),
// then propagates TerminateStream to followers with a bounded deadline so the entire
// operation — including network propagation — completes within 5 seconds regardless of
// follower reachability (SC-004, Principle I).
//
// The provided ctx controls the outer deadline; an inner 5s timeout is always applied.
func TerminateStationBounded(ctx context.Context, username, stationURL string, hlsStore *hls.Store, followerStore Store, ks *keystore.Store, onTerminate func(string)) {
	ts := activity.TerminateStream{
		Type:   "TerminateStream",
		Actor:  stationURL,
		Object: stationURL,
	}

	// Purge is always synchronous and immediate.
	hlsStore.Suspend(username)

	followers, err := followerStore.List(username)
	if err != nil {
		slog.Error("inbox: failed to list followers", "username", username, "err", err)
	}

	if len(followers) > 0 {
		var keyID string
		var privKey *rsa.PrivateKey
		if ks != nil && stationURL != "" {
			keyID = stationURL + "#main-key"
			privKey = ks.PrivateKey(username)
		}

		// Bound propagation to 5s; a context with a tighter deadline is respected.
		propCtx, cancel := context.WithTimeout(ctx, terminatePropagateTimeout)
		defer cancel()

		var wg sync.WaitGroup
		for _, f := range followers {
			wg.Add(1)
			go func(inboxURL string) {
				defer wg.Done()
				sendTerminate(propCtx, inboxURL, ts, keyID, privKey)
			}(f.InboxURL)
		}

		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()

		select {
		case <-done:
		case <-propCtx.Done():
			slog.Warn("inbox: TerminateStream propagation timed out", "username", username)
		}

		slog.Info("inbox: propagated TerminateStream", "followers", len(followers), "username", username)
	}

	if onTerminate != nil {
		onTerminate(username)
	}
}

// sendTerminate POSTs a TerminateStream activity to a single follower inbox, respecting ctx.
func sendTerminate(ctx context.Context, inboxURL string, ts activity.TerminateStream, keyID string, priv *rsa.PrivateKey) {
	data, err := json.Marshal(ts)
	if err != nil {
		slog.Error("inbox: marshal error sending TerminateStream", "inbox_url", inboxURL, "err", err)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, inboxURL, bytes.NewReader(data))
	if err != nil {
		slog.Error("inbox: failed to create TerminateStream request", "inbox_url", inboxURL, "err", err)
		return
	}
	req.Header.Set("Content-Type", "application/activity+json")

	if priv != nil && keyID != "" {
		if err := httpsig.Sign(req, data, keyID, priv); err != nil {
			slog.Error("inbox: failed to sign TerminateStream", "inbox_url", inboxURL, "err", err)
		}
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		slog.Error("inbox: HTTP error sending TerminateStream", "inbox_url", inboxURL, "err", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		slog.Warn("inbox: remote returned non-2xx for TerminateStream", "inbox_url", inboxURL, "status", resp.StatusCode)
	}
}
