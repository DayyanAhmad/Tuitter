# Final branch review package
BASE: f6ec19b
HEAD: 15211fff4cc002e092d73956fcd652001089baaf

## Commits
15211ff test(ui): narrow timeline stacked fallback at <60 cols
2698da3 feat(ui): show +N hint on multi-image Timeline cards
d513131 test(ui): fix media key in wrap-under packing test
a695a8d feat(ui): long media post body wraps under thumb
993b140 feat(ui): wide Timeline side-by-side media card

## Stat
 internal/ui/layout_media_test.go | 386 ++++++++++++++++++++++++++++++++++++++-
 internal/ui/media_render.go      | 189 ++++++++++++++++++-
 internal/ui/model.go             |  24 +++
 3 files changed, 591 insertions(+), 8 deletions(-)

## Diff
diff --git a/internal/ui/layout_media_test.go b/internal/ui/layout_media_test.go
index 489a0cc..6cf413f 100644
--- a/internal/ui/layout_media_test.go
+++ b/internal/ui/layout_media_test.go
@@ -2,10 +2,11 @@ package ui
 
 import (
 	"strings"
 	"testing"
 
+	tea "github.com/charmbracelet/bubbletea"
 	"github.com/local/xeeting/internal/domain"
 )
 
 func TestVisibleRangeFillsTerminalHeight(t *testing.T) {
 	posts := make([]domain.Post, 20)
@@ -57,16 +58,253 @@ func TestTimelinePageKeepsNeighborsWhenFocusHasMedia(t *testing.T) {
 	if !strings.Contains(view, "body-e") || !strings.Contains(view, "body-g") {
 		t.Fatalf("want neighbors around Focus Media Post:\n%s", view)
 	}
 }
 
-func TestPostViewPutsMediaBetweenTextAndEngagement(t *testing.T) {
+func TestWideTimelineMediaPostSideBySideLayout(t *testing.T) {
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
 		MediaURLs: []string{"https://example.com/1.jpg"},
 		LikeCount: 3, ReplyCount: 1,
 	}})
+	model.width = 80
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	lines := strings.Split(view, "\n")
+	if len(lines) < 3 {
+		t.Fatalf("view too short:\n%s", view)
+	}
+	if !strings.Contains(lines[0], "A") || !strings.Contains(lines[0], "@a") {
+		t.Fatalf("header should be first full-width line:\n%s", view)
+	}
+
+	engIdx := -1
+	for i, line := range lines {
+		if strings.Contains(line, "Like 3") {
+			engIdx = i
+			break
+		}
+	}
+	if engIdx < 0 {
+		t.Fatalf("missing engagement:\n%s", view)
+	}
+
+	sideBySide := false
+	for _, line := range lines[1:engIdx] {
+		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
+			sideBySide = true
+		}
+		if strings.Contains(line, "MEDIA") && !strings.Contains(line, "hello") {
+			t.Fatalf("thumb should not sit alone between body and engagement:\n%s", view)
+		}
+	}
+	if !sideBySide {
+		t.Fatalf("want thumb beside body on wide Timeline:\n%s", view)
+	}
+}
+
+func TestWideTimelineTextOnlyPostStaysStacked(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "plain text",
+		LikeCount: 1, ReplyCount: 0,
+	}})
+	model.width = 80
+	view := model.postView(model.posts[0], false)
+	lines := strings.Split(view, "\n")
+	if len(lines) < 3 {
+		t.Fatalf("view too short:\n%s", view)
+	}
+	if !strings.Contains(lines[1], "plain text") {
+		t.Fatalf("body should follow header directly:\n%s", view)
+	}
+	// Side-by-side rows would pair a wide left gutter with body; text-only has no MEDIA marker.
+	for _, line := range lines[1 : len(lines)-1] {
+		if strings.Contains(line, "MEDIA") {
+			t.Fatalf("text-only Post must not show media column:\n%s", view)
+		}
+	}
+}
+
+func TestTimelineThumbCellsCappedAt24x8(t *testing.T) {
+	model := NewModel(nil)
+	model.width = 120
+	model.mode = modeTimeline
+	cols, rows := model.mediaCells()
+	if cols != 24 || rows != 8 {
+		t.Fatalf("timeline thumb = %dx%d, want 24x8", cols, rows)
+	}
+}
+
+func TestLoadingMediaReservesThumbBoxHeight(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "hi",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}})
+	model.width = 80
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
+	lines := strings.Split(view, "\n")
+	engIdx := -1
+	for i, line := range lines {
+		if strings.Contains(line, "Like") {
+			engIdx = i
+			break
+		}
+	}
+	cardRows := engIdx - 1
+	if cardRows < 8 {
+		t.Fatalf("loading should reserve thumb box (>=8 rows), got %d card rows:\n%s", cardRows, view)
+	}
+}
+
+func TestWideTimelineLongBodyWrapsUnderThumb(t *testing.T) {
+	long := strings.Repeat("wrapword ", 120)
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: long,
+		MediaURLs: []string{"https://example.com/1.jpg"},
+		LikeCount: 2, ReplyCount: 1,
+	}})
+	model.width = 80
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	lines := strings.Split(view, "\n")
+
+	engIdx := -1
+	for i, line := range lines {
+		if strings.Contains(line, "Like 2") {
+			engIdx = i
+			break
+		}
+	}
+	if engIdx < 0 {
+		t.Fatalf("missing engagement:\n%s", view)
+	}
+
+	sideBySide := 0
+	underThumb := 0
+	gutter := 2 + timelineThumbMaxCols + 1
+	for _, line := range lines[1:engIdx] {
+		idx := strings.Index(line, "wrapword")
+		if idx < 0 {
+			continue
+		}
+		if idx >= gutter {
+			sideBySide++
+		} else {
+			underThumb++
+		}
+	}
+	if sideBySide != timelineThumbMaxRows {
+		t.Fatalf("want %d side-by-side rows beside thumb, got %d:\n%s", timelineThumbMaxRows, sideBySide, view)
+	}
+	if underThumb < 2 {
+		t.Fatalf("long body should continue full-width under thumb, got %d under rows:\n%s", underThumb, view)
+	}
+}
+
+func TestVisibleRangeBudgetsWrapUnderLines(t *testing.T) {
+	long := strings.Repeat("packword ", 120)
+	posts := make([]domain.Post, 10)
+	for i := range posts {
+		posts[i] = domain.Post{
+			ID:   string(rune('a' + i)),
+			Text: "short-" + string(rune('a'+i)),
+		}
+	}
+	posts[5].Text = long
+	posts[5].MediaURLs = []string{"https://example.com/1.jpg"}
+
+	model := NewModel(posts)
+	model.focus = 5
+	model.height = 40
+	model.width = 80
+	model.media = map[string]activeMedia{
+		"f": {postID: "f", ready: true, placeholders: "IMG"},
+	}
+
+	start, end := model.visibleRange()
+	if end-start < 3 {
+		t.Fatalf("visible range %d:%d too small; wrap-under height not budgeted", start, end)
+	}
+
+	view := model.View()
+	if !strings.Contains(view, "short-e") || !strings.Contains(view, "short-g") {
+		t.Fatalf("want neighbors around long Focus Media Post:\n%s", view)
+	}
+}
+
+func TestWideTimelineSingleImageNoExtraHint(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "solo",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}})
+	model.width = 80
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	if strings.Contains(view, "+") {
+		t.Fatalf("single-image Post must not show +N hint:\n%s", view)
+	}
+}
+
+func TestWideTimelineMultiImageShowsExtraHint(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "album",
+		MediaURLs: []string{
+			"https://example.com/1.jpg",
+			"https://example.com/2.jpg",
+			"https://example.com/3.jpg",
+		},
+	}})
+	model.width = 80
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	if !strings.Contains(view, "+2") {
+		t.Fatalf("3-image Post should show +2 hint:\n%s", view)
+	}
+}
+
+func TestDetailMultiImageNoExtraHint(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "album",
+		MediaURLs: []string{
+			"https://a/1.jpg", "https://a/2.jpg", "https://a/3.jpg",
+		},
+	}})
+	model.width = 80
+	model.mode = modeDetail
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	if strings.Contains(view, "+2") {
+		t.Fatalf("Detail should not show Timeline +N hint:\n%s", view)
+	}
+}
+
+func TestNarrowTimelineMediaPostStackedLayout(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+		LikeCount: 3, ReplyCount: 1,
+	}})
+	model.width = 59
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
 	view := model.postView(model.posts[0], true)
 	textAt := strings.Index(view, "hello")
@@ -74,8 +312,152 @@ func TestPostViewPutsMediaBetweenTextAndEngagement(t *testing.T) {
 	likeAt := strings.Index(view, "Like 3")
 	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
 		t.Fatalf("missing pieces:\n%s", view)
 	}
 	if !(textAt < mediaAt && mediaAt < likeAt) {
-		t.Fatalf("want text → media → engagement, got order in:\n%s", view)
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
+func TestDetailMediaPostStaysStacked(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}})
+	model.width = 80
+	model.mode = modeDetail
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.postView(model.posts[0], true)
+	textAt := strings.Index(view, "hello")
+	mediaAt := strings.Index(view, "MEDIA")
+	likeAt := strings.Index(view, "Like")
+	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
+		t.Fatalf("missing pieces:\n%s", view)
+	}
+	if !(textAt < mediaAt && mediaAt < likeAt) {
+		t.Fatalf("Detail should stay stacked text → media → engagement:\n%s", view)
 	}
 }
diff --git a/internal/ui/media_render.go b/internal/ui/media_render.go
index 727e2a9..d13bb8c 100644
--- a/internal/ui/media_render.go
+++ b/internal/ui/media_render.go
@@ -2,15 +2,23 @@ package ui
 
 import (
 	"context"
 	"fmt"
 	"os"
+	"strings"
 
 	tea "github.com/charmbracelet/bubbletea"
+	"github.com/charmbracelet/lipgloss"
 	"github.com/local/xeeting/internal/kittyimg"
 )
 
+const (
+	timelineWideMinWidth = 60
+	timelineThumbMaxCols = 24
+	timelineThumbMaxRows = 8
+)
+
 // mediaPrefetch is how many Posts above/below the visible page to start
 // loading Media for, so scrolling feels seamless.
 const mediaPrefetch = 4
 
 type activeMedia struct {
@@ -59,13 +67,35 @@ func (m Model) mediaCells() (cols, rows int) {
 	if m.mode == modeDetail {
 		cols = min(56, max(28, w-4))
 		rows = min(22, max(12, cols*2/5))
 		return cols, rows
 	}
-	cols = min(36, max(20, w-10))
-	rows = min(10, max(6, cols/4))
-	return cols, rows
+	return m.timelineThumbCells()
+}
+
+func (m Model) timelineWide() bool {
+	w := m.width
+	if w <= 0 {
+		w = 80
+	}
+	return w >= timelineWideMinWidth
+}
+
+func (m Model) timelineThumbCells() (cols, rows int) {
+	return timelineThumbMaxCols, timelineThumbMaxRows
+}
+
+func (m Model) timelineBodyWidth(thumbCols int) int {
+	w := m.width
+	if w <= 0 {
+		w = 80
+	}
+	body := w - 2 - thumbCols - 1
+	if body < 1 {
+		body = 1
+	}
+	return body
 }
 
 // mediaLoadRange is the visible page expanded by mediaPrefetch Posts.
 func (m Model) mediaLoadRange() (start, end int) {
 	if len(m.posts) == 0 {
@@ -237,14 +267,161 @@ func (m Model) mediaLine(postID string, _ bool) string {
 		return ""
 	}
 	if m.fetcher == nil {
 		return ""
 	}
-	// Loading label only for on-screen Posts, not prefetch-only.
+	if m.visibleMediaLoading(postID) {
+		return metaStyle.Render(loadingImageLabel)
+	}
+	return ""
+}
+
+func (m Model) visibleMediaLoading(postID string) bool {
+	if m.fetcher == nil {
+		return false
+	}
+	am, ok := m.media[postID]
+	if ok && (am.ready || am.err != nil) {
+		return false
+	}
 	start, end := m.visibleRange()
 	for i := start; i < end; i++ {
 		if m.posts[i].ID == postID {
-			return metaStyle.Render(loadingImageLabel)
+			return true
 		}
 	}
-	return ""
+	return false
+}
+
+func (m Model) mediaThumbBlock(postID string, cols, rows int) string {
+	am, ok := m.media[postID]
+	if ok && am.ready && am.placeholders != "" {
+		return am.placeholders
+	}
+	var label string
+	if ok && am.err != nil {
+		label = metaStyle.Render("[image failed]")
+	} else if m.visibleMediaLoading(postID) {
+		label = metaStyle.Render(loadingImageLabel)
+	}
+	return reserveThumbBox(label, cols, rows)
+}
+
+func reserveThumbBox(label string, cols, rows int) string {
+	lines := make([]string, rows)
+	for i := range lines {
+		if i == 0 && label != "" {
+			lines[i] = padCellWidth(label, cols)
+		} else {
+			lines[i] = strings.Repeat(" ", cols)
+		}
+	}
+	return strings.Join(lines, "\n")
+}
+
+func padCellWidth(s string, width int) string {
+	w := lipgloss.Width(s)
+	if w >= width {
+		return s
+	}
+	return s + strings.Repeat(" ", width-w)
+}
+
+func mediaExtraHint(urls []string) string {
+	n := len(urls)
+	if n <= 1 {
+		return ""
+	}
+	return fmt.Sprintf("+%d", n-1)
+}
+
+func overlayThumbHint(thumbBlock, hint string, cols int) string {
+	if hint == "" {
+		return thumbBlock
+	}
+	styled := metaStyle.Render(hint)
+	lines := strings.Split(thumbBlock, "\n")
+	if len(lines) == 0 {
+		return thumbBlock
+	}
+	last := len(lines) - 1
+	hintW := lipgloss.Width(styled)
+	if hintW >= cols {
+		lines[last] = styled
+		return strings.Join(lines, "\n")
+	}
+	existing := lines[last]
+	existingW := lipgloss.Width(existing)
+	if existingW+hintW <= cols {
+		lines[last] = existing + strings.Repeat(" ", cols-existingW-hintW) + styled
+	} else {
+		plain := lipgloss.NewStyle().Render(existing)
+		if lipgloss.Width(plain)+hintW <= cols {
+			lines[last] = padCellWidth(plain, cols-hintW) + styled
+		} else {
+			lines[last] = padCellWidth("", cols-hintW) + styled
+		}
+	}
+	return strings.Join(lines, "\n")
+}
+
+func joinSideBySide(thumbBlock, bodyBlock string, thumbCols int) string {
+	thumbLines := strings.Split(thumbBlock, "\n")
+	bodyLines := strings.Split(bodyBlock, "\n")
+	rows := max(len(thumbLines), len(bodyLines))
+	out := make([]string, rows)
+	for i := 0; i < rows; i++ {
+		thumbLine := ""
+		if i < len(thumbLines) {
+			thumbLine = thumbLines[i]
+		}
+		bodyLine := ""
+		if i < len(bodyLines) {
+			bodyLine = bodyLines[i]
+		}
+		out[i] = padCellWidth(thumbLine, thumbCols) + " " + bodyLine
+	}
+	return strings.Join(out, "\n")
+}
+
+func (m Model) timelineMediaCard(thumbBlock, text string, thumbCols, thumbRows int) string {
+	narrowW := m.timelineBodyWidth(thumbCols)
+	narrowRendered := textStyle.Width(narrowW).Render(text)
+	narrowLines := strings.Split(narrowRendered, "\n")
+
+	var besideLines []string
+	var underLines []string
+	if len(narrowLines) <= thumbRows {
+		besideLines = narrowLines
+	} else {
+		besideLines = narrowLines[:thumbRows]
+		overflow := strings.Join(narrowLines[thumbRows:], " ")
+		fullW := m.width
+		if fullW <= 0 {
+			fullW = 80
+		}
+		underRendered := textStyle.Width(fullW).Render(overflow)
+		underLines = strings.Split(underRendered, "\n")
+	}
+
+	card := joinSideBySide(thumbBlock, strings.Join(besideLines, "\n"), thumbCols)
+	if len(underLines) > 0 {
+		card += "\n" + strings.Join(underLines, "\n")
+	}
+	return card
+}
+
+func (m Model) timelineMediaCardLineCount(text string, thumbCols, thumbRows int) int {
+	narrowW := m.timelineBodyWidth(thumbCols)
+	narrowRendered := textStyle.Width(narrowW).Render(text)
+	narrowLines := strings.Split(narrowRendered, "\n")
+	if len(narrowLines) <= thumbRows {
+		return max(thumbRows, len(narrowLines))
+	}
+	overflow := strings.Join(narrowLines[thumbRows:], " ")
+	fullW := m.width
+	if fullW <= 0 {
+		fullW = 80
+	}
+	underRendered := textStyle.Width(fullW).Render(overflow)
+	return thumbRows + lipgloss.Height(underRendered)
 }
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 475f54d..2eacb5f 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -426,10 +426,17 @@ func (m Model) visibleRange() (start, end int) {
 func (m Model) estimatePostLines(index int) int {
 	if index < 0 || index >= len(m.posts) {
 		return 0
 	}
 	post := m.posts[index]
+
+	if m.mode == modeTimeline && m.timelineWide() && len(post.MediaURLs) > 0 {
+		thumbCols, thumbRows := m.timelineThumbCells()
+		cardLines := m.timelineMediaCardLineCount(post.Text, thumbCols, thumbRows)
+		return 1 + cardLines + 1 + 1
+	}
+
 	// header + wrapped body + engagement + blank gap
 	lines := 1 + lipgloss.Height(m.postBody(post.Text)) + 1 + 1
 	if len(post.MediaURLs) > 0 {
 		_, rows := m.mediaCells()
 		lines += rows
@@ -526,12 +533,29 @@ func (m Model) postView(post domain.Post, focused bool) string {
 	if post.Liked {
 		likeLabel = "Liked"
 	}
 	engagement := meta.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
 
+	hasMedia := len(post.MediaURLs) > 0
+	if m.mode == modeTimeline && m.timelineWide() && hasMedia {
+		thumbCols, thumbRows := m.timelineThumbCells()
+		thumb := m.mediaThumbBlock(post.ID, thumbCols, thumbRows)
+		if hint := mediaExtraHint(post.MediaURLs); hint != "" {
+			thumb = overlayThumbHint(thumb, hint, thumbCols)
+		}
+		card := m.timelineMediaCard(thumb, post.Text, thumbCols, thumbRows)
+		return header + "\n" + indentLines("  ", card) + "\n  " + engagement
+	}
+
 	view := header + "\n" + m.postBody(post.Text)
 	if line := m.mediaLine(post.ID, focused); line != "" {
+		if m.mode == modeTimeline {
+			if hint := mediaExtraHint(post.MediaURLs); hint != "" {
+				cols, _ := m.mediaCells()
+				line = overlayThumbHint(line, hint, cols)
+			}
+		}
 		view += "\n" + indentLines("  ", line)
 	}
 	view += "\n  " + engagement
 	return view
 }
