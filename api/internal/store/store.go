// Package store はDBへの読み書き（SQL）をまとめる。
// SQLをここに集めると、どのAPIがどのテーブルをどう触るかを1か所で確認できる。
package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already registered")
	ErrConflict   = errors.New("version conflict")
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

type Note struct {
	ID        uuid.UUID
	Body      string
	Color     string
	Version   int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ---- users / sessions ----

// CreateUserWithSession はユーザー登録とセッション作成を1トランザクションで行う。
// 途中で失敗したときに「ユーザーだけできてログインできない」状態を残さないため。
func (s *Store) CreateUserWithSession(ctx context.Context, email, passwordHash string, tokenHash []byte, expiresAt time.Time) (User, error) {
	var u User
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, $3)
			 RETURNING id, email, password_hash, created_at`,
			newID(), email, passwordHash,
		).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
				return ErrEmailTaken
			}
			return err
		}
		return insertSession(ctx, tx, u.ID, tokenHash, expiresAt)
	})
	return u, err
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx,
		`SELECT id, email, password_hash, created_at FROM users WHERE email = $1`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

// StartSession は期限切れセッションを掃除してから新しいセッションを作る（設計書：ログイン時に削除）。
func (s *Store) StartSession(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`DELETE FROM sessions WHERE user_id = $1 AND expires_at <= now()`, userID); err != nil {
			return err
		}
		return insertSession(ctx, tx, userID, tokenHash, expiresAt)
	})
}

func insertSession(ctx context.Context, tx pgx.Tx, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO sessions (id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)`,
		newID(), userID, tokenHash, expiresAt)
	return err
}

// UserBySessionToken は有効なセッションに紐づくユーザーを返す。期限切れは見つからない扱い。
func (s *Store) UserBySessionToken(ctx context.Context, tokenHash []byte) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.password_hash, u.created_at
		   FROM sessions s JOIN users u ON u.id = s.user_id
		  WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// ---- notes ----
// どのクエリも必ず user_id で絞る。他人の付箋は「存在しない」扱いになる（APIは404を返す）。

const noteColumns = `id, body, color, version, created_at, updated_at`

func scanNote(row pgx.Row) (Note, error) {
	var n Note
	err := row.Scan(&n.ID, &n.Body, &n.Color, &n.Version, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	return n, err
}

func (s *Store) ListNotes(ctx context.Context, userID uuid.UUID) ([]Note, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+noteColumns+` FROM notes WHERE user_id = $1 ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := []Note{}
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

func (s *Store) CreateNote(ctx context.Context, userID uuid.UUID, body, color string) (Note, error) {
	return scanNote(s.pool.QueryRow(ctx,
		`INSERT INTO notes (id, user_id, body, color) VALUES ($1, $2, $3, $4)
		 RETURNING `+noteColumns, newID(), userID, body, color))
}

func (s *Store) GetNote(ctx context.Context, userID, id uuid.UUID) (Note, error) {
	return scanNote(s.pool.QueryRow(ctx,
		`SELECT `+noteColumns+` FROM notes WHERE id = $1 AND user_id = $2`, id, userID))
}

// UpdateNote は楽観ロックで更新する。version が一致したときだけ更新し、version を+1する。
// body・color が nil の項目は変更しない。
func (s *Store) UpdateNote(ctx context.Context, userID, id uuid.UUID, body, color *string, version int) (Note, error) {
	n, err := scanNote(s.pool.QueryRow(ctx,
		`UPDATE notes
		    SET body = COALESCE($4, body),
		        color = COALESCE($5, color),
		        version = version + 1,
		        updated_at = now()
		  WHERE id = $1 AND user_id = $2 AND version = $3
		  RETURNING `+noteColumns, id, userID, version, body, color))
	if !errors.Is(err, ErrNotFound) {
		return n, err
	}
	// 更新0件の理由を切り分ける：付箋がない（404）か、version が古い（409）か。
	if _, err := s.GetNote(ctx, userID, id); err != nil {
		return Note{}, err
	}
	return Note{}, ErrConflict
}

func (s *Store) DeleteNote(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM notes WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// newID は UUIDv7 を生成する。時刻順に並ぶため、連番と同様に索引が断片化しにくい。
func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }
