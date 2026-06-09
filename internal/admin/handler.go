package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/jacksonopp/openwaves/internal/auth"
	"github.com/jacksonopp/openwaves/internal/broadcaster"
	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/hls"
	"github.com/jacksonopp/openwaves/internal/inbox"
	"github.com/jacksonopp/openwaves/internal/keystore"
	"github.com/jacksonopp/openwaves/internal/logstream"
	"github.com/jacksonopp/openwaves/internal/registration"
	"github.com/jacksonopp/openwaves/internal/relay"
)

type contextKey string

const claimsKey contextKey = "auth_claims"

// ClaimsFromContext retrieves auth claims injected by the auth middleware.
func ClaimsFromContext(ctx context.Context) *auth.Claims {
	c, _ := ctx.Value(claimsKey).(*auth.Claims)
	return c
}

// StationStatus is the JSON response type for admin station info.
type StationStatus struct {
	Username      string                 `json:"username"`
	IsLive        bool                   `json:"isLive"`
	SegmentCount  int                    `json:"segmentCount"`
	ListenerCount int                    `json:"listenerCount"`
	IsRelaying    bool                   `json:"isRelaying"`
	IsIngesting   bool                   `json:"isIngesting"`
	AudioInput    broadcaster.AudioInput `json:"audioInput"`
	IsStatic      bool                   `json:"isStatic"`
}

// Handler returns an http.Handler (gorilla/mux sub-router) for all /admin/* routes.
// Mount it at /admin in the main router.
// authStore and jwtSecret are used to validate JWT tokens; authStore may be nil
// during startup before the auth package is initialized (falls back to admin_key only).
func Handler(cfg *config.Config, store *hls.Store, followerStore inbox.Store, relayMgr *relay.Manager, stream *logstream.Stream, bcMgr *broadcaster.Manager, ks *keystore.Store, allowlistStore inbox.AllowlistStore, blockStore inbox.BlockStore, regStore registration.Store, authStore auth.Store, jwtSecret string) http.Handler {
	r := mux.NewRouter()
	r.Use(authMiddleware(cfg.AdminKey, authStore, jwtSecret))
	r.HandleFunc("/admin/stations", listStationsHandler(cfg, store, relayMgr, bcMgr)).Methods(http.MethodGet)
	r.HandleFunc("/admin/stations/{username}", getStationHandler(cfg, store, relayMgr, bcMgr)).Methods(http.MethodGet)
	r.HandleFunc("/admin/stations/{username}/stream/stop", stopStreamHandler(cfg, store, followerStore, relayMgr, bcMgr, ks)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/stream/start", startStreamHandler(cfg, store, bcMgr)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/relay/start", startRelayHandler(cfg, relayMgr)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/relay/stop", stopRelayHandler(cfg, relayMgr)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/ingest/start", startIngestHandler(cfg, bcMgr)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/ingest/stop", stopIngestHandler(cfg, bcMgr)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/ingest/input", setAudioInputHandler(cfg, store, bcMgr)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/hls/clear", clearSegmentsHandler(cfg, store)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/hls/discontinuity", markDiscontinuityHandler(cfg, store)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/allowlist", addAllowlistHandler(allowlistStore)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/allowlist", removeAllowlistHandler(allowlistStore)).Methods(http.MethodDelete)
	r.HandleFunc("/admin/stations/{username}/allowlist", listAllowlistHandler(allowlistStore)).Methods(http.MethodGet)
	r.HandleFunc("/admin/stations/{username}/block", addBlockHandler(blockStore, followerStore)).Methods(http.MethodPost)
	r.HandleFunc("/admin/stations/{username}/block", removeBlockHandler(blockStore)).Methods(http.MethodDelete)
	r.HandleFunc("/admin/stations/{username}/block", listBlockHandler(blockStore)).Methods(http.MethodGet)
	r.HandleFunc("/admin/stations/{username}/followers", listFollowersHandler(followerStore)).Methods(http.MethodGet)
	r.HandleFunc("/admin/channels", createChannelHandler(cfg, ks, bcMgr)).Methods(http.MethodPost)
	r.HandleFunc("/admin/channels/{username}", deleteChannelHandler(cfg)).Methods(http.MethodDelete)
	r.HandleFunc("/admin/registrations", listRegistrationsHandler(regStore)).Methods(http.MethodGet)
	r.HandleFunc("/admin/registrations/{id}/approve", approveRegistrationHandler(cfg, ks, regStore, authStore)).Methods(http.MethodPost)
	r.HandleFunc("/admin/registrations/{id}/reject", rejectRegistrationHandler(regStore)).Methods(http.MethodPost)
	r.HandleFunc("/admin/logs", stream.Handler()).Methods(http.MethodGet)
	return r
}

// authMiddleware accepts either a legacy Bearer admin_key or a valid JWT.
// On success it injects *auth.Claims into the request context (nil for legacy key auth).
func authMiddleware(adminKey string, authStore auth.Store, jwtSecret string) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := auth.ExtractBearer(r)
			if token == "" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			// Legacy admin_key: exact match grants superadmin-equivalent access.
			if adminKey != "" && token == adminKey {
				next.ServeHTTP(w, r)
				return
			}

			// JWT path.
			if jwtSecret == "" || authStore == nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			claims, err := auth.ValidateClaims(token, jwtSecret)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func stationStatus(username string, cfg *config.Config, store *hls.Store, relayMgr *relay.Manager, bcMgr *broadcaster.Manager) StationStatus {
	segs := store.Segments(username)
	return StationStatus{
		Username:      username,
		IsLive:        store.IsLive(username),
		SegmentCount:  len(segs),
		ListenerCount: store.ListenerCount(username),
		IsRelaying:    relayMgr.IsRelaying(username),
		IsIngesting:   bcMgr.IsRunning(username),
		AudioInput:    bcMgr.GetInput(username),
		IsStatic:      cfg.IsStatic(username),
	}
}

func listStationsHandler(cfg *config.Config, store *hls.Store, relayMgr *relay.Manager, bcMgr *broadcaster.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		registry := cfg.Registry()
		statuses := make([]StationStatus, 0, len(registry))
		for username := range registry {
			statuses = append(statuses, stationStatus(username, cfg, store, relayMgr, bcMgr))
		}
		sort.Slice(statuses, func(i, j int) bool {
			return statuses[i].Username < statuses[j].Username
		})
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(statuses)
	}
}

func getStationHandler(cfg *config.Config, store *hls.Store, relayMgr *relay.Manager, bcMgr *broadcaster.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		registry := cfg.Registry()
		if _, ok := registry[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stationStatus(username, cfg, store, relayMgr, bcMgr))
	}
}

func stopStreamHandler(cfg *config.Config, store *hls.Store, followerStore inbox.Store, relayMgr *relay.Manager, bcMgr *broadcaster.Manager, ks *keystore.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		registry := cfg.Registry()
		if _, ok := registry[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}
		bcMgr.Stop(username) //nolint:errcheck — non-fatal if not running
		stationURL := fmt.Sprintf("%s/stations/%s", cfg.BaseURL(), username)
		inbox.TerminateStation(username, stationURL, store, followerStore, ks, nil)
		relayMgr.StopRelay(username)
		slog.Info("admin: stopped stream for station", "username", username)
		w.WriteHeader(http.StatusOK)
	}
}

func startStreamHandler(cfg *config.Config, store *hls.Store, bcMgr *broadcaster.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		registry := cfg.Registry()
		if _, ok := registry[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}
		store.Resume(username)
		store.Clear(username)
		slog.Info("admin: cleared store for station", "username", username)
		if !bcMgr.IsRunning(username) {
			if err := bcMgr.Start(username, cfg.BaseURL()); err != nil {
				slog.Error("admin: failed to start ingest", "username", username, "err", err)
				// non-fatal: stream is resumed, just no audio yet
			}
		}
		w.WriteHeader(http.StatusOK)
	}
}

func startRelayHandler(cfg *config.Config, relayMgr *relay.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		registry := cfg.Registry()
		if _, ok := registry[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}

		var body struct {
			SourceURL string `json:"source_url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(body.SourceURL) == "" {
			http.Error(w, "missing source_url", http.StatusBadRequest)
			return
		}

		// Accept either a station base URL or an HLS manifest URL — normalize to base.
		sourceURL := strings.TrimSuffix(strings.TrimSpace(body.SourceURL), "/hls/stream.m3u8")

		// Territory check: fetch source actor and verify licenseTerritory.
		if err := checkTerritory(cfg.Territory, sourceURL); err != nil {
			slog.Warn("admin: relay denied", "username", username, "err", err)
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}

		selfURL := cfg.BaseURL() + "/stations/" + username
		if err := relayMgr.StartRelay(username, sourceURL, selfURL); err != nil {
			slog.Error("admin: failed to start relay", "username", username, "err", err)
			http.Error(w, "failed to start relay", http.StatusInternalServerError)
			return
		}
		slog.Info("admin: started relay for station", "username", username, "source_url", sourceURL)
		w.WriteHeader(http.StatusOK)
	}
}

// checkTerritory fetches the source station actor and verifies the relay's
// territory is in the source's licenseTerritory list. Returns an error if
// the territory is not allowed.
func checkTerritory(relayTerritory, sourceURL string) error {
	req, err := http.NewRequest(http.MethodGet, sourceURL, nil)
	if err != nil {
		return fmt.Errorf("failed to build request to source: %w", err)
	}
	req.Header.Set("Accept", "application/activity+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch source actor: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read source actor: %w", err)
	}

	var actor struct {
		LicenseTerritory []string `json:"licenseTerritory"`
	}
	if err := json.Unmarshal(body, &actor); err != nil {
		return fmt.Errorf("failed to parse source actor: %w", err)
	}

	// Fail-closed: absent or empty licenseTerritory is rejected (D5, SC-005).
	// Sources must explicitly declare ["*"] to allow worldwide relay.
	if len(actor.LicenseTerritory) == 0 {
		return fmt.Errorf("stream has no licenseTerritory declared; sources must declare [\"*\"] for worldwide relay")
	}
	for _, t := range actor.LicenseTerritory {
		if t == "*" || strings.EqualFold(t, relayTerritory) {
			return nil
		}
	}
	return fmt.Errorf("stream not licensed for relay in this territory (%s)", relayTerritory)
}

func stopRelayHandler(cfg *config.Config, relayMgr *relay.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		registry := cfg.Registry()
		if _, ok := registry[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}
		relayMgr.StopRelay(username)
		slog.Info("admin: stopped relay for station", "username", username)
		w.WriteHeader(http.StatusOK)
	}
}

func startIngestHandler(cfg *config.Config, bcMgr *broadcaster.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		registry := cfg.Registry()
		if _, ok := registry[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}

		var body struct {
			AudioFile string `json:"audio_file"`
			AudioType string `json:"audio_type"` // "silence" | "test_tone" | "file"
		}
		// Body is optional — ignore decode errors.
		json.NewDecoder(r.Body).Decode(&body) //nolint:errcheck

		if body.AudioFile != "" {
			bcMgr.SetInput(username, broadcaster.AudioInput{Type: broadcaster.AudioFile, File: body.AudioFile})
		} else if body.AudioType != "" {
			bcMgr.SetInput(username, broadcaster.AudioInput{Type: broadcaster.AudioInputType(body.AudioType)})
		}

		if err := bcMgr.Start(username, cfg.BaseURL()); err != nil {
			slog.Error("admin: failed to start ingest", "username", username, "err", err)
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		slog.Info("admin: started ingest for station", "username", username)
		w.WriteHeader(http.StatusOK)
	}
}

func stopIngestHandler(cfg *config.Config, bcMgr *broadcaster.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		registry := cfg.Registry()
		if _, ok := registry[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}

		if err := bcMgr.Stop(username); err != nil {
			slog.Error("admin: failed to stop ingest", "username", username, "err", err)
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		slog.Info("admin: stopped ingest for station", "username", username)
		w.WriteHeader(http.StatusOK)
	}
}

func createChannelHandler(cfg *config.Config, ks *keystore.Store, bcMgr *broadcaster.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body config.StationConfig
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		if body.Username == "" {
			http.Error(w, "username required", http.StatusBadRequest)
			return
		}
		for _, ch := range body.Username {
			if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-') {
				http.Error(w, "username may only contain lowercase letters, digits, and hyphens", http.StatusBadRequest)
				return
			}
		}
		if err := cfg.CreateChannel(body); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err := ks.Load(body.Username); err != nil {
			cfg.DeleteChannel(body.Username) //nolint:errcheck — rollback
			http.Error(w, "failed to generate keys: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(StationStatus{
			Username:   body.Username,
			IsStatic:   false,
			AudioInput: bcMgr.GetInput(body.Username),
		})
	}
}

func deleteChannelHandler(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		if err := cfg.DeleteChannel(username); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func setAudioInputHandler(cfg *config.Config, store *hls.Store, bcMgr *broadcaster.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		registry := cfg.Registry()
		if _, ok := registry[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}
		var input broadcaster.AudioInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		if err := bcMgr.ChangeInput(username, input); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// Mark a discontinuity so HLS clients resync when new segments arrive.
		// Do NOT clear the store — clients need the buffered segments to keep
		// playing while FFmpeg restarts.
		store.MarkDiscontinuity(username)
		w.WriteHeader(http.StatusOK)
	}
}

// markDiscontinuityHandler increments the HLS discontinuity version for a station.
// External broadcasters (e.g. the TUI) call this when changing audio source so
// that HLS clients see an #EXT-X-DISCONTINUITY tag and resync at the live edge.
func markDiscontinuityHandler(cfg *config.Config, store *hls.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		if _, ok := cfg.Registry()[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}
		store.MarkDiscontinuity(username)
		w.WriteHeader(http.StatusOK)
	}
}

// clearSegmentsHandler flushes the HLS segment buffer for a station.
// Kept for admin use-cases where a hard reset of buffered content is needed
// (e.g. after a stream stop/start cycle).
func clearSegmentsHandler(cfg *config.Config, store *hls.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		if _, ok := cfg.Registry()[username]; !ok {
			http.Error(w, "station not found", http.StatusNotFound)
			return
		}
		store.Clear(username)
		w.WriteHeader(http.StatusOK)
	}
}

func addAllowlistHandler(allowlistStore inbox.AllowlistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		var body struct {
			ActorURL string `json:"actor_url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ActorURL == "" {
			http.Error(w, "invalid body: actor_url required", http.StatusBadRequest)
			return
		}
		if err := allowlistStore.Add(username, body.ActorURL); err != nil {
			http.Error(w, "failed to add to allowlist: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func removeAllowlistHandler(allowlistStore inbox.AllowlistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		var body struct {
			ActorURL string `json:"actor_url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ActorURL == "" {
			http.Error(w, "invalid body: actor_url required", http.StatusBadRequest)
			return
		}
		if err := allowlistStore.Remove(username, body.ActorURL); err != nil {
			http.Error(w, "failed to remove from allowlist: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func listAllowlistHandler(allowlistStore inbox.AllowlistStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		urls, err := allowlistStore.List(username)
		if err != nil {
			http.Error(w, "failed to list allowlist: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if urls == nil {
			urls = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(urls)
	}
}

func addBlockHandler(blockStore inbox.BlockStore, followerStore inbox.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		var body struct {
			ActorURL string `json:"actor_url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ActorURL == "" {
			http.Error(w, "invalid body: actor_url required", http.StatusBadRequest)
			return
		}
		if err := blockStore.Block(username, body.ActorURL); err != nil {
			http.Error(w, "failed to block actor: "+err.Error(), http.StatusInternalServerError)
			return
		}
		// Evict existing follow
		if err := followerStore.Remove(username, body.ActorURL); err != nil {
			slog.Error("admin: failed to remove follower on block", "actor_url", body.ActorURL, "err", err)
		}
		w.WriteHeader(http.StatusOK)
	}
}

func removeBlockHandler(blockStore inbox.BlockStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		var body struct {
			ActorURL string `json:"actor_url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ActorURL == "" {
			http.Error(w, "invalid body: actor_url required", http.StatusBadRequest)
			return
		}
		if err := blockStore.Unblock(username, body.ActorURL); err != nil {
			http.Error(w, "failed to unblock actor: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func listBlockHandler(blockStore inbox.BlockStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		urls, err := blockStore.List(username)
		if err != nil {
			http.Error(w, "failed to list block list: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if urls == nil {
			urls = []string{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(urls)
	}
}

func listFollowersHandler(followerStore inbox.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		followers, err := followerStore.List(username)
		if err != nil {
			http.Error(w, "failed to list followers: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if followers == nil {
			followers = []inbox.Follower{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(followers)
	}
}

func listRegistrationsHandler(regStore registration.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := r.URL.Query().Get("status")
		if status == "" {
			status = registration.StatusPending
		}

		var (
			records []registration.RegistrationRecord
			err     error
		)
		if status == "all" {
			records, err = regStore.List()
		} else {
			records, err = regStore.ListByStatus(status)
		}
		if err != nil {
			http.Error(w, "failed to list registrations: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if records == nil {
			records = []registration.RegistrationRecord{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(records)
	}
}

func approveRegistrationHandler(cfg *config.Config, ks *keystore.Store, regStore registration.Store, authStore auth.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		idU64, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		id := uint(idU64)

		rec, err := regStore.Get(id)
		if err != nil {
			http.Error(w, "registration not found", http.StatusNotFound)
			return
		}

		if err := registration.CreateStation(cfg, ks, rec.Username, rec.DisplayName, rec.Summary); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}

		if err := regStore.UpdateStatus(id, registration.StatusApproved); err != nil {
			http.Error(w, "failed to update status: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// If the registration has a stored password hash, create a station_owner user account.
		if authStore != nil && rec.PasswordHash != "" {
			user, err := authStore.CreateUser(rec.Username, rec.PasswordHash, auth.RoleStationOwner)
			if err != nil {
				slog.Error("admin: failed to create user account for approved registration", "username", rec.Username, "err", err)
			} else if err := authStore.AddStationOwnership(user.ID, rec.Username); err != nil {
				slog.Error("admin: failed to link ownership", "username", rec.Username, "err", err)
			}
		}

		w.WriteHeader(http.StatusOK)
	}
}

func rejectRegistrationHandler(regStore registration.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := mux.Vars(r)["id"]
		idU64, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		id := uint(idU64)

		if _, err := regStore.Get(id); err != nil {
			http.Error(w, "registration not found", http.StatusNotFound)
			return
		}

		if err := regStore.UpdateStatus(id, registration.StatusRejected); err != nil {
			http.Error(w, "failed to update status: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
