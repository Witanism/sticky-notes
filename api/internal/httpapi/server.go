// Package httpapi はHTTPのルーティングとハンドラーを定義する（設計書 2章 API一覧）。
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Witanism/sticky-notes/api/internal/auth"
	"github.com/Witanism/sticky-notes/api/internal/store"
)

type Server struct {
	store          *store.Store
	allowedOrigins []string
}

func New(s *store.Store, allowedOrigins []string) *Server {
	return &Server{store: s, allowedOrigins: allowedOrigins}
}

// Handler はルーティング済みの http.Handler を返す。
// Go 1.22 以降の標準ルーターは「メソッド＋パス」と {id} のようなパス変数を扱える。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.handleHealthz) // A10

	mux.HandleFunc("POST /api/v1/auth/signup", s.handleSignup)                 // A01
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)                   // A02
	mux.Handle("POST /api/v1/auth/logout", s.requireAuth(s.handleLogout))      // A03
	mux.Handle("GET /api/v1/me", s.requireAuth(s.handleMe))                    // A04
	mux.Handle("GET /api/v1/notes", s.requireAuth(s.handleListNotes))          // A05
	mux.Handle("POST /api/v1/notes", s.requireAuth(s.handleCreateNote))        // A06
	mux.Handle("GET /api/v1/notes/{id}", s.requireAuth(s.handleGetNote))       // A07
	mux.Handle("PATCH /api/v1/notes/{id}", s.requireAuth(s.handleUpdateNote))  // A08
	mux.Handle("DELETE /api/v1/notes/{id}", s.requireAuth(s.handleDeleteNote)) // A09

	return s.logRequests(s.cors(mux))
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "db_unavailable", "database is not reachable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ---- 認証ミドルウェア ----

type ctxKey struct{}

type authInfo struct {
	user      store.User
	tokenHash []byte
}

// requireAuth は Authorization: Bearer <token> を検証し、ユーザーをコンテキストに入れる。
// トークンがない・無効・期限切れなら401を返す（画面はトークンを捨ててログイン画面へ）。
func (s *Server) requireAuth(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "missing bearer token")
			return
		}
		hash := auth.HashToken(token)
		u, err := s.store.UserBySessionToken(r.Context(), hash)
		if err == store.ErrNotFound {
			writeError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired token")
			return
		}
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, authInfo{user: u, tokenHash: hash})
		next(w, r.WithContext(ctx))
	})
}

func currentAuth(r *http.Request) authInfo {
	return r.Context().Value(ctxKey{}).(authInfo)
}

// ---- CORS ----

// cors は許可したWebオリジンからのブラウザアクセスだけを通す。
// ネイティブアプリは Origin ヘッダーを送らないため、この設定の影響を受けない。
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(s.allowedOrigins, origin) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Max-Age", "600")
			h.Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.WriteHeader(http.StatusNoContent) // プリフライト
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---- アクセスログ ----

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration_ms", time.Since(start).Milliseconds())
	})
}
