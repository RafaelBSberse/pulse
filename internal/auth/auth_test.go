package auth

import (
	"strings"
	"testing"
	"time"
)

func TestPasswordRoundTrip(t *testing.T) {
	h, err := hashWith("correct horse", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "pbkdf2-sha256$1000$") {
		t.Fatalf("format: %s", h)
	}
	if !VerifyPassword("correct horse", h) {
		t.Fatal("right password rejected")
	}
	if VerifyPassword("correct horsf", h) || VerifyPassword("", h) {
		t.Fatal("wrong password accepted")
	}
}

func TestSaltIsRandom(t *testing.T) {
	a, _ := hashWith("same password", 1000)
	b, _ := hashWith("same password", 1000)
	if a == b {
		t.Fatal("identical hashes: salt not random")
	}
}

func TestShortPasswordRejected(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("short password accepted")
	}
}

func TestMalformedHashesDoNotPanic(t *testing.T) {
	for _, h := range []string{"", "x", "a$b$c$d", "pbkdf2-sha256$0$aa$bb", "pbkdf2-sha256$99999999999$aa$bb", "pbkdf2-sha256$1000$!!$!!", "pbkdf2-sha256$1000$aa$"} {
		if VerifyPassword("whatever", h) {
			t.Fatalf("accepted %q", h)
		}
	}
}

func TestTokens(t *testing.T) {
	tok, hash, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if HashToken(tok) != hash || tok == hash || len(tok) < 40 {
		t.Fatal("token/hash mismatch")
	}
	tok2, _, _ := NewToken()
	if tok == tok2 {
		t.Fatal("tokens repeat")
	}
}

func TestLimiter(t *testing.T) {
	now := time.Unix(1000, 0)
	l := NewLimiter(3, time.Minute)
	l.now = func() time.Time { return now }
	for i := 0; i < 3; i++ {
		if !l.Allowed("ip") {
			t.Fatalf("blocked too early at %d", i)
		}
		l.Fail("ip")
	}
	if l.Allowed("ip") {
		t.Fatal("should be blocked")
	}
	if !l.Allowed("other") {
		t.Fatal("keys must be independent")
	}
	now = now.Add(61 * time.Second)
	if !l.Allowed("ip") {
		t.Fatal("window should have expired")
	}
	l.Fail("ip")
	l.Reset("ip")
	if len(l.hits) != 0 {
		t.Fatal("reset leaves state")
	}
}
