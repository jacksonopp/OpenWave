package registration

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/jacksonopp/openwaves/internal/broadcaster"
	"github.com/jacksonopp/openwaves/internal/config"
	"github.com/jacksonopp/openwaves/internal/keystore"
)

var usernameRE = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

// RegisterHandler handles POST /register for self-service broadcaster registration.
func RegisterHandler(cfg *config.Config, regStore Store, ks *keystore.Store, bcMgr *broadcaster.Manager) http.HandlerFunc {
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
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"username":    body.Username,
				"status":      "created",
				"audio_input": bcMgr.GetInput(body.Username),
			})

		case string(config.RegistrationApproval):
			rec, err := regStore.Create(body.Username, body.DisplayName, body.Summary)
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
