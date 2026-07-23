package ui

import (
	"strings"
	"testing"

	"github.com/local/xeeting/internal/domain"
)

func TestViewShowsMediaMarkerWithoutGraphics(t *testing.T) {
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "A", Handle: "@a", Text: "one", MediaURLs: []string{"https://example.com/1.jpg"}},
		{ID: "2", DisplayName: "B", Handle: "@b", Text: "two"},
	})
	model.focus = 0
	model.height = 40

	view := model.View()
	if !strings.Contains(view, mediaMarker) {
		t.Fatalf("View missing media marker:\n%s", view)
	}
	if strings.Contains(view, "\x1b_G") || strings.Contains(view, "▄") {
		t.Fatalf("View must not emit graphics protocol or half-blocks:\n%q", view)
	}
}

func TestViewShowsPageAroundFocus(t *testing.T) {
	posts := make([]domain.Post, 10)
	for i := range posts {
		posts[i] = domain.Post{
			ID:          string(rune('a' + i)),
			DisplayName: "User" + string(rune('A'+i)),
			Handle:      "@u" + string(rune('a'+i)),
			Text:        "body-" + string(rune('a'+i)),
		}
	}
	model := NewModel(posts)
	model.focus = 5
	model.height = 40

	view := model.View()
	if !strings.Contains(view, "body-f") {
		t.Fatalf("View missing Focused Post:\n%s", view)
	}
	if !strings.Contains(view, "body-e") && !strings.Contains(view, "body-g") {
		t.Fatalf("View should show neighbors around Focus:\n%s", view)
	}
}
