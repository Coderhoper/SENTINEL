package protocol

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Command struct {
	ID        string          `json:"id"`
	DeviceID  string          `json:"device_id"`
	Type      string          `json:"type"`
	Nonce     string          `json:"nonce"`
	ExpiresAt time.Time       `json:"expires_at"`
	Payload   json.RawMessage `json:"payload"`
	Signature string          `json:"signature"`
}

type signedFields struct {
	ID        string          `json:"id"`
	DeviceID  string          `json:"device_id"`
	Type      string          `json:"type"`
	Nonce     string          `json:"nonce"`
	ExpiresAt time.Time       `json:"expires_at"`
	Payload   json.RawMessage `json:"payload"`
}

var allowed = map[string]bool{
	"heartbeat": true, "collect_status": true, "report_location": true,
	"list_files": true, "move_to_quarantine": true, "download_file": true,
	"upload_file": true, "lock_device": true,
}

func (c Command) signingBytes() ([]byte, error) {
	return json.Marshal(signedFields{c.ID,c.DeviceID,c.Type,c.Nonce,c.ExpiresAt.UTC(),c.Payload})
}

func (c Command) Verify(publicKey ed25519.PublicKey, expectedDevice string, now time.Time) error {
	if len(publicKey) != ed25519.PublicKeySize { return errors.New("invalid server public key") }
	if c.ID == "" || c.Nonce == "" || c.DeviceID != expectedDevice { return errors.New("command identity mismatch") }
	if !allowed[c.Type] { return errors.New("command type is not allowed") }
	if len(c.Payload) == 0 || !json.Valid(c.Payload) { return errors.New("invalid command payload") }
	if c.ExpiresAt.IsZero() || !now.Before(c.ExpiresAt) || c.ExpiresAt.After(now.Add(10*time.Minute)) { return errors.New("command expired or expiry exceeds policy") }
	sig, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(c.Signature))
	if err != nil || len(sig) != ed25519.SignatureSize { return errors.New("invalid command signature") }
	body, err := c.signingBytes(); if err != nil { return err }
	if !ed25519.Verify(publicKey, body, sig) { return errors.New("command signature verification failed") }
	return nil
}

func Sign(c Command, privateKey ed25519.PrivateKey) (Command, error) {
	if len(privateKey) != ed25519.PrivateKeySize { return c, errors.New("invalid signing key") }
	body, err := c.signingBytes(); if err != nil { return c, err }
	c.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(privateKey, body))
	return c, nil
}
