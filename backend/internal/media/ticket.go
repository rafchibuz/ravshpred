// Package media authenticates short-lived grants shared by the API and media host.
package media

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

const MaxBytes = 200 * 1024 * 1024
const Retention = 30 * 24 * time.Hour

type Grant struct {
	Action  string
	ID      string
	Owner   string
	Expires int64
	Created int64
	Seconds int
	Bytes   int64
}

var objectName = regexp.MustCompile("^[a-f0-9]{32}$")
var encoding = base64.RawURLEncoding

// The Worker only needs the verification key. The shared seed stays on the two servers.
func signingKey(secret string) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte("ravshan.media.v1:" + secret))
	return ed25519.NewKeyFromSeed(seed[:])
}

func PublicKey(secret string) string {
	return encoding.EncodeToString(signingKey(secret).Public().(ed25519.PublicKey))
}

func Sign(secret string, g Grant) string {
	raw, _ := json.Marshal(g)
	body := encoding.EncodeToString(raw)
	return body + "." + encoding.EncodeToString(ed25519.Sign(signingKey(secret), []byte(body)))
}

func Verify(secret, token, action string) (Grant, bool) {
	var g Grant
	body, sig, ok := strings.Cut(token, ".")
	if !ok || len(secret) < 32 || len(token) > 2048 {
		return g, false
	}
	got, err := encoding.DecodeString(sig)
	if err != nil || !ed25519.Verify(signingKey(secret).Public().(ed25519.PublicKey), []byte(body), got) {
		return g, false
	}
	raw, err := encoding.DecodeString(body)
	if err != nil || json.Unmarshal(raw, &g) != nil {
		return g, false
	}
	return g, g.Action == action && objectName.MatchString(g.ID) && time.Now().Unix() < g.Expires
}
