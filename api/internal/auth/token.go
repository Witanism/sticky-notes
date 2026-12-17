package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"
)

// SessionTTL はトークンの有効期限（設計書：30日）。
const SessionTTL = 30 * 24 * time.Hour

// NewToken はランダム32バイトの不透明トークンを発行し、
// 利用者に渡す文字列と、DBに保存するSHA-256ハッシュを返す。
func NewToken() (token string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token), nil
}

// HashToken はトークン文字列のSHA-256を返す。DBが漏れてもトークン本体は分からない。
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
