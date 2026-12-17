# 設計の要点（Claude Code 参照用）

原本: https://claude.ai/artifact/Dk9M3FGZNYq1MVfyvVLimm

## 画面（app/src/app/）

| ID | 画面 | パス | ファイル | 呼ぶAPI |
|---|---|---|---|---|
| S01 | ログイン | `/login` | `(auth)/login.tsx` | A02 |
| S02 | 新規登録 | `/signup` | `(auth)/signup.tsx` | A01 |
| S03 | 付箋一覧 | `/` | `(app)/index.tsx` | A04・A05・A03 |
| S04 | 付箋編集 | `/notes/new`、`/notes/[id]` | `(app)/notes/*.tsx` + `components/note-editor.tsx` | A06〜A09 |

- 起動時に保存済みトークンを A04 で確認。どのAPIでも 401 ならトークンを捨てて S01 へ。
- F6 同期: S03 の表示時・アプリ復帰時・引っ張って再読込（Web は再読込ボタン）で A05。

## API（api/internal/httpapi/）

| ID | メソッド | パス | 成功 | 主なエラー |
|---|---|---|---|---|
| A01 | POST | `/api/v1/auth/signup` | 201 | 400, 409 `email_taken` |
| A02 | POST | `/api/v1/auth/login` | 200 | 401 `invalid_credentials` |
| A03 | POST | `/api/v1/auth/logout` | 204 | 401 |
| A04 | GET | `/api/v1/me` | 200 | 401 |
| A05 | GET | `/api/v1/notes` | 200 | 401 |
| A06 | POST | `/api/v1/notes` | 201 | 400 |
| A07 | GET | `/api/v1/notes/{id}` | 200 | 401, 404 |
| A08 | PATCH | `/api/v1/notes/{id}` | 200 | 400, 404, 409 `version_conflict` |
| A09 | DELETE | `/api/v1/notes/{id}` | 204 | 404 |
| A10 | GET | `/healthz` | 200 | 503 |

- エラー JSON: `{"error": {"code": "...", "message": "..."}}`
- 入力: body 1〜2,000文字、color は yellow/pink/blue/green/purple、password 8〜72バイト
- 他人の付箋は 404。A08 は version 必須（楽観ロック）。

## DB（api/internal/database/migrations/）

users / sessions / notes の3テーブル。主キーは Go で生成する UUIDv7、物理削除、updated_at はアプリ（SQL）で設定。

## 設計書からの変更点

- マイグレーションの置き場所を `db/migrations/` から `api/internal/database/migrations/` に変更。
  Go の `//go:embed` はモジュール（`api/`）の外のファイルを埋め込めないため。
- マイグレーションツールは goose に決定（API 起動時に自動適用）。
- ローカル DB は Docker（`docker-compose.yml`、PostgreSQL 17）に決定。
