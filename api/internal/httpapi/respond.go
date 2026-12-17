package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/Witanism/sticky-notes/api/internal/store"
)

// エラーのJSON（設計書「共通ルール」）：{"error": {"code": "...", "message": "..."}}
// 画面は code で表示を分ける。message は開発者向けの補足。
type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	var b errorBody
	b.Error.Code = code
	b.Error.Message = message
	writeJSON(w, status, b)
}

func writeInternal(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("internal error", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
}

const maxBodyBytes = 64 << 10 // 64KiB。本文2,000文字の上限に対して十分大きい

// decodeJSON はリクエスト本文を読み込む。失敗時は400を書いて false を返す。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "invalid_json", "request body is empty")
		} else {
			writeError(w, http.StatusBadRequest, "invalid_json", "request body is not valid JSON")
		}
		return false
	}
	return true
}

// ---- レスポンスの形 ----

type userJSON struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

func toUserJSON(u store.User) userJSON {
	return userJSON{ID: u.ID.String(), Email: u.Email, CreatedAt: u.CreatedAt.UTC()}
}

type authResponse struct {
	Token string   `json:"token"`
	User  userJSON `json:"user"`
}

type noteJSON struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	Color     string    `json:"color"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func toNoteJSON(n store.Note) noteJSON {
	return noteJSON{
		ID: n.ID.String(), Body: n.Body, Color: n.Color, Version: n.Version,
		CreatedAt: n.CreatedAt.UTC(), UpdatedAt: n.UpdatedAt.UTC(),
	}
}
