package inbox

import (
	"bytes"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/jacksonopp/openwaves/internal/activity"
	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/httpsig"
	"github.com/jacksonopp/openwaves/internal/keystore"
)

// Handler returns an http.HandlerFunc for POST /stations/{username}/inbox.
// It accepts Follow and ProofOfListen activities from external servers.
// If onTerminate is non-nil (relay servers), TerminateStream activities invoke the callback.
// If onTerminate is nil (source servers), TerminateStream is silently accepted with 202.
//
// ks and verifier are both nil-safe:
//   - verifier == nil: skip signature verification entirely (dev/test mode)
//   - ks == nil: Accept/Reject are sent unsigned (backward compat)
//   - cfg.RequireHTTPSig: when true, unsigned/invalid requests are rejected with 401
func Handler(cfg *config.Config, followerStore Store, onTerminate func(actorURL, username string), ks *keystore.Store, verifier *httpsig.Verifier, allowlistStore AllowlistStore, blockStore BlockStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		username := vars["username"]

		registry := cfg.Registry()
		stationCfg, ok := registry[username]
		if !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}

		if verifier != nil {
			if err := verifier.Verify(r, body); err != nil {
				slog.Warn("inbox: signature verification failed", "remote_addr", r.RemoteAddr, "err", err)
				if cfg.RequireHTTPSig {
					http.Error(w, "invalid HTTP signature", http.StatusUnauthorized)
					return
				}
			}
		}

		var act activity.Activity
		if err := json.Unmarshal(body, &act); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		stationURL := fmt.Sprintf("%s/stations/%s", cfg.BaseURL(), username)

		switch act.Type {
		case "Follow":
			handleFollow(w, act, body, stationCfg, stationURL, followerStore, ks, allowlistStore, blockStore)
		case "TerminateStream":
			var ts activity.TerminateStream
			if err := json.Unmarshal(body, &ts); err != nil {
				http.Error(w, "invalid TerminateStream", http.StatusBadRequest)
				return
			}
			if onTerminate != nil {
				onTerminate(ts.Actor, username)
			}
			w.WriteHeader(http.StatusAccepted)
			return
		case "ProofOfListen":
			var pol activity.ProofOfListen
			if err := json.Unmarshal(body, &pol); err != nil {
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			slog.Info("inbox: ProofOfListen received", "actor", pol.Actor, "listener_count", pol.ListenerCount, "timestamp", pol.Timestamp)
			w.WriteHeader(http.StatusOK)
		default:
			// Unknown activity types are silently accepted to avoid leaking information.
			w.WriteHeader(http.StatusAccepted)
		}
	}
}

func handleFollow(w http.ResponseWriter, act activity.Activity, rawBody []byte, stationCfg config.StationConfig, stationURL string, followerStore Store, ks *keystore.Store, allowlistStore AllowlistStore, blockStore BlockStore) {
	remote, err := httpsig.FetchActor(act.Actor)
	if err != nil {
		slog.Error("inbox: failed to fetch remote actor", "actor", act.Actor, "err", err)
		// Still return 200; the follow request was received even if we can't respond.
		w.WriteHeader(http.StatusOK)
		return
	}

	var priv *rsa.PrivateKey
	var keyID string
	if ks != nil {
		priv = ks.PrivateKey(stationCfg.Username)
		keyID = stationURL + "#main-key"
	}

	if stationCfg.RelayPolicy == "closed" {
		reject := activity.Reject{
			Type:   "Reject",
			Actor:  stationURL,
			Object: act,
		}
		sendActivity(remote.Inbox, reject, keyID, priv)
		w.WriteHeader(http.StatusOK)
		return
	}

	// Check block list: blocked actors are always rejected.
	if blockStore != nil {
		blocked, err := blockStore.IsBlocked(stationCfg.Username, act.Actor)
		if err != nil {
			slog.Error("inbox: error checking block list", "actor", act.Actor, "err", err)
			// Conservative: treat as blocked on error.
			blocked = true
		}
		if blocked {
			reject := activity.Reject{
				Type:   "Reject",
				Actor:  stationURL,
				Object: act,
			}
			sendActivity(remote.Inbox, reject, keyID, priv)
			w.WriteHeader(http.StatusOK)
			return
		}
	}

	// Check allowlist: if policy is "allowlist", actor must be in the list.
	if stationCfg.RelayPolicy == "allowlist" && allowlistStore != nil {
		allowed, err := allowlistStore.Contains(stationCfg.Username, act.Actor)
		if err != nil {
			slog.Error("inbox: error checking allowlist", "actor", act.Actor, "err", err)
			// Conservative: reject on error.
			allowed = false
		}
		if !allowed {
			reject := activity.Reject{
				Type:   "Reject",
				Actor:  stationURL,
				Object: act,
			}
			sendActivity(remote.Inbox, reject, keyID, priv)
			w.WriteHeader(http.StatusOK)
			return
		}
	}

	if err := followerStore.Add(stationCfg.Username, Follower{
		ActorURL: act.Actor,
		InboxURL: remote.Inbox,
	}); err != nil {
		slog.Error("inbox: failed to persist follower", "actor", act.Actor, "err", err)
	}

	accept := activity.Accept{
		Type:   "Accept",
		Actor:  stationURL,
		Object: act,
	}
	sendActivity(remote.Inbox, accept, keyID, priv)
	w.WriteHeader(http.StatusOK)
}

// sendActivity marshals payload and POSTs it to inboxURL in a fire-and-forget goroutine.
// If priv is non-nil, the request is signed with an HTTP Signature using keyID.
func sendActivity(inboxURL string, payload interface{}, keyID string, priv *rsa.PrivateKey) {
	go func() {
		data, err := json.Marshal(payload)
		if err != nil {
			slog.Error("inbox: marshal error", "inbox_url", inboxURL, "err", err)
			return
		}

		req, err := http.NewRequest(http.MethodPost, inboxURL, bytes.NewReader(data))
		if err != nil {
			slog.Error("inbox: failed to create request", "inbox_url", inboxURL, "err", err)
			return
		}
		req.Header.Set("Content-Type", "application/activity+json")

		if priv != nil && keyID != "" {
			if err := httpsig.Sign(req, data, keyID, priv); err != nil {
				slog.Error("inbox: failed to sign request", "inbox_url", inboxURL, "err", err)
			}
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			slog.Error("inbox: HTTP error sending", "inbox_url", inboxURL, "err", err)
			return
		}
		resp.Body.Close()
		if resp.StatusCode >= 400 {
			slog.Warn("inbox: remote returned non-2xx", "inbox_url", inboxURL, "status", resp.StatusCode)
		}
	}()
}

// SendActivity marshals payload and POSTs it unsigned to inboxURL in a fire-and-forget goroutine.
// Use this for activities where no signing key is available (e.g. announce fan-out).
func SendActivity(inboxURL string, payload interface{}) {
	sendActivity(inboxURL, payload, "", nil)
}

// SendSignedActivity marshals payload, signs it with keyID+priv, and POSTs to inboxURL.
func SendSignedActivity(inboxURL string, payload interface{}, keyID string, priv *rsa.PrivateKey) {
	sendActivity(inboxURL, payload, keyID, priv)
}
