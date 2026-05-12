package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"

	"github.com/gorilla/mux"
	"github.com/jacksonopp/openwaves/internal/actor"
	"github.com/jacksonopp/openwaves/internal/admin"
	"github.com/jacksonopp/openwaves/internal/adminui"
	"github.com/jacksonopp/openwaves/internal/announce"
	"github.com/jacksonopp/openwaves/internal/auth"
	"github.com/jacksonopp/openwaves/internal/broadcaster"
	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/hls"
	"github.com/jacksonopp/openwaves/internal/httpsig"
	"github.com/jacksonopp/openwaves/internal/inbox"
	"github.com/jacksonopp/openwaves/internal/ingest"
	"github.com/jacksonopp/openwaves/internal/keystore"
	"github.com/jacksonopp/openwaves/internal/logstream"
	"github.com/jacksonopp/openwaves/internal/registration"
	"github.com/jacksonopp/openwaves/internal/relay"
	"github.com/jacksonopp/openwaves/internal/webfinger"
	"github.com/jacksonopp/openwaves/static"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ks := loadKeys(cfg)

	store := hls.NewStore(10)

	logStream := logstream.New()
	log.SetOutput(io.MultiWriter(os.Stderr, logStream))

	if err := cfg.DB().AutoMigrate(&inbox.FollowerRecord{}, &inbox.AllowlistRecord{}, &inbox.BlockRecord{}, &registration.RegistrationRecord{}, &auth.UserRecord{}, &auth.UserStationRecord{}, &auth.RefreshTokenRecord{}); err != nil {
		log.Fatalf("failed to migrate stores: %v", err)
	}
	followerStore := inbox.NewGORMStore(cfg.DB())
	allowlistStore := inbox.NewAllowlistStore(cfg.DB())
	blockStore := inbox.NewGORMBlockStore(cfg.DB())
	regStore := registration.NewGORMStore(cfg.DB())
	authStore := auth.NewGORMStore(cfg.DB())

	// Ensure JWT secret is set; auto-generate if missing (tokens invalidate on restart).
	jwtSecret := cfg.JWTSecret
	if jwtSecret == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			log.Fatalf("failed to generate JWT secret: %v", err)
		}
		jwtSecret = hex.EncodeToString(b)
		log.Println("WARNING: jwt_secret not set in config — tokens will invalidate on server restart. Set jwt_secret in config.yaml for production.")
	}

	// Seed superadmin from config if none exists.
	if cfg.AdminPassword != "" {
		hasSuperadmin, err := authStore.HasSuperadmin()
		if err != nil {
			log.Fatalf("failed to check for superadmin: %v", err)
		}
		if !hasSuperadmin {
			username := cfg.AdminUsername
			if username == "" {
				username = "admin"
			}
			hash, err := auth.HashPassword(cfg.AdminPassword)
			if err != nil {
				log.Fatalf("failed to hash admin password: %v", err)
			}
			if _, err := authStore.CreateUser(username, hash, auth.RoleSuperadmin); err != nil {
				log.Fatalf("failed to create superadmin user: %v", err)
			}
			log.Printf("Seeded superadmin user: %s", username)
		}
	}

	// Seed allowlist and blocklist from config
	for _, station := range cfg.Stations {
		for _, url := range station.Allowlist {
			if err := allowlistStore.Add(station.Username, url); err != nil {
				log.Printf("failed to seed allowlist for %s: %v", station.Username, err)
			}
		}
		for _, url := range station.Blocklist {
			if err := blockStore.Block(station.Username, url); err != nil {
				log.Printf("failed to seed blocklist for %s: %v", station.Username, err)
			}
		}
	}
	relayMgr := relay.NewManager(store, ks)
	bcMgr := broadcaster.NewManager()
	announcer := announce.New(followerStore, cfg)
	verifier := httpsig.NewVerifier()

	router := mux.NewRouter()

	// Admin API routes — must be registered before the SPA catch-all.
	adminH := admin.Handler(cfg, store, followerStore, relayMgr, logStream, bcMgr, ks, allowlistStore, blockStore, regStore, authStore, jwtSecret)
	router.PathPrefix("/admin/stations").Handler(adminH)
	router.PathPrefix("/admin/channels").Handler(adminH)
	router.PathPrefix("/admin/registrations").Handler(adminH)
	router.Handle("/admin/logs", adminH)

	// Auth routes (public — no middleware).
	router.PathPrefix("/auth/").Handler(auth.Handler(authStore, jwtSecret))

	router.HandleFunc("/ns/openwaves", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/ld+json")
		w.Write(static.OpenWavesContext)
	}).Methods(http.MethodGet)

	router.HandleFunc("/.well-known/webfinger", webfinger.Handler(cfg)).Methods(http.MethodGet)

	router.HandleFunc("/stations", publicStationsListHandler(cfg, store)).Methods(http.MethodGet)

	router.HandleFunc("/stations/{username}", stationHandler(cfg, store, ks)).Methods(http.MethodGet)

	router.HandleFunc("/stations/{username}/ingest/{filename}", ingest.Handler(cfg, store, ks, announcer)).Methods(http.MethodPost)

	router.HandleFunc("/stations/{username}/hls/stream.m3u8", hls.ManifestHandler(cfg, store, 6)).Methods(http.MethodGet)

	router.HandleFunc("/stations/{username}/hls/{segment:[^/]+\\.ts}", hls.SegmentHandler(cfg, store)).Methods(http.MethodGet)

	router.HandleFunc("/stations/{username}/hls/{segment:[^/]+\\.ts}.sig", hls.SigHandler(cfg, store)).Methods(http.MethodGet)

	router.HandleFunc("/stations/{username}/inbox", inbox.Handler(cfg, followerStore, nil, ks, verifier, allowlistStore, blockStore)).Methods(http.MethodPost)

	router.HandleFunc("/register", registration.RegisterHandler(cfg, regStore, ks, bcMgr, authStore)).Methods(http.MethodPost)

	// SPA catch-all — must be last so API routes take priority.
	router.PathPrefix("/").Handler(adminui.Handler())

	log.Printf("OpenWaves server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func loadKeys(cfg *config.Config) *keystore.Store {
	ks := keystore.NewStore(cfg.KeysDir)
	for _, station := range cfg.Stations {
		if err := ks.Load(station.Username); err != nil {
			log.Fatalf("failed to load key for station %s: %v", station.Username, err)
		}
	}
	return ks
}

func publicStationsListHandler(cfg *config.Config, store *hls.Store) http.HandlerFunc {
	type publicStation struct {
		Username      string `json:"username"`
		Name          string `json:"name"`
		Summary       string `json:"summary"`
		IsLive        bool   `json:"isLive"`
		SegmentCount  int    `json:"segmentCount"`
		ListenerCount int    `json:"listenerCount"`
		HLSURL        string `json:"hlsUrl"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		registry := cfg.Registry()
		stations := make([]publicStation, 0, len(registry))
		for username, sc := range registry {
			segs := store.Segments(username)
			stations = append(stations, publicStation{
				Username:      username,
				Name:          sc.Name,
				Summary:       sc.Summary,
				IsLive:        store.IsLive(username),
				SegmentCount:  len(segs),
				ListenerCount: store.ListenerCount(username),
				HLSURL:        cfg.BaseURL() + "/stations/" + username + "/hls/stream.m3u8",
			})
		}
		sort.Slice(stations, func(i, j int) bool {
			return stations[i].Username < stations[j].Username
		})
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stations)
	}
}

func stationHandler(cfg *config.Config, store *hls.Store, ks *keystore.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		if username == "" {
			http.NotFound(w, r)
			return
		}

		base := cfg.BaseURL() + "/stations/" + username

		registry := cfg.Registry()
		stationCfg, found := registry[username]

		if !found && cfg.Registration == config.AdminOnly {
			http.NotFound(w, r)
			return
		}

		var name string
		if found {
			name = stationCfg.Name
		} else {
			name = username
		}

		s := actor.NewStation(base, name, username)
		s.URL = base
		s.Inbox = base + "/inbox"
		s.Outbox = base + "/outbox"
		s.Followers = base + "/followers"
		s.Following = base + "/following"
		s.PublicKey = actor.PublicKey{
			ID:           base + "#main-key",
			Owner:        base,
			PublicKeyPem: ks.PublicKeyPEM(username),
		}
		s.StationURI = fmt.Sprintf("openwaves://%s@%s", username, cfg.Domain)

		if store.IsLive(username) {
			s.IsLive = true
			s.BroadcastStatus = actor.LIVE
		}

		if found {
			s.Summary = stationCfg.Summary
			s.LicenseTerritory = stationCfg.LicenseTerritory
			s.RelayPolicy = actor.RelayPolicy(stationCfg.RelayPolicy)
		}

		data, err := json.Marshal(s)
		if err != nil {
			log.Printf("error marshaling station: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/activity+json")
		w.Write(data)
	}
}
