-- 設計書 3章「ER図とテーブル定義」をそのままDDLにしたもの。
-- goose の書式：Up の注釈から Down の注釈までが適用、Down 以降が取り消し用。

-- +goose Up
CREATE TABLE users (
    id            uuid        PRIMARY KEY,            -- UUIDv7（Goで生成）
    email         text        NOT NULL UNIQUE,        -- 小文字に正規化して保存
    password_hash text        NOT NULL,               -- argon2id（PHC形式の文字列）
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id         uuid        PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash bytea       NOT NULL UNIQUE,           -- トークンのSHA-256。本体は保存しない
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- 外部キー列。PostgreSQLは外部キーに索引を自動で作らない。
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE notes (
    id         uuid        PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body       text        NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
    color      text        NOT NULL DEFAULT 'yellow'
                           CHECK (color IN ('yellow', 'pink', 'blue', 'green', 'purple')),
    version    integer     NOT NULL DEFAULT 1,        -- 楽観ロック用。更新ごとに+1
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- A05「自分の付箋を新しい順」を1回の索引走査で返す。
CREATE INDEX notes_user_id_updated_at_idx ON notes (user_id, updated_at DESC);

-- +goose Down
DROP TABLE notes;
DROP TABLE sessions;
DROP TABLE users;
