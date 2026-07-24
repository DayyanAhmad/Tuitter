package ui_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/local/xeeting/internal/ui"
	"github.com/local/xeeting/internal/xclient"
	"github.com/muesli/termenv"
)

// Feedback loop: GraphQL fixture → mapped Posts → Timeline View must not show raw t.co
// when URL entities / media tails are present.
func TestFixtureTimelineHidesMappedTco(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })

	fixtures := []string{
		"home_timeline_with_urls.json",
		"home_timeline_note_tweet_urls.json",
		"home_timeline_visibility_urls.json",
		"home_timeline_gif_poster.json",
	}
	root := filepath.Join("..", "xclient", "testdata")

	for _, name := range fixtures {
		t.Run(name, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(root, name))
			if err != nil {
				t.Fatal(err)
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(body)
			}))
			defer srv.Close()

			posts, err := xclient.New(srv.Client(), srv.URL).LoadHomeTimeline(
				context.Background(),
				xclient.Session{AuthToken: "a", CT0: "b"},
			)
			if err != nil {
				t.Fatal(err)
			}
			if len(posts) == 0 {
				t.Fatal("no posts")
			}
			m := ui.NewModel(posts)
			updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
			m = updated.(ui.Model)
			plain := ansi.Strip(m.View())
			if strings.Contains(plain, "t.co/") {
				t.Fatalf("View still shows raw t.co:\n%s", plain)
			}
			switch name {
			case "home_timeline_with_urls.json":
				if !strings.Contains(plain, "kero.sh/docs") {
					t.Fatalf("missing display label:\n%s", plain)
				}
			case "home_timeline_note_tweet_urls.json":
				if !strings.Contains(plain, "github.blog/changelog") {
					t.Fatalf("missing note display label:\n%s", plain)
				}
			case "home_timeline_visibility_urls.json":
				if !strings.Contains(plain, "img2three.js.org") {
					t.Fatalf("missing visibility display label:\n%s", plain)
				}
				if !strings.Contains(plain, "Very UK") {
					t.Fatalf("missing media-only body:\n%s", plain)
				}
			case "home_timeline_gif_poster.json":
				if !strings.Contains(plain, "canvasui.dev/docs/component") {
					t.Fatalf("missing body display label:\n%s", plain)
				}
				if strings.Contains(plain, "pic.x.com") {
					t.Fatalf("media tail should be omitted when poster Media shown:\n%s", plain)
				}
			}
		})
	}
}
