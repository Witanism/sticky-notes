// Package auth はパスワードのハッシュ化とトークンの発行・照合を担当する。
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// argon2id のパラメータ。OWASP Password Storage Cheat Sheet の推奨値の1つ
// （メモリ19MiB・反復2回・並列1）。無料枠の512MBメモリでも余裕がある。
const (
	argonMemory  = 19 * 1024 // KiB
	argonTime    = 2
	argonThreads = 1
	argonKeyLen  = 32
	saltLen      = 16
)

var errInvalidHash = errors.New("invalid password hash format")

// HashPassword は argon2id でハッシュ化し、パラメータとソルトを含む文字列（PHC形式）で返す。
// 例: $argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// VerifyPassword は保存済みハッシュと照合する。比較は時間一定で行う。
func VerifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errInvalidHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errInvalidHash
	}
	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, errInvalidHash
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, errInvalidHash
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false, errInvalidHash
	}
	got := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// dummyHash はユーザーが存在しないときにも同じ計算時間をかけるためのハッシュ。
// 応答時間の差から「そのメールが登録済みか」を推測されるのを防ぐ。
var dummyHash, _ = HashPassword("dummy-password-for-timing")

// BurnTime はダミーの照合を行い、存在しないユーザーへのログイン試行でも時間をかける。
func BurnTime(password string) {
	_, _ = VerifyPassword(password, dummyHash)
}
