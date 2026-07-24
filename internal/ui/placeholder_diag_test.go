package ui

import (
	"os"
	"strings"
	"testing"

	"github.com/local/xeeting/internal/domain"
	"github.com/local/xeeting/internal/kittyimg"
)

// Regression: joining body text onto Kitty placeholder rows wiped the image-id
// FG SGR, so only the first row painted (thin horizontal sliver in Ghostty).
// Stacked Timeline must keep per-row FG intact on every placeholder line.
func TestStackedTimelineKeepsImageIDColorOnEveryPlaceholderRow(t *testing.T) {
	png, err := os.ReadFile("../../testdata/spike.png")
	if err != nil {
		t.Fatal(err)
	}
	payload, err := kittyimg.Build(png, 7, timelineThumbMaxCols, timelineThumbMaxRows)
	if err != nil {
		t.Fatal(err)
	}
	fg := "\x1b[38;2;0;0;7m" // image id 7
	for i, line := range strings.Split(payload.Placeholders, "\n") {
		if !strings.Contains(line, fg) {
			t.Fatalf("placeholder row %d missing per-line FG image id", i)
		}
		if !strings.Contains(line, "\x1b[39m") {
			t.Fatalf("placeholder row %d missing FG reset", i)
		}
	}

	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a",
		Text:      "Agree? stacked body must not kill Kitty rows",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 80
	model.height = 40
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: payload.Placeholders},
	}
	view := model.postView(model.posts[0], true)

	phRows := 0
	for _, line := range strings.Split(view, "\n") {
		if !strings.Contains(line, "\U0010EEEE") {
			continue
		}
		phRows++
		if !strings.Contains(line, fg) {
			t.Fatalf("View placeholder row missing FG on stacked Timeline:\n%s", line)
		}
	}
	if phRows != timelineThumbMaxRows {
		t.Fatalf("placeholder rows = %d, want %d", phRows, timelineThumbMaxRows)
	}
}
