package httpapi

import (
	"net/http"
	"slices"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Witanism/sticky-notes/api/internal/store"
)

var colors = []string{"yellow", "pink", "blue", "green", "purple"}

const defaultColor = "yellow"

// body は1〜2,000文字。DBの char_length と同じく「文字数」で数える。
func validBody(b string) bool {
	n := utf8.RuneCountInString(b)
	return n >= 1 && n <= 2000
}

func validColor(c string) bool { return slices.Contains(colors, c) }

// noteID はパスの {id} を読む。UUIDとして不正なら、存在しない付箋と同じく404にする。
func noteID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeNoteNotFound(w)
		return uuid.UUID{}, false
	}
	return id, true
}

func writeNoteNotFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "note_not_found", "note not found")
}

// A05 GET /api/v1/notes
func (s *Server) handleListNotes(w http.ResponseWriter, r *http.Request) {
	notes, err := s.store.ListNotes(r.Context(), currentAuth(r).user.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	out := make([]noteJSON, 0, len(notes))
	for _, n := range notes {
		out = append(out, toNoteJSON(n))
	}
	writeJSON(w, http.StatusOK, out)
}

// A06 POST /api/v1/notes
func (s *Server) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Body  string `json:"body"`
		Color string `json:"color"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.Color == "" {
		in.Color = defaultColor
	}
	if !validBody(in.Body) {
		writeError(w, http.StatusBadRequest, "invalid_body", "body must be 1-2000 characters")
		return
	}
	if !validColor(in.Color) {
		writeError(w, http.StatusBadRequest, "invalid_color", "color is invalid")
		return
	}
	n, err := s.store.CreateNote(r.Context(), currentAuth(r).user.ID, in.Body, in.Color)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toNoteJSON(n))
}

// A07 GET /api/v1/notes/{id}
func (s *Server) handleGetNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	n, err := s.store.GetNote(r.Context(), currentAuth(r).user.ID, id)
	if err == store.ErrNotFound {
		writeNoteNotFound(w)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toNoteJSON(n))
}

// A08 PATCH /api/v1/notes/{id}
// version は必須。body・color は変更する項目だけ送ればよい。
func (s *Server) handleUpdateNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	var in struct {
		Body    *string `json:"body"`
		Color   *string `json:"color"`
		Version *int    `json:"version"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.Version == nil {
		writeError(w, http.StatusBadRequest, "invalid_version", "version is required")
		return
	}
	if in.Body != nil && !validBody(*in.Body) {
		writeError(w, http.StatusBadRequest, "invalid_body", "body must be 1-2000 characters")
		return
	}
	if in.Color != nil && !validColor(*in.Color) {
		writeError(w, http.StatusBadRequest, "invalid_color", "color is invalid")
		return
	}
	n, err := s.store.UpdateNote(r.Context(), currentAuth(r).user.ID, id, in.Body, in.Color, *in.Version)
	switch err {
	case nil:
		writeJSON(w, http.StatusOK, toNoteJSON(n))
	case store.ErrNotFound:
		writeNoteNotFound(w)
	case store.ErrConflict:
		writeError(w, http.StatusConflict, "version_conflict", "note was updated on another device")
	default:
		writeInternal(w, r, err)
	}
}

// A09 DELETE /api/v1/notes/{id}
func (s *Server) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	id, ok := noteID(w, r)
	if !ok {
		return
	}
	err := s.store.DeleteNote(r.Context(), currentAuth(r).user.ID, id)
	if err == store.ErrNotFound {
		writeNoteNotFound(w)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
