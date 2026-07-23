package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/domain"
	"github.com/local/xeeting/internal/session"
	"github.com/local/xeeting/internal/ui"
	"github.com/local/xeeting/internal/xclient"
)

func main() {
	if err := runReader(os.Stdin, os.Stdout, func(authToken, ct0 string) (tea.Model, error) {
		loader := timelineLoader{
			client:  xclient.New(nil, ""),
			session: xclient.Session{AuthToken: authToken, CT0: ct0},
		}
		program := tea.NewProgram(ui.NewLiveModel(nil, loader, loader), tea.WithAltScreen())
		return program.Run()
	}); err != nil {
		fmt.Fprintln(os.Stderr, "xeeting:", err)
		os.Exit(1)
	}
}

type readerStarter func(authToken, ct0 string) (tea.Model, error)

type sessionExpiryReporter interface {
	SessionExpired() bool
}

func runReader(input io.Reader, output io.Writer, start readerStarter) error {
	reader := bufio.NewReader(input)
	forceImport := false
	for {
		var authToken, ct0 string
		var err error
		if forceImport {
			authToken, ct0, err = importSession(reader, output)
		} else {
			authToken, ct0, err = loadOrImportSession(reader, output)
		}
		if err != nil {
			return err
		}

		model, err := start(authToken, ct0)
		if err != nil {
			return err
		}
		expired, ok := model.(sessionExpiryReporter)
		if !ok || !expired.SessionExpired() {
			return nil
		}
		if err := session.Clear(); err != nil {
			return fmt.Errorf("clear expired Session: %w", err)
		}
		fmt.Fprintln(output, "Session expired. Session cookies must be re-imported.")
		forceImport = true
	}
}

func loadOrImportSession(input io.Reader, output io.Writer) (authToken, ct0 string, err error) {
	authToken, ct0, err = session.Load()
	if err == nil {
		return authToken, ct0, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", "", fmt.Errorf("load Session: %w", err)
	}

	return importSession(input, output)
}

func importSession(input io.Reader, output io.Writer) (authToken, ct0 string, err error) {
	fmt.Fprintln(output, "No Session store found. Import your X web cookies.")
	reader := bufio.NewReader(input)
	authToken, err = promptCookie(reader, output, "auth_token")
	if err != nil {
		return "", "", err
	}
	ct0, err = promptCookie(reader, output, "ct0")
	if err != nil {
		return "", "", err
	}
	if err := session.Save(authToken, ct0); err != nil {
		return "", "", fmt.Errorf("save Session: %w", err)
	}
	return authToken, ct0, nil
}

func promptCookie(reader *bufio.Reader, output io.Writer, name string) (string, error) {
	fmt.Fprintf(output, "%s: ", name)
	value, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read %s: %w", name, err)
	}
	return strings.TrimSpace(value), nil
}

type timelineLoader struct {
	client  *xclient.Client
	session xclient.Session
}

func (l timelineLoader) LoadHomeTimeline(ctx context.Context) ([]domain.Post, error) {
	return l.client.LoadHomeTimeline(ctx, l.session)
}

func (l timelineLoader) ToggleLike(ctx context.Context, postID string, liked bool) error {
	return l.client.ToggleLike(ctx, l.session, postID, liked)
}
