package ingest

import (
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
	"github.com/jacksonopp/openwaves/internal/announce"
	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/hls"
	"github.com/jacksonopp/openwaves/internal/keystore"
)

// Handler returns an http.HandlerFunc for POST /stations/{username}/ingest/{filename}.
// The request body must be the raw bytes of a single .ts HLS segment.
// The server signs the segment and adds it to the store.
// If announcer is non-nil, a go-live Announce is sent to all followers on the
// first segment that transitions the station from offline to live.
func Handler(cfg *config.Config, store *hls.Store, ks *keystore.Store, announcer *announce.Announcer) http.HandlerFunc {
	ingestor := NewSegmentIngestor(store, ks)
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		filename := mux.Vars(r)["filename"]
		registry := cfg.Registry()

		if _, ok := registry[username]; !ok && cfg.Registration == config.AdminOnly {
			http.NotFound(w, r)
			return
		}
		if ks.PrivateKey(username) == nil {
			http.Error(w, "no key for station", http.StatusInternalServerError)
			return
		}

		if stationCfg, ok := registry[username]; ok && stationCfg.IngestKey != "" {
			authHeader := r.Header.Get("Authorization")
			expected := "Bearer " + stationCfg.IngestKey
			if authHeader != expected {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}

		if store.IsSuspended(username) {
			http.Error(w, "stream terminated; call stream/start to re-enable ingest", http.StatusServiceUnavailable)
			return
		}

		if !strings.HasSuffix(filename, ".ts") {
			http.Error(w, "filename must end in .ts", http.StatusBadRequest)
			return
		}
		if filename != filepath.Base(filename) || strings.Contains(filename, "..") {
			http.Error(w, "invalid filename", http.StatusBadRequest)
			return
		}

		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusInternalServerError)
			return
		}

		wasLive := store.IsLive(username)

		if err := ingestor.AcceptSegment(username, filename, data); err != nil {
			slog.Error("ingest: segment accept error", "username", username, "filename", filename, "err", err)
			http.Error(w, "ingest error", http.StatusInternalServerError)
			return
		}

		if announcer != nil && !wasLive && store.IsLive(username) {
			go announcer.NotifyGoLive(username)
		}

		w.WriteHeader(http.StatusCreated)
	}
}
