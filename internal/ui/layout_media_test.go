package ui

import (
	"strings"
	"testing"

	"github.com/local/xeeting/internal/domain"
)

func TestVisibleRangeFillsTerminalHeight(t *testing.T) {
	posts := make([]domain.Post, 20)
	for i := range posts {
		posts[i] = domain.Post{
			ID:   string(rune('a' + i%26)),
			Text: "short",
		}
	}
	model := NewModel(posts)
	model.focus = 10
	model.height = 40
	model.width = 80

	start, end := model.visibleRange()
	visible := end - start
	if visible < 5 {
		t.Fatalf("visible posts = %d (range %d:%d), want enough to fill a tall terminal", visible, start, end)
	}
	if model.focus < start || model.focus >= end {
		t.Fatalf("Focus %d outside visible range %d:%d", model.focus, start, end)
	}
}

func TestTimelinePageKeepsNeighborsWhenFocusHasMedia(t *testing.T) {
	posts := make([]domain.Post, 10)
	for i := range posts {
		posts[i] = domain.Post{
			ID:   string(rune('a' + i)),
			Text: "body-" + string(rune('a'+i)),
		}
	}
	posts[5].MediaURLs = []string{"https://example.com/1.jpg"}

	model := NewModel(posts)
	model.focus = 5
	model.height = 40
	model.width = 80
	model.media = map[string]activeMedia{
		"f": {postID: "f", ready: true, placeholders: "IMG"},
	}

	start, end := model.visibleRange()
	if end-start < 3 {
		t.Fatalf("visible range %d:%d too small with Focus Media", start, end)
	}

	view := model.View()
	if !strings.Contains(view, "body-e") || !strings.Contains(view, "body-g") {
		t.Fatalf("want neighbors around Focus Media Post:\n%s", view)
	}
}

func TestPostViewPutsMediaBetweenTextAndEngagement(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
		MediaURLs: []string{"https://example.com/1.jpg"},
		LikeCount: 3, ReplyCount: 1,
	}})
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	textAt := strings.Index(view, "hello")
	mediaAt := strings.Index(view, "MEDIA")
	likeAt := strings.Index(view, "Like 3")
	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
		t.Fatalf("missing pieces:\n%s", view)
	}
	if !(textAt < mediaAt && mediaAt < likeAt) {
		t.Fatalf("want text → media → engagement, got order in:\n%s", view)
	}
}
