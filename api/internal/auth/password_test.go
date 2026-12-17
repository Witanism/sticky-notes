package auth

import "testing"

func TestHashAndVerify(t *testing.T) {
	h, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := VerifyPassword("correct horse", h); err != nil || !ok {
		t.Fatalf("正しいパスワードで一致しない: ok=%v err=%v", ok, err)
	}
	if ok, _ := VerifyPassword("wrong", h); ok {
		t.Fatal("誤ったパスワードで一致した")
	}
	h2, _ := HashPassword("correct horse")
	if h == h2 {
		t.Fatal("ソルトが毎回変わっていない")
	}
}

func TestVerifyInvalidFormat(t *testing.T) {
	if _, err := VerifyPassword("x", "not-a-hash"); err == nil {
		t.Fatal("不正な形式でエラーにならない")
	}
}
