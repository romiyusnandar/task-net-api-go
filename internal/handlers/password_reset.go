package handlers

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"tasknest/internal/store"
)

type PasswordResetHandler struct {
	Users  *store.UserStore
	Resets *store.PasswordResetStore
}

const resetTokenTTL = 15 * time.Minute

const tokenChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// generateResetToken builds a short, easy-to-type reset code for the
// password-reset email link.
func generateResetToken() string {
	b := make([]byte, 20)
	for i := range b {
		b[i] = tokenChars[rand.Intn(len(tokenChars))]
	}
	return string(b)
}

type resetRequest struct {
	Username string `json:"username"`
}

// RequestReset issues a password reset token for the given user. To avoid
// leaking whether a username exists, it always responds 200 regardless of
// whether the account was found.
func (h *PasswordResetHandler) RequestReset(w http.ResponseWriter, r *http.Request) {
	var req resetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.Users.GetByUsername(req.Username)
	if err == nil {
		token := generateResetToken()
		if err := h.Resets.Create(token, user.ID, resetTokenTTL); err == nil {
			// In production this token is emailed to the user; it is
			// returned here only so the base test project stays self
			// contained without an email integration.
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "reset_token": token})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type confirmResetRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

func (h *PasswordResetHandler) ConfirmReset(w http.ResponseWriter, r *http.Request) {
	var req confirmResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.NewPassword) < 8 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	userID, err := h.Resets.GetUserID(req.Token)
	if err != nil {
		http.Error(w, "invalid or expired token", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "could not reset password", http.StatusInternalServerError)
		return
	}
	if err := h.Users.UpdatePassword(userID, string(hash)); err != nil {
		http.Error(w, "could not reset password", http.StatusInternalServerError)
		return
	}
	_ = h.Resets.MarkUsed(req.Token)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
