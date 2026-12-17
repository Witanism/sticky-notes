package httpapi_test

// API の結合テスト。実際の PostgreSQL に接続して、設計書のAPI一覧どおりの
// ステータスコードとJSONが返るかを確認する。
// 実行には TEST_DATABASE_URL が必要（未設定ならスキップ）。テストのたびに全テーブルを空にする。

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Witanism/sticky-notes/api/internal/database"
	"github.com/Witanism/sticky-notes/api/internal/httpapi"
	"github.com/Witanism/sticky-notes/api/internal/store"
)

const webOrigin = "http://localhost:8081"

func setup(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL が未設定のためスキップ")
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, sessions, notes`); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(httpapi.New(store.New(pool), []string{webOrigin}).Handler())
	t.Cleanup(srv.Close)
	return srv, pool
}

type client struct {
	t     *testing.T
	base  string
	token string
}

// do はリクエストを送り、ステータスコードを確認してJSONを out に読み込む。
func (c *client) do(method, path string, body any, wantStatus int, out any) {
	c.t.Helper()
	var r *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	} else {
		r = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, c.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	var raw bytes.Buffer
	_, _ = raw.ReadFrom(res.Body)
	if res.StatusCode != wantStatus {
		c.t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, res.StatusCode, wantStatus, raw.String())
	}
	if out != nil {
		if err := json.Unmarshal(raw.Bytes(), out); err != nil {
			c.t.Fatalf("%s %s: JSONを読めない: %v body=%s", method, path, err, raw.String())
		}
	}
}

type authRes struct {
	Token string `json:"token"`
	User  struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

type note struct {
	ID        string `json:"id"`
	Body      string `json:"body"`
	Color     string `json:"color"`
	Version   int    `json:"version"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type apiErr struct {
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

func signup(t *testing.T, base, email string) *client {
	t.Helper()
	c := &client{t: t, base: base}
	var res authRes
	c.do("POST", "/api/v1/auth/signup", map[string]string{"email": email, "password": "password123"}, 201, &res)
	c.token = res.Token
	return c
}

func TestHealthz(t *testing.T) { // A10
	srv, _ := setup(t)
	c := &client{t: t, base: srv.URL}
	c.do("GET", "/healthz", nil, 200, nil)
}

func TestSignup(t *testing.T) { // A01
	srv, _ := setup(t)
	c := &client{t: t, base: srv.URL}

	var res authRes
	c.do("POST", "/api/v1/auth/signup", map[string]string{"email": " Alice@Example.com ", "password": "password123"}, 201, &res)
	if res.Token == "" || res.User.Email != "alice@example.com" {
		t.Fatalf("トークンがない、またはメールが正規化されていない: %+v", res)
	}

	var e apiErr
	c.do("POST", "/api/v1/auth/signup", map[string]string{"email": "alice@example.com", "password": "password123"}, 409, &e)
	if e.Error.Code != "email_taken" {
		t.Fatalf("code=%s", e.Error.Code)
	}
	c.do("POST", "/api/v1/auth/signup", map[string]string{"email": "not-an-email", "password": "password123"}, 400, &e)
	if e.Error.Code != "invalid_email" {
		t.Fatalf("code=%s", e.Error.Code)
	}
	c.do("POST", "/api/v1/auth/signup", map[string]string{"email": "bob@example.com", "password": "short"}, 400, &e)
	if e.Error.Code != "invalid_password" {
		t.Fatalf("code=%s", e.Error.Code)
	}
	c.do("POST", "/api/v1/auth/signup", map[string]string{"email": "bob@example.com", "password": strings.Repeat("a", 73)}, 400, &e)
}

func TestLoginLogoutMe(t *testing.T) { // A02〜A04
	srv, pool := setup(t)
	signup(t, srv.URL, "alice@example.com")

	c := &client{t: t, base: srv.URL}
	var e apiErr
	c.do("POST", "/api/v1/auth/login", map[string]string{"email": "alice@example.com", "password": "wrongpass"}, 401, &e)
	if e.Error.Code != "invalid_credentials" {
		t.Fatalf("code=%s", e.Error.Code)
	}
	c.do("POST", "/api/v1/auth/login", map[string]string{"email": "nobody@example.com", "password": "password123"}, 401, &e)
	if e.Error.Code != "invalid_credentials" {
		t.Fatalf("存在しないメールでも同じコードを返すこと: code=%s", e.Error.Code)
	}

	// 期限切れセッションをログイン時に掃除することを確認するため、1件期限切れにしておく。
	if _, err := pool.Exec(context.Background(), `UPDATE sessions SET expires_at = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}

	var res authRes
	c.do("POST", "/api/v1/auth/login", map[string]string{"email": "ALICE@example.com", "password": "password123"}, 200, &res)
	c.token = res.Token

	var n int
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM sessions`).Scan(&n)
	if n != 1 {
		t.Fatalf("期限切れセッションが削除されていない: sessions=%d", n)
	}

	var me struct{ Email string }
	c.do("GET", "/api/v1/me", nil, 200, &me)
	if me.Email != "alice@example.com" {
		t.Fatalf("me=%+v", me)
	}

	c.do("POST", "/api/v1/auth/logout", nil, 204, nil)
	c.do("GET", "/api/v1/me", nil, 401, nil) // ログアウト後のトークンは無効

	c.token = "invalid-token"
	c.do("GET", "/api/v1/me", nil, 401, nil)
	c.token = ""
	c.do("GET", "/api/v1/me", nil, 401, nil)
}

func TestExpiredToken(t *testing.T) {
	srv, pool := setup(t)
	c := signup(t, srv.URL, "alice@example.com")
	if _, err := pool.Exec(context.Background(), `UPDATE sessions SET expires_at = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	c.do("GET", "/api/v1/me", nil, 401, nil)
}

func TestNotesCRUD(t *testing.T) { // A05〜A09
	srv, _ := setup(t)
	c := signup(t, srv.URL, "alice@example.com")

	var list []note
	c.do("GET", "/api/v1/notes", nil, 200, &list)
	if len(list) != 0 {
		t.Fatalf("初期状態で空でない: %d", len(list))
	}

	var n1, n2 note
	c.do("POST", "/api/v1/notes", map[string]string{"body": "牛乳を買う"}, 201, &n1)
	if n1.Color != "yellow" || n1.Version != 1 {
		t.Fatalf("初期値が違う: %+v", n1)
	}
	c.do("POST", "/api/v1/notes", map[string]string{"body": "2件目", "color": "blue"}, 201, &n2)

	c.do("GET", "/api/v1/notes", nil, 200, &list)
	if len(list) != 2 || list[0].ID != n2.ID {
		t.Fatalf("更新日時の降順になっていない: %+v", list)
	}

	var got note
	c.do("GET", "/api/v1/notes/"+n1.ID, nil, 200, &got)
	if got.Body != "牛乳を買う" {
		t.Fatalf("got=%+v", got)
	}

	// 更新すると version が+1され、一覧の先頭に来る。
	var upd note
	c.do("PATCH", "/api/v1/notes/"+n1.ID, map[string]any{"body": "牛乳とパンを買う", "color": "pink", "version": 1}, 200, &upd)
	if upd.Version != 2 || upd.Body != "牛乳とパンを買う" || upd.Color != "pink" {
		t.Fatalf("upd=%+v", upd)
	}
	c.do("GET", "/api/v1/notes", nil, 200, &list)
	if list[0].ID != n1.ID {
		t.Fatalf("更新した付箋が先頭にない: %+v", list)
	}

	// 色だけの更新では本文は変わらない。
	c.do("PATCH", "/api/v1/notes/"+n1.ID, map[string]any{"color": "green", "version": 2}, 200, &upd)
	if upd.Body != "牛乳とパンを買う" || upd.Color != "green" || upd.Version != 3 {
		t.Fatalf("upd=%+v", upd)
	}

	c.do("DELETE", "/api/v1/notes/"+n1.ID, nil, 204, nil)
	c.do("GET", "/api/v1/notes/"+n1.ID, nil, 404, nil)
	c.do("DELETE", "/api/v1/notes/"+n1.ID, nil, 404, nil)
}

func TestNoteValidation(t *testing.T) {
	srv, _ := setup(t)
	c := signup(t, srv.URL, "alice@example.com")
	var e apiErr

	c.do("POST", "/api/v1/notes", map[string]string{"body": ""}, 400, &e)
	if e.Error.Code != "invalid_body" {
		t.Fatalf("code=%s", e.Error.Code)
	}
	c.do("POST", "/api/v1/notes", map[string]string{"body": strings.Repeat("あ", 2000)}, 201, nil) // 上限ちょうどは可
	c.do("POST", "/api/v1/notes", map[string]string{"body": strings.Repeat("あ", 2001)}, 400, &e)
	c.do("POST", "/api/v1/notes", map[string]string{"body": "x", "color": "red"}, 400, &e)
	if e.Error.Code != "invalid_color" {
		t.Fatalf("code=%s", e.Error.Code)
	}

	var n note
	c.do("POST", "/api/v1/notes", map[string]string{"body": "x"}, 201, &n)
	c.do("PATCH", "/api/v1/notes/"+n.ID, map[string]any{"body": "y"}, 400, &e) // version なし
	if e.Error.Code != "invalid_version" {
		t.Fatalf("code=%s", e.Error.Code)
	}
	c.do("GET", "/api/v1/notes/not-a-uuid", nil, 404, nil)

	req, _ := http.NewRequest("POST", srv.URL+"/api/v1/notes", strings.NewReader("{broken"))
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatalf("壊れたJSONで400にならない: %d", res.StatusCode)
	}
}

// 楽観ロック：2台の端末が同じ version で更新すると、後の方は409になる。
func TestOptimisticLock(t *testing.T) {
	srv, _ := setup(t)
	c := signup(t, srv.URL, "alice@example.com")
	var n note
	c.do("POST", "/api/v1/notes", map[string]string{"body": "元の本文"}, 201, &n)

	c.do("PATCH", "/api/v1/notes/"+n.ID, map[string]any{"body": "スマホで編集", "version": 1}, 200, nil)
	var e apiErr
	c.do("PATCH", "/api/v1/notes/"+n.ID, map[string]any{"body": "PCで編集", "version": 1}, 409, &e)
	if e.Error.Code != "version_conflict" {
		t.Fatalf("code=%s", e.Error.Code)
	}
	var got note
	c.do("GET", "/api/v1/notes/"+n.ID, nil, 200, &got)
	if got.Body != "スマホで編集" {
		t.Fatalf("先の変更が上書きされた: %+v", got)
	}
}

// 他人の付箋は403ではなく404（存在自体を漏らさない）。
func TestOtherUsersNotes(t *testing.T) {
	srv, _ := setup(t)
	alice := signup(t, srv.URL, "alice@example.com")
	bob := signup(t, srv.URL, "bob@example.com")

	var n note
	alice.do("POST", "/api/v1/notes", map[string]string{"body": "aliceの付箋"}, 201, &n)

	var list []note
	bob.do("GET", "/api/v1/notes", nil, 200, &list)
	if len(list) != 0 {
		t.Fatalf("他人の付箋が一覧に出た: %+v", list)
	}
	bob.do("GET", "/api/v1/notes/"+n.ID, nil, 404, nil)
	bob.do("PATCH", "/api/v1/notes/"+n.ID, map[string]any{"body": "x", "version": 1}, 404, nil)
	bob.do("DELETE", "/api/v1/notes/"+n.ID, nil, 404, nil)
	alice.do("GET", "/api/v1/notes/"+n.ID, nil, 200, nil)
}

func TestCORS(t *testing.T) {
	srv, _ := setup(t)
	check := func(origin string, wantAllowed bool) {
		req, _ := http.NewRequest("OPTIONS", srv.URL+"/api/v1/notes", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		got := res.Header.Get("Access-Control-Allow-Origin") == origin
		if res.StatusCode != 204 || got != wantAllowed {
			t.Fatalf("origin=%s status=%d allowed=%v want=%v", origin, res.StatusCode, got, wantAllowed)
		}
	}
	check(webOrigin, true)
	check("https://evil.example.com", false)
}
