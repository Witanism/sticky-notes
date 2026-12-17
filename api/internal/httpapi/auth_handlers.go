package httpapi

import (
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/Witanism/sticky-notes/api/internal/auth"
	"github.com/Witanism/sticky-notes/api/internal/store"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// normalizeEmail は前後の空白を除き小文字にする（設計書：小文字に正規化して保存）。
func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func validEmail(email string) bool {
	if len(email) == 0 || len(email) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

// password は8〜72バイト（設計書「共通ルール」）。
func validPassword(p string) bool { return len(p) >= 8 && len(p) <= 72 }

// A01 POST /api/v1/auth/signup
func (s *Server) handleSignup(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decodeJSON(w, r, &in) {
		return
	}
	email := normalizeEmail(in.Email)
	if !validEmail(email) {
		writeError(w, http.StatusBadRequest, "invalid_email", "email is invalid")
		return
	}
	if !validPassword(in.Password) {
		writeError(w, http.StatusBadRequest, "invalid_password", "password must be 8-72 bytes")
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	token, tokenHash, err := auth.NewToken()
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	u, err := s.store.CreateUserWithSession(r.Context(), email, hash, tokenHash, time.Now().Add(auth.SessionTTL))
	if err == store.ErrEmailTaken {
		writeError(w, http.StatusConflict, "email_taken", "email is already registered")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, authResponse{Token: token, User: toUserJSON(u)})
}

// A02 POST /api/v1/auth/login
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decodeJSON(w, r, &in) {
		return
	}
	invalid := func() {
		// メール違いとパスワード違いを区別しない。区別すると登録済みメールが分かってしまう。
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect")
	}
	u, err := s.store.UserByEmail(r.Context(), normalizeEmail(in.Email))
	if err == store.ErrNotFound {
		auth.BurnTime(in.Password)
		invalid()
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	ok, err := auth.VerifyPassword(in.Password, u.PasswordHash)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if !ok {
		invalid()
		return
	}
	token, tokenHash, err := auth.NewToken()
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if err := s.store.StartSession(r.Context(), u.ID, tokenHash, time.Now().Add(auth.SessionTTL)); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, authResponse{Token: token, User: toUserJSON(u)})
}

// A03 POST /api/v1/auth/logout
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteSession(r.Context(), currentAuth(r).tokenHash); err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// A04 GET /api/v1/me
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toUserJSON(currentAuth(r).user))
}
