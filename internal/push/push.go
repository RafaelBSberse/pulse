// Package push sends Web Push notifications (RFC 8030, RFC 8291 aes128gcm,
// RFC 8292 VAPID) using only the Go standard library.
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
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"time"
)

var b64 = base64.RawURLEncoding

// Keys is a VAPID key pair in the formats browsers expect.
type Keys struct {
	Private string // base64url, raw 32-byte scalar
	Public  string // base64url, uncompressed P-256 point (65 bytes)
}

// GenerateKeys creates a new VAPID key pair.
func GenerateKeys() (Keys, error) {
	priv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return Keys{}, err
	}
	return Keys{Private: b64.EncodeToString(priv.Bytes()), Public: b64.EncodeToString(priv.PublicKey().Bytes())}, nil
}

// Subscription is what the browser's PushManager gives us.
type Subscription struct {
	Endpoint string
	P256dh   string // base64url, 65 bytes
	Auth     string // base64url, 16 bytes
}

// ErrGone means the push service no longer knows the subscription (404/410).
var ErrGone = errors.New("push subscription is gone")

// Sender posts encrypted messages to push services.
type Sender struct {
	Keys    Keys
	Subject string // "mailto:..." or an https URL, sent in the VAPID claim
	Client  *http.Client
	Now     func() time.Time
}

// NewSender builds a Sender with sane defaults.
func NewSender(keys Keys, subject string) *Sender {
	return &Sender{Keys: keys, Subject: subject, Client: &http.Client{Timeout: 15 * time.Second}, Now: time.Now}
}

// Send encrypts payload for sub and delivers it.
func (s *Sender) Send(ctx context.Context, sub Subscription, payload []byte) error {
	u, err := url.Parse(sub.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("bad push endpoint")
	}
	body, err := Encrypt(payload, sub.P256dh, sub.Auth)
	if err != nil {
		return err
	}
	jwt, err := s.vapidJWT(u.Scheme + "://" + u.Host)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", "86400")
	req.Header.Set("Urgency", "normal")
	req.Header.Set("Authorization", "vapid t="+jwt+", k="+s.Keys.Public)
	resp, err := s.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return ErrGone
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return fmt.Errorf("push service answered %d", resp.StatusCode)
	}
	return nil
}

// vapidJWT builds the ES256 JWT of RFC 8292 for the given audience origin.
func (s *Sender) vapidJWT(aud string) (string, error) {
	d, err := b64.DecodeString(s.Keys.Private)
	if err != nil {
		return "", err
	}
	ecPriv, err := ecdh.P256().NewPrivateKey(d)
	if err != nil {
		return "", err
	}
	pub := ecPriv.PublicKey().Bytes()
	key := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int).SetBytes(pub[1:33]), Y: new(big.Int).SetBytes(pub[33:65])},
		D:         new(big.Int).SetBytes(d),
	}
	header, _ := json.Marshal(map[string]string{"typ": "JWT", "alg": "ES256"})
	claims, _ := json.Marshal(map[string]any{"aud": aud, "exp": s.Now().Add(12 * time.Hour).Unix(), "sub": s.Subject})
	signing := b64.EncodeToString(header) + "." + b64.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signing))
	r, sg, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	sg.FillBytes(sig[32:])
	return signing + "." + b64.EncodeToString(sig), nil
}

// Encrypt implements RFC 8291 (aes128gcm) with a fresh ephemeral key and salt.
func Encrypt(plaintext []byte, uaPublicB64, authB64 string) ([]byte, error) {
	asPriv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return encryptWith(plaintext, uaPublicB64, authB64, asPriv, salt)
}

// encryptWith is Encrypt with injectable randomness, so tests can use the RFC vector.
func encryptWith(plaintext []byte, uaPublicB64, authB64 string, asPriv *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	uaPubBytes, err := b64.DecodeString(uaPublicB64)
	if err != nil {
		return nil, fmt.Errorf("bad p256dh: %w", err)
	}
	authSecret, err := b64.DecodeString(authB64)
	if err != nil || len(authSecret) != 16 {
		return nil, errors.New("bad auth secret")
	}
	uaPub, err := ecdh.P256().NewPublicKey(uaPubBytes)
	if err != nil {
		return nil, fmt.Errorf("bad p256dh key: %w", err)
	}
	secret, err := asPriv.ECDH(uaPub)
	if err != nil {
		return nil, err
	}
	asPub := asPriv.PublicKey().Bytes()

	// RFC 8291 section 3.4
	prkKey, err := hkdf.Extract(sha256.New, secret, authSecret)
	if err != nil {
		return nil, err
	}
	keyInfo := "WebPush: info\x00" + string(uaPubBytes) + string(asPub)
	ikm, err := hkdf.Expand(sha256.New, prkKey, keyInfo, 32)
	if err != nil {
		return nil, err
	}
	// RFC 8188 section 2.2/2.3
	prk, err := hkdf.Extract(sha256.New, ikm, salt)
	if err != nil {
		return nil, err
	}
	cek, err := hkdf.Expand(sha256.New, prk, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Expand(sha256.New, prk, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	const recordSize = 4096
	if len(plaintext) > recordSize-17-1 { // tag + delimiter
		return nil, errors.New("payload too large for a single record")
	}
	record := append(append([]byte{}, plaintext...), 0x02) // last-record delimiter
	ct := gcm.Seal(nil, nonce, record, nil)

	hdr := make([]byte, 0, 16+4+1+len(asPub))
	hdr = append(hdr, salt...)
	hdr = binary.BigEndian.AppendUint32(hdr, recordSize)
	hdr = append(hdr, byte(len(asPub)))
	hdr = append(hdr, asPub...)
	return append(hdr, ct...), nil
}

// Message is the JSON the service worker receives.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag,omitempty"`
}

// Marshal encodes the message.
func (m Message) Marshal() []byte {
	b, _ := json.Marshal(m)
	return b
}
