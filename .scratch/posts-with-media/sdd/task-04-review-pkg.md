# Review package Task 04
BASE: 2698da3
HEAD: 15211fff4cc002e092d73956fcd652001089baaf

15211ff test(ui): narrow timeline stacked fallback at <60 cols

 internal/ui/layout_media_test.go | 145 +++++++++++++++++++++++++++++++++++++++
 1 file changed, 145 insertions(+)

diff --git a/internal/ui/layout_media_test.go b/internal/ui/layout_media_test.go
index e59b5f5..6cf413f 100644
--- a/internal/ui/layout_media_test.go
+++ b/internal/ui/layout_media_test.go
@@ -1,16 +1,17 @@
 package ui
 
 import (
 	"strings"
 	"testing"
 
+	tea "github.com/charmbracelet/bubbletea"
 	"github.com/local/xeeting/internal/domain"
 )
 
 func TestVisibleRangeFillsTerminalHeight(t *testing.T) {
 	posts := make([]domain.Post, 20)
 	for i := range posts {
 		posts[i] = domain.Post{
 			ID:   string(rune('a' + i%26)),
 			Text: "short",
 		}
@@ -288,20 +289,164 @@ func TestDetailMultiImageNoExtraHint(t *testing.T) {
 	model.mode = modeDetail
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
 	view := model.postView(model.posts[0], true)
 	if strings.Contains(view, "+2") {
 		t.Fatalf("Detail should not show Timeline +N hint:\n%s", view)
 	}
 }
 
+func TestNarrowTimelineMediaPostStackedLayout(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+		LikeCount: 3, ReplyCount: 1,
+	}})
+	model.width = 59
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	textAt := strings.Index(view, "hello")
+	mediaAt := strings.Index(view, "MEDIA")
+	likeAt := strings.Index(view, "Like 3")
+	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
+		t.Fatalf("missing pieces:\n%s", view)
+	}
+	if !(textAt < mediaAt && mediaAt < likeAt) {
+		t.Fatalf("narrow Timeline should stay stacked text → media → engagement:\n%s", view)
+	}
+	lines := strings.Split(view, "\n")
+	for _, line := range lines {
+		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
+			t.Fatalf("narrow Timeline must not side-by-side body and thumb:\n%s", view)
+		}
+	}
+}
+
+func TestTimelineMediaPostSideBySideAtThreshold(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+		LikeCount: 3, ReplyCount: 1,
+	}})
+	model.width = timelineWideMinWidth
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	sideBySide := false
+	for _, line := range strings.Split(view, "\n") {
+		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
+			sideBySide = true
+		}
+	}
+	if !sideBySide {
+		t.Fatalf("at %d cols want side-by-side Timeline media card:\n%s", timelineWideMinWidth, view)
+	}
+}
+
+func TestTimelineMediaLayoutSwitchesOnResize(t *testing.T) {
+	post := domain.Post{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+		LikeCount: 1, ReplyCount: 0,
+	}
+	model := NewModel([]domain.Post{post})
+	model.height = 40
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+
+	model.width = 59
+	narrow := model.postView(post, true)
+	if strings.Contains(narrow, "MEDIA") && strings.Contains(narrow, "hello") &&
+		strings.Index(narrow, "hello") < strings.Index(narrow, "MEDIA") {
+		// stacked: hello before MEDIA on separate concerns — check no same-line pairing
+		for _, line := range strings.Split(narrow, "\n") {
+			if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
+				t.Fatalf("narrow view should be stacked:\n%s", narrow)
+			}
+		}
+	}
+
+	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
+	model = updated.(Model)
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	wide := model.postView(post, true)
+	sideBySide := false
+	for _, line := range strings.Split(wide, "\n") {
+		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
+			sideBySide = true
+		}
+	}
+	if !sideBySide {
+		t.Fatalf("wide view after resize should be side-by-side:\n%s", wide)
+	}
+}
+
+func TestNarrowTimelineLongBodyFullWidth(t *testing.T) {
+	long := strings.Repeat("narrowword ", 80)
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: long,
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}})
+	model.width = 59
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	lines := strings.Split(view, "\n")
+	mediaIdx := -1
+	for i, line := range lines {
+		if strings.Contains(line, "MEDIA") {
+			mediaIdx = i
+			break
+		}
+	}
+	if mediaIdx < 0 {
+		t.Fatalf("missing media:\n%s", view)
+	}
+	gutter := 2 + timelineThumbMaxCols + 1
+	for _, line := range lines[1:mediaIdx] {
+		if idx := strings.Index(line, "narrowword"); idx >= 0 && idx >= gutter {
+			t.Fatalf("narrow body should not use wide side-by-side gutter:\n%s", view)
+		}
+	}
+}
+
+func TestNarrowTimelineLoadingMediaReservesHeight(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "hi",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}})
+	model.width = 59
+	model.height = 40
+	model.focus = 0
+	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", loading: true},
+	}
+	view := model.postView(model.posts[0], true)
+	if !strings.Contains(view, loadingImageLabel) {
+		t.Fatalf("missing loading label:\n%s", view)
+	}
+	textAt := strings.Index(view, "hi")
+	loadAt := strings.Index(view, loadingImageLabel)
+	if textAt < 0 || loadAt < 0 || textAt >= loadAt {
+		t.Fatalf("stacked loading should show body before media reserve:\n%s", view)
+	}
+}
+
 func TestDetailMediaPostStaysStacked(t *testing.T) {
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
 		MediaURLs: []string{"https://example.com/1.jpg"},
 	}})
 	model.width = 80
 	model.mode = modeDetail
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
