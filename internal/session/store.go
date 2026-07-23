// Package session persists the X Session cookies needed by xeeting.
//
// Load uses XEETING_AUTH_TOKEN and XEETING_CT0 when either environment
// variable is set. Both must be set together; environment values are never
// mixed with the on-disk Session store.
package session

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	storeDirectory = "xeeting"
	storeFileName  = "session.enc"
	keyFileName    = "session.key"
)

var (
	ErrIncompleteEnvironment = errors.New("XEETING_AUTH_TOKEN and XEETING_CT0 must both be set")
	ErrInvalidSession        = errors.New("auth token and ct0 must both be non-empty")
)

type storedSession struct {
	AuthToken string `json:"auth_token"`
	CT0       string `json:"ct0"`
}

// Save encrypts the supplied Session cookies under the user's config
// directory. The Session and its encryption key are owner-readable only.
func Save(authToken, ct0 string) error {
	if authToken == "" || ct0 == "" {
		return ErrInvalidSession
	}

	dir, err := sessionDirectory()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create session directory: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("secure session directory: %w", err)
	}

	key, err := loadOrCreateKey(filepath.Join(dir, keyFileName))
	if err != nil {
		return err
	}
	plaintext, err := json.Marshal(storedSession{AuthToken: authToken, CT0: ct0})
	if err != nil {
		return fmt.Errorf("encode session: %w", err)
	}
	ciphertext, err := encrypt(key, plaintext)
	if err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(dir, storeFileName), ciphertext, 0o600); err != nil {
		return fmt.Errorf("write encrypted session: %w", err)
	}
	return os.Chmod(filepath.Join(dir, storeFileName), 0o600)
}

// Load returns environment-supplied Session cookies when configured, otherwise
// decrypts the local Session store.
func Load() (authToken, ct0 string, err error) {
	envAuthToken, envCT0 := os.Getenv("XEETING_AUTH_TOKEN"), os.Getenv("XEETING_CT0")
	if envAuthToken != "" || envCT0 != "" {
		if envAuthToken == "" || envCT0 == "" {
			return "", "", ErrIncompleteEnvironment
		}
		return envAuthToken, envCT0, nil
	}

	dir, err := sessionDirectory()
	if err != nil {
		return "", "", err
	}
	key, err := os.ReadFile(filepath.Join(dir, keyFileName))
	if err != nil {
		return "", "", fmt.Errorf("read session key: %w", err)
	}
	ciphertext, err := os.ReadFile(filepath.Join(dir, storeFileName))
	if err != nil {
		return "", "", fmt.Errorf("read encrypted session: %w", err)
	}
	plaintext, err := decrypt(key, ciphertext)
	if err != nil {
		return "", "", fmt.Errorf("decrypt session: %w", err)
	}

	var stored storedSession
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return "", "", fmt.Errorf("decode session: %w", err)
	}
	if stored.AuthToken == "" || stored.CT0 == "" {
		return "", "", ErrInvalidSession
	}
	return stored.AuthToken, stored.CT0, nil
}

// Clear removes the encrypted Session cookies while retaining the encryption
// key for a subsequent import.
func Clear() error {
	dir, err := sessionDirectory()
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, storeFileName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove encrypted session: %w", err)
	}
	return nil
}

func sessionDirectory() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config directory: %w", err)
	}
	return filepath.Join(configDir, storeDirectory), nil
}

func loadOrCreateKey(path string) ([]byte, error) {
	key, err := os.ReadFile(path)
	if err == nil {
		if len(key) != 32 {
			return nil, errors.New("invalid session key")
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read session key: %w", err)
	}

	key = make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("generate session key: %w", err)
	}
	if err := os.WriteFile(path, key, 0o600); err != nil {
		return nil, fmt.Errorf("write session key: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, fmt.Errorf("secure session key: %w", err)
	}
	return key, nil
}

func encrypt(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create AEAD: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func decrypt(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	return gcm.Open(nil, ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():], nil)
}
