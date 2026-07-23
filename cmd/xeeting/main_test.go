package main

import (
	"bytes"
	"errors"
	"os"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/session"
	"github.com/local/xeeting/internal/xclient"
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
	err := runReader(bytes.NewBufferString("fresh-auth\nfresh-ct0\n"), &output, func(sess xclient.Session) (tea.Model, error) {
		starts++
		if starts == 1 {
			if sess.AuthToken != "expired-auth" || sess.CT0 != "expired-ct0" {
				t.Fatalf("first Session = %#v, want expired cookies", sess)
			}
			authToken, ct0, loadErr := session.Load()
			if loadErr != nil {
				t.Fatal(loadErr)
			}
			if authToken != "expired-auth" || ct0 != "expired-ct0" {
				t.Fatalf("store wiped on expiry = (%q, %q), want expired cookies retained", authToken, ct0)
			}
			return expiredReader{}, nil
		}
		if sess.AuthToken != "fresh-auth" || sess.CT0 != "fresh-ct0" {
			t.Fatalf("re-imported Session = %#v, want fresh cookies", sess)
		}
		return activeReader{}, nil
	}, func(xclient.Session) error { return nil })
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
	err := runReader(bytes.NewBufferString("fresh-auth\nfresh-ct0\n"), &bytes.Buffer{}, func(sess xclient.Session) (tea.Model, error) {
		starts++
		if starts == 1 {
			return expiredReader{}, nil
		}
		if sess.AuthToken != "fresh-auth" || sess.CT0 != "fresh-ct0" {
			t.Fatalf("re-imported Session = %#v, want fresh cookies", sess)
		}
		return activeReader{}, nil
	}, func(xclient.Session) error { return nil })
	if err != nil {
		t.Fatalf("runReader() error = %v", err)
	}
	if starts != 2 {
		t.Fatalf("reader starts = %d, want 2", starts)
	}
}

func TestImportSessionRejectsInvalidCookiesWithoutSaving(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XEETING_AUTH_TOKEN", "")
	t.Setenv("XEETING_CT0", "")

	_, err := importSession(bytes.NewBufferString("bad-auth\nbad-ct0\n"), &bytes.Buffer{}, func(xclient.Session) error {
		return xclient.ErrSessionExpired
	})
	if err == nil {
		t.Fatal("importSession() error = nil, want validation failure")
	}

	_, _, loadErr := session.Load()
	if loadErr == nil {
		t.Fatal("Session store was written despite failed validation")
	}
	if !errors.Is(loadErr, os.ErrNotExist) {
		t.Fatalf("Load() after failed import = %v, want missing store", loadErr)
	}
}

func TestImportSessionSavesAfterSuccessfulValidation(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XEETING_AUTH_TOKEN", "")
	t.Setenv("XEETING_CT0", "")

	sess, err := importSession(bytes.NewBufferString("good-auth\ngood-ct0\n"), &bytes.Buffer{}, func(xclient.Session) error {
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if sess.AuthToken != "good-auth" || sess.CT0 != "good-ct0" {
		t.Fatalf("Session = %#v", sess)
	}
	authToken, ct0, err := session.Load()
	if err != nil {
		t.Fatal(err)
	}
	if authToken != "good-auth" || ct0 != "good-ct0" {
		t.Fatalf("stored Session = (%q, %q)", authToken, ct0)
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
