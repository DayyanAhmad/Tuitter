package ui

import (
	"strings"
	"testing"

	"github.com/local/xeeting/internal/domain"
)

func TestFocusedPlaceholdersIndentEveryRow(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hi",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "ROW0\nROW1\nROW2"},
	}
	view := model.postView(model.posts[0], true)
	for _, row := range []string{"  ROW0", "  ROW1", "  ROW2"} {
		if !strings.Contains(view, row) {
			t.Fatalf("missing indented %q in:\n%s", row, view)
		}
	}
	if strings.Contains(view, "\nROW1") {
		t.Fatalf("unindented placeholder row:\n%s", view)
	}
}
