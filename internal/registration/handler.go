package registration

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"

	"github.com/jacksonopp/openwaves/internal/auth"
	"github.com/jacksonopp/openwaves/internal/broadcaster"
	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/keystore"
)

var usernameRE = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

// RegisterHandler handles POST /register for self-service broadcaster registration.
func RegisterHandler(cfg *config.Config, regStore Store, ks *keystore.Store, bcMgr *broadcaster.Manager, authStore auth.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		policy := cfg.RegistrationPolicy()
		if policy == string(config.RegistrationDisabled) {
			writeError(w, "registration is disabled", http.StatusForbidden)
			return
		}

		var body struct {
			Username    string `json:"username"`
			DisplayName string `json:"display_name"`
			Summary     string `json:"summary"`
			Password    string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, "invalid JSON body", http.StatusBadRequest)
			return
		}

		if !usernameRE.MatchString(body.Username) {
			writeError(w, "username must be 3-32 characters, alphanumeric, underscores, or hyphens", http.StatusBadRequest)
			return
		}

		if _, exists := cfg.Registry()[body.Username]; exists {
			writeError(w, "username already taken", http.StatusConflict)
			return
		}

		switch policy {
		case string(config.Open):
			if err := CreateStation(cfg, ks, body.Username, body.DisplayName, body.Summary); err != nil {
				writeError(w, err.Error(), http.StatusConflict)
				return
			}

			resp := map[string]interface{}{
				"username":    body.Username,
				"status":      "created",
				"audio_input": bcMgr.GetInput(body.Username),
			}

			// Optionally create a station_owner user account if a password was provided.
			if authStore != nil && body.Password != "" {
				hash, err := auth.HashPassword(body.Password)
				if err != nil {
					slog.Error("registration: failed to hash password", "username", body.Username, "err", err)
				} else {
					user, err := authStore.CreateUser(body.Username, hash, auth.RoleStationOwner)
					if err != nil {
						slog.Error("registration: failed to create user", "username", body.Username, "err", err)
					} else if err := authStore.AddStationOwnership(user.ID, body.Username); err != nil {
						slog.Error("registration: failed to link ownership", "username", body.Username, "err", err)
					} else {
						pair, err := auth.GenerateTokenPair(user.ID, user.Username, user.Role, cfg.JWTSecret)
						if err == nil {
							resp["access_token"] = pair.AccessToken
						}
					}
				}
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(resp)

		case string(config.RegistrationApproval):
			var passwordHash string
			if body.Password != "" {
				h, err := auth.HashPassword(body.Password)
				if err != nil {
					writeError(w, "failed to process password", http.StatusInternalServerError)
					return
				}
				passwordHash = h
			}

			rec, err := regStore.CreateWithPassword(body.Username, body.DisplayName, body.Summary, passwordHash)
			if err != nil {
				writeError(w, "username already has a pending registration", http.StatusConflict)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			json.NewEncoder(w).Encode(rec)
		}
	}
}

// CreateStation creates a channel entry and generates/loads its RSA keypair.
// Used by both RegisterHandler (open policy) and the admin approve handler.
func CreateStation(cfg *config.Config, ks *keystore.Store, username, displayName, summary string) error {
	if err := cfg.CreateChannel(config.StationConfig{
		Username: username,
		Name:     displayName,
		Summary:  summary,
	}); err != nil {
		return err
	}
	if err := ks.Load(username); err != nil {
		cfg.DeleteChannel(username) //nolint:errcheck — rollback
		return err
	}
	return nil
}

func writeError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
