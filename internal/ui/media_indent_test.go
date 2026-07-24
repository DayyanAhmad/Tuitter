package ui

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/local/xeeting/internal/domain"
	"github.com/local/xeeting/internal/kittyimg"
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

func TestWideTimelineMediaPlaceholdersIncludeColumnMargin(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "timeline-media-body",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 120
	model.height = 40
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "ROW0\nROW1\nROW2"},
	}

	view := model.View()
	bodyLine := lineContaining(view, "timeline-media-body")
	brandLine := lineContaining(view, "tuitter")
	if bodyLine == "" || brandLine == "" {
		t.Fatalf("missing brand/body:\n%s", view)
	}
	// Locked: leftMargin=(120-80)/2=20; Posts keep 2-col inner indent → 22.
	col := leadingSpaces(brandLine)
	if col != 20 {
		t.Fatalf("column margin = %d, want 20:\n%q", col, brandLine)
	}
	want := col + 2
	if leadingSpaces(bodyLine) != want {
		t.Fatalf("body leading = %d, want %d:\n%q", leadingSpaces(bodyLine), want, bodyLine)
	}

	found := 0
	for _, line := range strings.Split(view, "\n") {
		if !strings.Contains(line, "ROW") {
			continue
		}
		found++
		if leadingSpaces(line) != want {
			t.Fatalf("Timeline Media row leading = %d, want column+inner %d:\n%q\n%s",
				leadingSpaces(line), want, line, view)
		}
	}
	if found != 3 {
		t.Fatalf("Media placeholder rows = %d, want 3:\n%s", found, view)
	}
}

func TestWideDetailMediaPlaceholdersIncludeColumnMargin(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "detail-media-body",
		MediaURLs: []string{"https://example.com/1.jpg", "https://example.com/2.jpg"},
	}})
	model.width = 120
	model.height = 40
	model.mode = modeDetail
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "DROW0\nDROW1"},
	}

	view := model.View()
	bodyLine := lineContaining(view, "detail-media-body")
	brandLine := lineContaining(view, "tuitter")
	if bodyLine == "" || brandLine == "" {
		t.Fatalf("missing brand/body:\n%s", view)
	}
	col := leadingSpaces(brandLine)
	want := col + 2
	if leadingSpaces(bodyLine) != want {
		t.Fatalf("Detail body leading = %d, want %d:\n%q", leadingSpaces(bodyLine), want, bodyLine)
	}

	found := 0
	for _, line := range strings.Split(view, "\n") {
		if !strings.Contains(line, "DROW") {
			continue
		}
		found++
		if leadingSpaces(line) != want {
			t.Fatalf("Detail Media row leading = %d, want column+inner %d:\n%q\n%s",
				leadingSpaces(line), want, line, view)
		}
	}
	if found != 2 {
		t.Fatalf("Detail Media placeholder rows = %d, want 2:\n%s", found, view)
	}
}

func TestWideKittyPlaceholdersKeepFGInsideColumn(t *testing.T) {
	png, err := os.ReadFile("../../testdata/spike.png")
	if err != nil {
		t.Fatal(err)
	}
	payload, err := kittyimg.Build(png, 7, timelineThumbMaxCols, timelineThumbMaxRows)
	if err != nil {
		t.Fatal(err)
	}
	fg := "\x1b[38;2;0;0;7m"

	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "kitty-column-body",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 120
	model.height = 40
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: payload.Placeholders},
	}

	view := model.View()
	bodyLead := leadingSpaces(lineContaining(view, "kitty-column-body"))
	want := 22 // leftMargin 20 + post inner 2
	if bodyLead != want {
		t.Fatalf("body leading = %d, want %d", bodyLead, want)
	}

	phRows := 0
	for _, line := range strings.Split(view, "\n") {
		if !strings.Contains(line, "\U0010EEEE") {
			continue
		}
		phRows++
		if leadingSpaces(line) != want {
			t.Fatalf("Kitty row leading = %d, want %d:\n%q", leadingSpaces(line), want, line)
		}
		if !strings.Contains(line, fg) {
			t.Fatalf("Kitty row missing per-line FG inside column:\n%q", line)
		}
		if strings.Index(line, fg) != want {
			t.Fatalf("FG should follow column+inner pad (%d), got index %d:\n%q",
				want, strings.Index(line, fg), line)
		}
	}
	if phRows != timelineThumbMaxRows {
		t.Fatalf("Kitty placeholder rows = %d, want %d", phRows, timelineThumbMaxRows)
	}
}

func TestWideStackedMediaPlusNAndReserveInsideColumn(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "album-column-body",
		MediaURLs: []string{
			"https://example.com/1.jpg",
			"https://example.com/2.jpg",
			"https://example.com/3.jpg",
		},
		LikeCount: 1,
	}})
	model.width = 120
	model.height = 40
	model.focus = 0
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}

	view := model.View()
	want := 22
	mediaLine := lineContaining(view, "MEDIA")
	if mediaLine == "" {
		t.Fatalf("missing MEDIA:\n%s", view)
	}
	if leadingSpaces(mediaLine) != want {
		t.Fatalf("stacked Media leading = %d, want %d:\n%q", leadingSpaces(mediaLine), want, mediaLine)
	}
	if !strings.Contains(view, "+2") {
		t.Fatalf("wide stacked multi-image should keep +2 inside column:\n%s", view)
	}

	// Loading reserve still stacks and keeps column indent.
	model.media = map[string]activeMedia{
		"1": {postID: "1", loading: true},
	}
	loadView := model.View()
	loadLine := lineContaining(loadView, loadingImageLabel)
	if loadLine == "" {
		t.Fatalf("missing loading label:\n%s", loadView)
	}
	if leadingSpaces(loadLine) != want {
		t.Fatalf("loading reserve leading = %d, want %d:\n%q", leadingSpaces(loadLine), want, loadLine)
	}
	if !strings.Contains(loadView, "+2") {
		t.Fatalf("loading multi-image should keep +2 inside column:\n%s", loadView)
	}

	model.media = map[string]activeMedia{
		"1": {postID: "1", err: errors.New("fetch failed")},
	}
	failView := model.View()
	failLine := lineContaining(failView, "[image failed]")
	if failLine == "" {
		t.Fatalf("missing failed label:\n%s", failView)
	}
	if leadingSpaces(failLine) != want {
		t.Fatalf("failed reserve leading = %d, want %d:\n%q", leadingSpaces(failLine), want, failLine)
	}
}
