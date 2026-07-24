package ui

import (
	"context"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/domain"
	"github.com/local/xeeting/internal/kittyimg"
)

func TestFocusedMediaPlaceholdersAppearWithoutAPCInView(t *testing.T) {
	png := mustSpikePNG(t)

	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "with media",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.height = 40
	model.width = 80
	model.fetcher = stubFetcher{png: png}
	model.seedKitty = func(transmit, placement string) tea.Cmd {
		if transmit == "" || placement == "" {
			t.Fatal("seed missing transmit/placement")
		}
		return func() tea.Msg { return kittySeededMsg{} }
	}

	updated, cmd := model.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	model = updated.(Model)
	if cmd == nil {
		t.Fatal("expected media load command after resize with Focus media")
	}
	ready := firstMediaReady(t, cmd)
	if ready.err != nil {
		t.Fatal(ready.err)
	}
	updated, seedCmd := model.Update(ready)
	model = updated.(Model)
	if seedCmd == nil {
		t.Fatal("expected kitty seed command after media ready")
	}
	updated, _ = model.Update(seedCmd())
	model = updated.(Model)

	view := model.View()
	if strings.Contains(view, "\x1b_G") {
		t.Fatalf("View must not contain Kitty APC:\n%q", view)
	}
	if !strings.Contains(view, "\U0010EEEE") {
		t.Fatalf("View missing unicode placeholders:\n%s", view)
	}
	if strings.Contains(view, "press o to open") {
		t.Fatalf("Focused ready media should not show text marker:\n%s", view)
	}
}

func firstMediaReady(t *testing.T, cmd tea.Cmd) mediaReadyMsg {
	t.Helper()
	msg := cmd()
	if ready, ok := msg.(mediaReadyMsg); ok {
		return ready
	}
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		t.Fatalf("expected mediaReadyMsg or BatchMsg, got %T", msg)
	}
	for _, c := range batch {
		if c == nil {
			continue
		}
		if ready, ok := c().(mediaReadyMsg); ok {
			return ready
		}
	}
	t.Fatal("batch had no mediaReadyMsg")
	return mediaReadyMsg{}
}

func TestStaleMediaReadyIsIgnored(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", Text: "a", MediaURLs: []string{"https://example.com/1.jpg"},
	}, {
		ID: "2", Text: "b", MediaURLs: []string{"https://example.com/2.jpg"},
	}})
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.mediaGen = 5
	model.focus = 0

	stale := mediaReadyMsg{
		generation: 4, postID: "1", index: 0, url: "https://example.com/1.jpg",
		payload: kittyimg.Payload{Placeholders: "STALE"},
	}
	updated, _ := model.Update(stale)
	model = updated.(Model)
	if strings.Contains(model.View(), "STALE") {
		t.Fatal("stale media must not apply")
	}
}

type stubFetcher struct {
	png []byte
	err error
}

func (s stubFetcher) FetchPNG(context.Context, string) ([]byte, error) {
	return s.png, s.err
}

func mustSpikePNG(t *testing.T) []byte {
	t.Helper()
	png, err := os.ReadFile("../../testdata/spike.png")
	if err != nil {
		t.Fatal(err)
	}
	return png
}
