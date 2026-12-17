# sticky-notes

付箋アプリ（学習用）。Web / iOS / Android を単一ソースで作る。

- 企画書: https://claude.ai/artifact/3YtU6gA9f6V7B3SFFq1L2E
- 設計書: https://claude.ai/artifact/Dk9M3FGZNYq1MVfyvVLimm（要点は [docs/design.md](docs/design.md)）

## 構成

| フォルダ | 中身 | 技術 |
|---|---|---|
| `app/` | 画面 S01〜S04 | Expo（SDK 58）、Expo Router、TypeScript |
| `api/` | REST API A01〜A10 | Go 1.26以上、net/http、pgx、goose |
| `api/internal/database/migrations/` | DDL | SQL（goose形式） |
| `db/init/` | ローカルDBの初期化SQL | Docker |
| `docs/` | 設計の要点 | Markdown |

## 必要なもの

- Docker Desktop
- Go 1.26 以上（`go version` で確認）
- Node.js LTS
- iPhone で確認する場合は Expo Go（PCと同じWi-Fiに接続）

## ローカルで動かす（Windows / PowerShell）

ターミナルを3つ使う。

### 1. DB を起動する

```powershell
cd C:\dev\sticky-notes
docker compose up -d
docker compose ps   # STATUS が healthy になればOK
```

### 2. API を起動する（ターミナル2）

```powershell
cd C:\dev\sticky-notes\api
$env:DATABASE_URL = "postgres://sticky:sticky@localhost:5432/sticky?sslmode=disable"
go run ./cmd/server
```

`migrations applied` と `listening addr=:8080` が出ればOK。テーブルは起動時に自動で作られる。
ブラウザで http://localhost:8080/healthz を開き `{"status":"ok"}` が出ることを確認する。

### 3. 画面を起動する（ターミナル3）

```powershell
cd C:\dev\sticky-notes\app
npm install
npx expo start
```

- `w` キーで Web 版がブラウザで開く（http://localhost:8081）
- iPhone は Expo Go で表示された QR コードを読む

### iPhone（Expo Go）から API につなぐとき

実機から見た `localhost` はスマホ自身なので、アプリは「Expo を起動したPCのIPアドレス:8080」に自動で接続する。
初回は Windows Defender ファイアウォールの許可ダイアログが出るので「プライベートネットワーク」を許可する。
出なかった場合や接続できない場合は、管理者 PowerShell で次を実行する。

```powershell
New-NetFirewallRule -DisplayName "sticky-notes API (dev)" -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow -Profile Private
```

## テスト

```powershell
cd C:\dev\sticky-notes\api
$env:TEST_DATABASE_URL = "postgres://sticky:sticky@localhost:5432/sticky_test?sslmode=disable"
go test ./...
```

`TEST_DATABASE_URL` が未設定だと DB を使うテストはスキップされる。テスト用DB `sticky_test` は `docker compose up` の初回に自動で作られる。

```powershell
cd C:\dev\sticky-notes\app
npm run typecheck
```

## 環境変数

| 名前 | 使う場所 | 例 |
|---|---|---|
| `DATABASE_URL` | API | `postgres://sticky:sticky@localhost:5432/sticky?sslmode=disable` |
| `ALLOWED_ORIGIN` | API（CORS、カンマ区切り） | 既定 `http://localhost:8081` |
| `PORT` | API | 既定 `8080` |
| `TEST_DATABASE_URL` | API のテスト | `postgres://sticky:sticky@localhost:5432/sticky_test?sslmode=disable` |
| `EXPO_PUBLIC_API_URL` | 画面 | 未設定なら自動（Web: `http://localhost:8080`） |

## DB を作り直す

```powershell
docker compose down -v   # データごと削除
docker compose up -d
```
