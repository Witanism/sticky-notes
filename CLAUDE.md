# sticky-notes

付箋アプリのモノレポ。設計の要点は docs/design.md。

- `api/`: Go。`cd api && go test ./...`（DBテストは TEST_DATABASE_URL が必要）、`gofmt -w .`、`go vet ./...`
- `app/`: Expo。`cd app && npx tsc --noEmit`。パッケージ追加は `npx expo install <pkg>`。Expo の API は app/AGENTS.md に従い SDK 58 の公式ドキュメントで確認する
- DB変更は新しいマイグレーションファイル（`api/internal/database/migrations/0000N_xxx.sql`）を追加する。既存ファイルは編集しない
- SQL は `api/internal/store/` に集める。付箋のクエリは必ず user_id で絞る
- API のエラーは `{"error":{"code","message"}}`。新しい code を足したら `app/src/lib/api.ts` の errorMessage にも追加する
