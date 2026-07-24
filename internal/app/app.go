package app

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

// Main runs the Timeline Reader. progName is used in error prefixes (e.g. "twitter").
func Main(progName string) {
	if progName == "" {
		progName = "tuitter"
	}
	// Wipe any Kitty images left in this terminal from earlier broken runs.
	fmt.Fprint(os.Stdout, "\x1b_Ga=d\x1b\\")

	if err := RunReader(os.Stdin, os.Stdout, func(sess xclient.Session) (tea.Model, error) {
		loader := timelineLoader{
			client:  xclient.New(nil, ""),
			session: sess,
		}
		program := tea.NewProgram(ui.NewLiveModel(nil, loader, loader).WithRepliesLoader(loader), tea.WithAltScreen())
		model, err := program.Run()
		fmt.Fprint(os.Stdout, "\x1b_Ga=d\x1b\\")
		return model, err
	}, DefaultValidateSession); err != nil {
		fmt.Fprintln(os.Stderr, progName+":", err)
		os.Exit(1)
	}
}

type ReaderStarter func(sess xclient.Session) (tea.Model, error)

type SessionValidator func(sess xclient.Session) error

type sessionExpiryReporter interface {
	SessionExpired() bool
}

func DefaultValidateSession(sess xclient.Session) error {
	_, err := xclient.New(nil, "").LoadHomeTimeline(context.Background(), sess)
	return err
}

func RunReader(input io.Reader, output io.Writer, start ReaderStarter, validate SessionValidator) error {
	reader := bufio.NewReader(input)
	forceImport := false
	for {
		var sess xclient.Session
		var err error
		if forceImport {
			sess, err = ImportSession(reader, output, validate)
		} else {
			sess, err = LoadOrImportSession(reader, output, validate)
		}
		if err != nil {
			return err
		}

		model, err := start(sess)
		if err != nil {
			return err
		}
		expired, ok := model.(sessionExpiryReporter)
		if !ok || !expired.SessionExpired() {
			return nil
		}
		// ADR 0009: hard-stop and re-import without automatic wipe.
		fmt.Fprintln(output, "Session expired. Session cookies must be re-imported.")
		forceImport = true
	}
}

func LoadOrImportSession(input io.Reader, output io.Writer, validate SessionValidator) (xclient.Session, error) {
	authToken, ct0, err := session.Load()
	if err == nil {
		return xclient.Session{AuthToken: authToken, CT0: ct0}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return xclient.Session{}, fmt.Errorf("load Session: %w", err)
	}

	return ImportSession(input, output, validate)
}

func ImportSession(input io.Reader, output io.Writer, validate SessionValidator) (xclient.Session, error) {
	fmt.Fprintln(output, "Import your X web cookies.")
	reader := bufio.NewReader(input)
	authToken, err := promptCookie(reader, output, "auth_token")
	if err != nil {
		return xclient.Session{}, err
	}
	ct0, err := promptCookie(reader, output, "ct0")
	if err != nil {
		return xclient.Session{}, err
	}
	sess := xclient.Session{AuthToken: authToken, CT0: ct0}
	if validate != nil {
		if err := validate(sess); err != nil {
			return xclient.Session{}, fmt.Errorf("Session invalid; cookies were not saved: %w", err)
		}
	}
	if err := session.Save(sess.AuthToken, sess.CT0); err != nil {
		return xclient.Session{}, fmt.Errorf("save Session: %w", err)
	}
	return sess, nil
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

func (l timelineLoader) LoadReplies(ctx context.Context, postID, cursor string) ([]domain.Post, string, error) {
	page, err := l.client.LoadTweetReplies(ctx, l.session, postID, cursor)
	if err != nil {
		return nil, "", err
	}
	return page.Posts, page.NextCursor, nil
}
