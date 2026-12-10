package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

const service = "Sentinel Desktop Agent"
const privateKeyAccount = "device-ed25519-private-key"
const deviceIDAccount = "device-id"

type Identity struct {
	PrivateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
}

func LoadExisting() (*Identity, error) {
	encoded, err := keyring.Get(service, privateKeyAccount)
	if err != nil {
		return nil, fmt.Errorf("load paired device identity from OS credential store: %w", err)
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return nil, errors.New("stored Sentinel identity is invalid; refusing to overwrite it")
	}
	privateKey := ed25519.PrivateKey(raw)
	publicKey, ok := privateKey.Public().(ed25519.PublicKey)
	if !ok || len(publicKey) != ed25519.PublicKeySize {
		return nil, errors.New("stored Sentinel identity has an invalid public key")
	}
	return &Identity{PrivateKey: privateKey, PublicKey: publicKey}, nil
}

func LoadOrCreate() (*Identity, error) {
	encoded, err := keyring.Get(service, privateKeyAccount)
	if err == nil {
		raw, decodeErr := base64.StdEncoding.DecodeString(encoded)
		if decodeErr != nil || len(raw) != ed25519.PrivateKeySize {
			return nil, errors.New("stored Sentinel identity is invalid; refusing to overwrite it")
		}
		privateKey := ed25519.PrivateKey(raw)
		publicKey, ok := privateKey.Public().(ed25519.PublicKey)
		if !ok || len(publicKey) != ed25519.PublicKeySize {
			return nil, errors.New("stored Sentinel identity has an invalid public key")
		}
		return &Identity{PrivateKey: privateKey, PublicKey: publicKey}, nil
	}
	if !errors.Is(err, keyring.ErrNotFound) {
		return nil, fmt.Errorf("OS credential store unavailable: %w", err)
	}
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate device identity: %w", err)
	}
	if err := keyring.Set(service, privateKeyAccount, base64.StdEncoding.EncodeToString(privateKey)); err != nil {
		return nil, fmt.Errorf("store device identity in OS credential store: %w", err)
	}
	return &Identity{PrivateKey: privateKey, PublicKey: publicKey}, nil
}

func SaveDeviceID(id string) error {
	if id == "" {
		return errors.New("device ID is required")
	}
	return keyring.Set(service, deviceIDAccount, id)
}

func LoadDeviceID() (string, error) {
	return keyring.Get(service, deviceIDAccount)
}
