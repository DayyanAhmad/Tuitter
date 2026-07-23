package main

import (
	"bytes"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/session"
)

func TestRunReaderReimportsSessionAfterExpiry(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XEETING_AUTH_TOKEN", "")
	t.Setenv("XEETING_CT0", "")

	if err := session.Save("expired-auth", "expired-ct0"); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	starts := 0
	err := runReader(bytes.NewBufferString("fresh-auth\nfresh-ct0\n"), &output, func(authToken, ct0 string) (tea.Model, error) {
		starts++
		if starts == 1 {
			if authToken != "expired-auth" || ct0 != "expired-ct0" {
				t.Fatalf("first Session = (%q, %q), want expired cookies", authToken, ct0)
			}
			return expiredReader{}, nil
		}
		if authToken != "fresh-auth" || ct0 != "fresh-ct0" {
			t.Fatalf("re-imported Session = (%q, %q), want fresh cookies", authToken, ct0)
		}
		return activeReader{}, nil
	})
	if err != nil {
		t.Fatalf("runReader() error = %v", err)
	}
	if starts != 2 {
		t.Fatalf("reader starts = %d, want 2", starts)
	}
	if got := output.String(); !bytes.Contains([]byte(got), []byte("Session expired")) || !bytes.Contains([]byte(got), []byte("Import your X web cookies")) {
		t.Fatalf("output = %q, want expiry and re-import guidance", got)
	}

	authToken, ct0, err := session.Load()
	if err != nil {
		t.Fatal(err)
	}
	if authToken != "fresh-auth" || ct0 != "fresh-ct0" {
		t.Fatalf("stored Session = (%q, %q), want fresh cookies", authToken, ct0)
	}
}

func TestRunReaderReimportsSessionAfterEnvironmentSessionExpires(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XEETING_AUTH_TOKEN", "expired-auth")
	t.Setenv("XEETING_CT0", "expired-ct0")

	starts := 0
	err := runReader(bytes.NewBufferString("fresh-auth\nfresh-ct0\n"), &bytes.Buffer{}, func(authToken, ct0 string) (tea.Model, error) {
		starts++
		if starts == 1 {
			return expiredReader{}, nil
		}
		if authToken != "fresh-auth" || ct0 != "fresh-ct0" {
			t.Fatalf("re-imported Session = (%q, %q), want fresh cookies", authToken, ct0)
		}
		return activeReader{}, nil
	})
	if err != nil {
		t.Fatalf("runReader() error = %v", err)
	}
	if starts != 2 {
		t.Fatalf("reader starts = %d, want 2", starts)
	}
}

type expiredReader struct{}

func (expiredReader) Init() tea.Cmd                       { return nil }
func (expiredReader) Update(tea.Msg) (tea.Model, tea.Cmd) { return expiredReader{}, nil }
func (expiredReader) View() string                        { return "" }
func (expiredReader) SessionExpired() bool                { return true }

type activeReader struct{}

func (activeReader) Init() tea.Cmd                       { return nil }
func (activeReader) Update(tea.Msg) (tea.Model, tea.Cmd) { return activeReader{}, nil }
func (activeReader) View() string                        { return "" }
