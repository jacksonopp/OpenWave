package inbox

import (
	"log"

	"github.com/jacksonopp/openwaves/internal/activity"
	"github.com/jacksonopp/openwaves/internal/hls"
	"github.com/jacksonopp/openwaves/internal/keystore"
)

// TerminateStation clears the HLS store for username, propagates TerminateStream
// to all known followers, and calls onTerminate if non-nil.
// This is called by both the inbox handler and the admin handler.
// If ks is non-nil, outgoing TerminateStream activities are HTTP-signed.
func TerminateStation(username, stationURL string, hlsStore *hls.Store, followerStore Store, ks *keystore.Store, onTerminate func(string)) {
	ts := activity.TerminateStream{
		Type:   "TerminateStream",
		Actor:  username,
		Object: username,
	}
	hlsStore.Suspend(username)
	followers, err := followerStore.List(username)
	if err != nil {
		log.Printf("inbox: failed to list followers for %s: %v", username, err)
	}

	var keyID string
	if ks != nil && stationURL != "" {
		keyID = stationURL + "#main-key"
	}

	for _, f := range followers {
		if ks != nil && keyID != "" {
			SendSignedActivity(f.InboxURL, ts, keyID, ks.PrivateKey(username))
		} else {
			SendActivity(f.InboxURL, ts)
		}
	}
	if len(followers) > 0 {
		log.Printf("inbox: propagated TerminateStream to %d follower(s) of %s", len(followers), username)
	}
	if onTerminate != nil {
		onTerminate(username)
	}
}
