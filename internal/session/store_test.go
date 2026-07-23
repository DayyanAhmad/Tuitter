package session

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XEETING_AUTH_TOKEN", "")
	t.Setenv("XEETING_CT0", "")

	if err := Save("auth-token", "csrf-token"); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	authToken, ct0, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if authToken != "auth-token" || ct0 != "csrf-token" {
		t.Fatalf("Load() = (%q, %q), want (%q, %q)", authToken, ct0, "auth-token", "csrf-token")
	}

	info, err := os.Stat(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "xeeting", storeFileName))
	if err != nil {
		t.Fatalf("Stat(store) error = %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("store mode = %04o, want 0600", info.Mode().Perm())
	}
}

func TestLoadUsesEnvironmentOverride(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XEETING_AUTH_TOKEN", "environment-auth")
	t.Setenv("XEETING_CT0", "environment-csrf")

	authToken, ct0, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if authToken != "environment-auth" || ct0 != "environment-csrf" {
		t.Fatalf("Load() = (%q, %q), want environment values", authToken, ct0)
	}
}

func TestLoadRejectsCorruptedStore(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XEETING_AUTH_TOKEN", "")
	t.Setenv("XEETING_CT0", "")

	storeDir := filepath.Join(configHome, "xeeting")
	if err := os.MkdirAll(storeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(storeDir, storeFileName), []byte("not an encrypted session"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want corrupted store error")
	}
}
