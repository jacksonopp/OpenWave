package announce

import (
	"log/slog"

	"github.com/jacksonopp/openwaves/internal/activity"
	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/inbox"
)

// Announcer fans out ActivityPub Announce activities to all followers of a station
// when it transitions from offline to live.
type Announcer struct {
	store  inbox.Store
	cfg    *config.Config
	sendFn func(inboxURL string, payload interface{})
}

// New returns an Announcer backed by the given follower store and config.
func New(store inbox.Store, cfg *config.Config) *Announcer {
	return &Announcer{store: store, cfg: cfg, sendFn: inbox.SendActivity}
}

// NotifyGoLive sends an Announce activity to all followers of username.
// It is safe to call in a goroutine; fan-out is fire-and-forget.
func (a *Announcer) NotifyGoLive(username string) {
	stationURL := a.cfg.BaseURL() + "/stations/" + username
	manifestURL := stationURL + "/hls/stream.m3u8"

	ann := activity.Announce{
		Context: "https://www.w3.org/ns/activitystreams",
		Type:    "Announce",
		Actor:   stationURL,
		Object:  stationURL,
		URL:     manifestURL,
	}

	followers, err := a.store.List(username)
	if err != nil {
		slog.Error("announce: failed to list followers", "username", username, "err", err)
		return
	}
	if len(followers) == 0 {
		return
	}

	slog.Info("announce: station is now live", "username", username, "followers", len(followers))
	for _, f := range followers {
		a.sendFn(f.InboxURL, ann)
	}
}
