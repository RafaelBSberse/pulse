package push

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// RFC 8291 appendix A example. If this passes, the ciphertext produced by
// encryptWith is byte-for-byte what the RFC specifies.
func TestEncryptMatchesRFC8291Vector(t *testing.T) {
	asPrivRaw, _ := b64.DecodeString("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw")
	asPriv, err := ecdh.P256().NewPrivateKey(asPrivRaw)
	if err != nil {
		t.Fatal(err)
	}
	salt, _ := b64.DecodeString("DGv6ra1nlYgDCS1FRnbzlw")
	uaPub := "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"
	auth := "BTBZMqHH6r4Tts7J_aSIgg"
	got, err := encryptWith([]byte("When I grow up, I want to be a watermelon"), uaPub, auth, asPriv, salt)
	if err != nil {
		t.Fatal(err)
	}
	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if enc := b64.EncodeToString(got); enc != want {
		t.Fatalf("ciphertext mismatch\n got: %s\nwant: %s", enc, want)
	}
}

// decrypt is the browser side of RFC 8291, used to round-trip our own output.
func decrypt(t *testing.T, body []byte, uaPriv *ecdh.PrivateKey, auth []byte) []byte {
	t.Helper()
	salt := body[:16]
	rs := binary.BigEndian.Uint32(body[16:20])
	idLen := int(body[20])
	asPubBytes := body[21 : 21+idLen]
	ct := body[21+idLen:]
	if int(rs) < len(ct) {
		t.Fatalf("record size %d smaller than ciphertext %d", rs, len(ct))
	}
	asPub, err := ecdh.P256().NewPublicKey(asPubBytes)
	if err != nil {
		t.Fatal(err)
	}
	secret, err := uaPriv.ECDH(asPub)
	if err != nil {
		t.Fatal(err)
	}
	prkKey, _ := hkdf.Extract(sha256.New, secret, auth)
	ikm, _ := hkdf.Expand(sha256.New, prkKey, "WebPush: info\x00"+string(uaPriv.PublicKey().Bytes())+string(asPubBytes), 32)
	prk, _ := hkdf.Extract(sha256.New, ikm, salt)
	cek, _ := hkdf.Expand(sha256.New, prk, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Expand(sha256.New, prk, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if pt[len(pt)-1] != 0x02 {
		t.Fatalf("missing last-record delimiter")
	}
	return pt[:len(pt)-1]
}

func TestSendRoundTripAndVAPID(t *testing.T) {
	uaPriv, _ := ecdh.P256().GenerateKey(nil2())
	auth := []byte("0123456789abcdef")
	keys, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}

	var gotBody []byte
	var gotAuth string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody = readAll(r)
		gotAuth = r.Header.Get("Authorization")
		if r.Header.Get("Content-Encoding") != "aes128gcm" {
			t.Errorf("missing content-encoding")
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	s := NewSender(keys, "mailto:test@example.com")
	s.Client = srv.Client()
	s.Now = func() time.Time { return time.Unix(1_700_000_000, 0) }
	sub := Subscription{Endpoint: srv.URL + "/send/abc", P256dh: b64.EncodeToString(uaPriv.PublicKey().Bytes()), Auth: b64.EncodeToString(auth)}
	msg := Message{Title: "Pulso", Body: "Hora de treinar", URL: "/"}
	if err := s.Send(context.Background(), sub, msg.Marshal()); err != nil {
		t.Fatalf("send: %v", err)
	}
	pt := decrypt(t, gotBody, uaPriv, auth)
	if !bytes.Contains(pt, []byte("Hora de treinar")) {
		t.Fatalf("plaintext lost: %s", pt)
	}

	// Verify the VAPID header: k matches our public key and the JWT signature checks out.
	if !strings.HasPrefix(gotAuth, "vapid t=") || !strings.HasSuffix(gotAuth, ", k="+keys.Public) {
		t.Fatalf("bad authorization header: %s", gotAuth)
	}
	jwt := strings.TrimSuffix(strings.TrimPrefix(gotAuth, "vapid t="), ", k="+keys.Public)
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt parts: %d", len(parts))
	}
	sig, _ := b64.DecodeString(parts[2])
	pubBytes, _ := b64.DecodeString(keys.Public)
	pub := ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int).SetBytes(pubBytes[1:33]), Y: new(big.Int).SetBytes(pubBytes[33:65])}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(&pub, digest[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Fatal("VAPID JWT signature does not verify")
	}
	claims, _ := base64.RawURLEncoding.DecodeString(parts[1])
	if !strings.Contains(string(claims), `"aud":"https://127.0.0.1:`) || !strings.Contains(string(claims), `"exp":1700043200`) {
		t.Fatalf("unexpected claims: %s", claims)
	}
}

func TestSendReportsGone(t *testing.T) {
	uaPriv, _ := ecdh.P256().GenerateKey(nil2())
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusGone) }))
	defer srv.Close()
	keys, _ := GenerateKeys()
	s := NewSender(keys, "mailto:t@example.com")
	s.Client = srv.Client()
	sub := Subscription{Endpoint: srv.URL, P256dh: b64.EncodeToString(uaPriv.PublicKey().Bytes()), Auth: b64.EncodeToString([]byte("0123456789abcdef"))}
	if err := s.Send(context.Background(), sub, []byte("x")); err != ErrGone {
		t.Fatalf("want ErrGone, got %v", err)
	}
}

func TestRejectsPlainHTTPEndpoint(t *testing.T) {
	keys, _ := GenerateKeys()
	s := NewSender(keys, "mailto:t@example.com")
	err := s.Send(context.Background(), Subscription{Endpoint: "http://example.com/x"}, []byte("x"))
	if err == nil {
		t.Fatal("expected an error for http endpoints")
	}
}
