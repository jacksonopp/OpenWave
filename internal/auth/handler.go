package auth

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// Handler returns an http.Handler for the /auth/* endpoints.
// jwtSecret is used to sign and verify access tokens.
func Handler(store Store, jwtSecret string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/login", loginHandler(store, jwtSecret))
	mux.HandleFunc("/auth/refresh", refreshHandler(store, jwtSecret))
	mux.HandleFunc("/auth/logout", logoutHandler(store, jwtSecret))
	return mux
}

func loginHandler(store Store, jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if body.Username == "" || body.Password == "" {
			writeError(w, "username and password are required", http.StatusBadRequest)
			return
		}

		user, err := store.GetUserByUsername(body.Username)
		if err != nil || !CheckPassword(user.PasswordHash, body.Password) {
			writeError(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		pair, err := GenerateTokenPair(user.ID, user.Username, user.Role, jwtSecret)
		if err != nil {
			writeError(w, "failed to generate tokens", http.StatusInternalServerError)
			return
		}

		tokenHash := RefreshTokenHash(pair.RefreshToken)
		if err := store.StoreRefreshToken(user.ID, tokenHash, time.Now().Add(RefreshTokenTTL())); err != nil {
			writeError(w, "failed to store refresh token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(pair)
	}
}

func refreshHandler(store Store, jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var body struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if body.RefreshToken == "" {
			writeError(w, "refresh_token is required", http.StatusBadRequest)
			return
		}

		tokenHash := RefreshTokenHash(body.RefreshToken)
		rec, err := store.ValidateRefreshToken(tokenHash)
		if err != nil {
			writeError(w, "invalid or expired refresh token", http.StatusUnauthorized)
			return
		}

		// Rotate: revoke old, issue new.
		if err := store.RevokeRefreshToken(tokenHash); err != nil {
			writeError(w, "failed to rotate token", http.StatusInternalServerError)
			return
		}

		user, err := store.GetUserByID(rec.UserID)
		if err != nil {
			writeError(w, "user not found", http.StatusUnauthorized)
			return
		}

		pair, err := GenerateTokenPair(user.ID, user.Username, user.Role, jwtSecret)
		if err != nil {
			writeError(w, "failed to generate tokens", http.StatusInternalServerError)
			return
		}

		newHash := RefreshTokenHash(pair.RefreshToken)
		if err := store.StoreRefreshToken(user.ID, newHash, time.Now().Add(RefreshTokenTTL())); err != nil {
			writeError(w, "failed to store refresh token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(pair)
	}
}

func logoutHandler(store Store, jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var body struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		if body.RefreshToken == "" {
			writeError(w, "refresh_token is required", http.StatusBadRequest)
			return
		}

		tokenHash := RefreshTokenHash(body.RefreshToken)
		_ = store.RevokeRefreshToken(tokenHash) // best-effort; ignore not-found
		w.WriteHeader(http.StatusNoContent)
	}
}

// ExtractBearer returns the bearer token from an Authorization header, or "".
func ExtractBearer(r *http.Request) string {
	hdr := r.Header.Get("Authorization")
	if strings.HasPrefix(hdr, "Bearer ") {
		return hdr[len("Bearer "):]
	}
	return ""
}

func writeError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
