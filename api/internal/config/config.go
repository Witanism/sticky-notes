// Package config は環境変数から設定を読み込む。
// 接続先をコードに書かず環境変数で渡すことで、ローカル・本番・移行先をコード変更なしで切り替える。
package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Port           string   // 待ち受けポート
	DatabaseURL    string   // PostgreSQL の接続文字列
	AllowedOrigins []string // CORS で許可する Web のオリジン
}

func Load() (Config, error) {
	cfg := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	for _, o := range strings.Split(getenv("ALLOWED_ORIGIN", "http://localhost:8081"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, o)
		}
	}
	return cfg, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
