package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"github.com/ravshann/predlozhka/backend/internal/media"
)

// Exercise the public route from the API without issuing a viewer upload ticket.
// A fresh challenge prevents a cached response from passing the check.
func checkMedia(secret string, transport http.RoundTripper) error {
	if len(secret) < 32 {
		return fmt.Errorf("MEDIA_SECRET missing or too short")
	}
	nonce := make([]byte, 16)
	rand.Read(nonce)
	challenge := media.Grant{Action: "check", ID: hex.EncodeToString(nonce), Expires: time.Now().Unix() + 60}
	req, err := http.NewRequest("GET", "https://ravshan.tv/video-storage/check", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+media.Sign(secret, challenge))
	req.Header.Set("Cache-Control", "no-store")
	client := http.Client{Transport: transport, Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach ravshan.tv via HTTPS")
	}
	defer res.Body.Close()
	if res.StatusCode != 204 {
		return fmt.Errorf("media route returned HTTP %d", res.StatusCode)
	}
	ack, ok := media.Verify(secret, res.Header.Get("X-Media-Ready"), "ready")
	if !ok || ack.ID != challenge.ID {
		return fmt.Errorf("invalid media acknowledgement")
	}
	return nil
}
