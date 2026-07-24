package ui

import (
	"strings"
	"testing"

	"github.com/local/xeeting/internal/domain"
)

func TestVisibleMediaPostsShowImageOrLoadingWithoutFocus(t *testing.T) {
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "A", Handle: "@a", Text: "one", MediaURLs: []string{"https://example.com/1.jpg"}},
		{ID: "2", DisplayName: "B", Handle: "@b", Text: "two", MediaURLs: []string{"https://example.com/2.jpg"}},
		{ID: "3", DisplayName: "C", Handle: "@c", Text: "three"},
	})
	model.focus = 2
	model.height = 40
	model.width = 80
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "IMG-ONE"},
		"2": {postID: "2", loading: true},
	}

	view := model.View()
	if !strings.Contains(view, "IMG-ONE") {
		t.Fatalf("non-Focus Post should show ready Media:\n%s", view)
	}
	if !strings.Contains(view, loadingImageLabel) {
		t.Fatalf("non-Focus Post should show loading while fetching:\n%s", view)
	}
	if strings.Contains(view, "press o to open") {
		t.Fatal("must not show press-o marker")
	}
}

func TestFocusedMediaShowsLoadingWhenFetching(t *testing.T) {
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "A", Handle: "@a", Text: "one", MediaURLs: []string{"https://example.com/1.jpg"}},
	})
	model.focus = 0
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", url: "https://example.com/1.jpg", loading: true},
	}

	view := model.postView(model.posts[0], true)
	if !strings.Contains(view, loadingImageLabel) {
		t.Fatalf("Focus Media should show loading:\n%s", view)
	}
	if strings.Contains(view, "press o to open") {
		t.Fatal("must not show press-o marker")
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
