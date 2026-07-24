# Review package: 30143725a5ef0fd3368aa47c5e51c3a09517dbe3..HEAD

## Commits
5bc113e feat(ui): always stack Timeline Media text above thumb

## Files changed
 internal/ui/layout_media_test.go     | 139 +++++++++++++++++------------------
 internal/ui/media_render.go          |  97 +-----------------------
 internal/ui/model.go                 |  18 +----
 internal/ui/placeholder_diag_test.go |  12 +--
 4 files changed, 77 insertions(+), 189 deletions(-)

## Diff
diff --git a/internal/ui/layout_media_test.go b/internal/ui/layout_media_test.go
index 6eb038e..7e0d84a 100644
--- a/internal/ui/layout_media_test.go
+++ b/internal/ui/layout_media_test.go
@@ -55,62 +55,53 @@ func TestTimelinePageKeepsNeighborsWhenFocusHasMedia(t *testing.T) {
 	if end-start < 3 {
 		t.Fatalf("visible range %d:%d too small with Focus Media", start, end)
 	}
 
 	view := model.View()
 	if !strings.Contains(view, "body-e") || !strings.Contains(view, "body-g") {
 		t.Fatalf("want neighbors around Focus Media Post:\n%s", view)
 	}
 }
 
-func TestWideTimelineMediaPostSideBySideLayout(t *testing.T) {
+func TestWideTimelineMediaPostStackedLayout(t *testing.T) {
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
 		MediaURLs: []string{"https://example.com/1.jpg"},
 		LikeCount: 3, ReplyCount: 1,
 	}})
 	model.width = 80
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
 	view := model.postView(model.posts[0], true)
 	lines := strings.Split(view, "\n")
 	if len(lines) < 3 {
 		t.Fatalf("view too short:\n%s", view)
 	}
 	if !strings.Contains(lines[0], "A") || !strings.Contains(lines[0], "@a") {
 		t.Fatalf("header should be first full-width line:\n%s", view)
 	}
 
-	engIdx := -1
-	for i, line := range lines {
-		if strings.Contains(line, "Like 3") {
-			engIdx = i
-			break
-		}
+	textAt := strings.Index(view, "hello")
+	mediaAt := strings.Index(view, "MEDIA")
+	likeAt := strings.Index(view, "Like 3")
+	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
+		t.Fatalf("missing pieces:\n%s", view)
 	}
-	if engIdx < 0 {
-		t.Fatalf("missing engagement:\n%s", view)
+	if !(textAt < mediaAt && mediaAt < likeAt) {
+		t.Fatalf("wide Timeline should stack text → media → engagement:\n%s", view)
 	}
-
-	sideBySide := false
-	for _, line := range lines[1:engIdx] {
+	for _, line := range lines {
 		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
-			sideBySide = true
-		}
-		if strings.Contains(line, "MEDIA") && !strings.Contains(line, "hello") {
-			t.Fatalf("thumb should not sit alone between body and engagement:\n%s", view)
+			t.Fatalf("wide Timeline must not side-by-side body and thumb:\n%s", view)
 		}
 	}
-	if !sideBySide {
-		t.Fatalf("want thumb beside body on wide Timeline:\n%s", view)
-	}
 }
 
 func TestWideTimelineTextOnlyPostStaysStacked(t *testing.T) {
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: "plain text",
 		LikeCount: 1, ReplyCount: 0,
 	}})
 	model.width = 80
 	view := model.postView(model.posts[0], false)
 	lines := strings.Split(view, "\n")
@@ -161,68 +152,75 @@ func TestLoadingMediaReservesThumbBoxHeight(t *testing.T) {
 			engIdx = i
 			break
 		}
 	}
 	cardRows := engIdx - 1
 	if cardRows < 8 {
 		t.Fatalf("loading should reserve thumb box (>=8 rows), got %d card rows:\n%s", cardRows, view)
 	}
 }
 
-func TestWideTimelineLongBodyWrapsUnderThumb(t *testing.T) {
+func TestWideTimelineLongBodyStaysAboveThumb(t *testing.T) {
 	long := strings.Repeat("wrapword ", 120)
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: long,
 		MediaURLs: []string{"https://example.com/1.jpg"},
 		LikeCount: 2, ReplyCount: 1,
 	}})
 	model.width = 80
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
 	view := model.postView(model.posts[0], true)
 	lines := strings.Split(view, "\n")
 
+	mediaIdx := -1
 	engIdx := -1
 	for i, line := range lines {
+		if mediaIdx < 0 && strings.Contains(line, "MEDIA") {
+			mediaIdx = i
+		}
 		if strings.Contains(line, "Like 2") {
 			engIdx = i
 			break
 		}
 	}
-	if engIdx < 0 {
-		t.Fatalf("missing engagement:\n%s", view)
+	if mediaIdx < 0 || engIdx < 0 {
+		t.Fatalf("missing media or engagement:\n%s", view)
+	}
+	if mediaIdx >= engIdx {
+		t.Fatalf("thumb should sit above engagement:\n%s", view)
 	}
 
-	sideBySide := 0
-	underThumb := 0
+	bodyRows := 0
 	gutter := 2 + timelineThumbMaxCols + 1
-	for _, line := range lines[1:engIdx] {
+	for _, line := range lines[1:mediaIdx] {
 		idx := strings.Index(line, "wrapword")
 		if idx < 0 {
 			continue
 		}
+		bodyRows++
 		if idx >= gutter {
-			sideBySide++
-		} else {
-			underThumb++
+			t.Fatalf("wide stacked body must not use side-by-side gutter:\n%s", view)
 		}
 	}
-	if sideBySide != timelineThumbMaxRows {
-		t.Fatalf("want %d side-by-side rows beside thumb, got %d:\n%s", timelineThumbMaxRows, sideBySide, view)
+	if bodyRows < 2 {
+		t.Fatalf("long body should wrap full-width above thumb, got %d body rows:\n%s", bodyRows, view)
 	}
-	if underThumb < 2 {
-		t.Fatalf("long body should continue full-width under thumb, got %d under rows:\n%s", underThumb, view)
+	for _, line := range lines[mediaIdx:engIdx] {
+		if strings.Contains(line, "wrapword") {
+			t.Fatalf("body must not continue under/beside thumb on stacked Timeline:\n%s", view)
+		}
 	}
 }
 
-func TestVisibleRangeBudgetsWrapUnderLines(t *testing.T) {
+func TestVisibleRangeBudgetsStackedMediaLines(t *testing.T) {
 	long := strings.Repeat("packword ", 120)
 	posts := make([]domain.Post, 10)
 	for i := range posts {
 		posts[i] = domain.Post{
 			ID:   string(rune('a' + i)),
 			Text: "short-" + string(rune('a'+i)),
 		}
 	}
 	posts[5].Text = long
 	posts[5].MediaURLs = []string{"https://example.com/1.jpg"}
@@ -230,21 +228,21 @@ func TestVisibleRangeBudgetsWrapUnderLines(t *testing.T) {
 	model := NewModel(posts)
 	model.focus = 5
 	model.height = 40
 	model.width = 80
 	model.media = map[string]activeMedia{
 		"f": {postID: "f", ready: true, placeholders: "IMG"},
 	}
 
 	start, end := model.visibleRange()
 	if end-start < 3 {
-		t.Fatalf("visible range %d:%d too small; wrap-under height not budgeted", start, end)
+		t.Fatalf("visible range %d:%d too small; stacked media height not budgeted", start, end)
 	}
 
 	view := model.View()
 	if !strings.Contains(view, "short-e") || !strings.Contains(view, "short-g") {
 		t.Fatalf("want neighbors around long Focus Media Post:\n%s", view)
 	}
 }
 
 func TestWideTimelineSingleImageNoExtraHint(t *testing.T) {
 	model := NewModel([]domain.Post{{
@@ -319,81 +317,82 @@ func TestNarrowTimelineMediaPostStackedLayout(t *testing.T) {
 		t.Fatalf("narrow Timeline should stay stacked text → media → engagement:\n%s", view)
 	}
 	lines := strings.Split(view, "\n")
 	for _, line := range lines {
 		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
 			t.Fatalf("narrow Timeline must not side-by-side body and thumb:\n%s", view)
 		}
 	}
 }
 
-func TestTimelineMediaPostSideBySideAtThreshold(t *testing.T) {
+func TestTimelineMediaPostStackedAtFormerWideThreshold(t *testing.T) {
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
 		MediaURLs: []string{"https://example.com/1.jpg"},
 		LikeCount: 3, ReplyCount: 1,
 	}})
-	model.width = timelineWideMinWidth
+	model.width = 60
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
 	view := model.postView(model.posts[0], true)
-	sideBySide := false
+	textAt := strings.Index(view, "hello")
+	mediaAt := strings.Index(view, "MEDIA")
+	likeAt := strings.Index(view, "Like 3")
+	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
+		t.Fatalf("missing pieces:\n%s", view)
+	}
+	if !(textAt < mediaAt && mediaAt < likeAt) {
+		t.Fatalf("at 60 cols want stacked Timeline media card:\n%s", view)
+	}
 	for _, line := range strings.Split(view, "\n") {
 		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
-			sideBySide = true
+			t.Fatalf("at 60 cols must not side-by-side body and thumb:\n%s", view)
 		}
 	}
-	if !sideBySide {
-		t.Fatalf("at %d cols want side-by-side Timeline media card:\n%s", timelineWideMinWidth, view)
-	}
 }
 
-func TestTimelineMediaLayoutSwitchesOnResize(t *testing.T) {
+func TestTimelineMediaStaysStackedOnResize(t *testing.T) {
 	post := domain.Post{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
 		MediaURLs: []string{"https://example.com/1.jpg"},
 		LikeCount: 1, ReplyCount: 0,
 	}
 	model := NewModel([]domain.Post{post})
 	model.height = 40
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
 
-	model.width = 59
-	narrow := model.postView(post, true)
-	if strings.Contains(narrow, "MEDIA") && strings.Contains(narrow, "hello") &&
-		strings.Index(narrow, "hello") < strings.Index(narrow, "MEDIA") {
-		// stacked: hello before MEDIA on separate concerns — check no same-line pairing
-		for _, line := range strings.Split(narrow, "\n") {
+	assertStacked := func(t *testing.T, view, label string) {
+		t.Helper()
+		textAt := strings.Index(view, "hello")
+		mediaAt := strings.Index(view, "MEDIA")
+		if textAt < 0 || mediaAt < 0 || textAt >= mediaAt {
+			t.Fatalf("%s should stack text above thumb:\n%s", label, view)
+		}
+		for _, line := range strings.Split(view, "\n") {
 			if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
-				t.Fatalf("narrow view should be stacked:\n%s", narrow)
+				t.Fatalf("%s must not side-by-side body and thumb:\n%s", label, view)
 			}
 		}
 	}
 
+	model.width = 59
+	assertStacked(t, model.postView(post, true), "narrow view")
+
 	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
 	model = updated.(Model)
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
-	wide := model.postView(post, true)
-	sideBySide := false
-	for _, line := range strings.Split(wide, "\n") {
-		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
-			sideBySide = true
-		}
-	}
-	if !sideBySide {
-		t.Fatalf("wide view after resize should be side-by-side:\n%s", wide)
-	}
+	assertStacked(t, model.postView(post, true), "wide view after resize")
 }
 
 func TestNarrowTimelineLongBodyFullWidth(t *testing.T) {
 	long := strings.Repeat("narrowword ", 80)
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: long,
 		MediaURLs: []string{"https://example.com/1.jpg"},
 	}})
 	model.width = 59
 	model.media = map[string]activeMedia{
@@ -489,53 +488,51 @@ func TestNarrowTimelineFailedMediaReservesThumbBox(t *testing.T) {
 	}
 	if failIdx < 0 || engIdx < 0 {
 		t.Fatalf("missing failure label or engagement:\n%s", view)
 	}
 	mediaRows := engIdx - failIdx
 	if mediaRows < 8 {
 		t.Fatalf("narrow failed should reserve thumb box (>=8 rows), got %d:\n%s", mediaRows, view)
 	}
 }
 
-func TestWideTimelineWrapUnderRespectsIndent(t *testing.T) {
+func TestWideTimelineStackedBodyRespectsWidth(t *testing.T) {
 	long := strings.Repeat("underwrap ", 120)
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: long,
 		MediaURLs: []string{"https://example.com/1.jpg"},
 		LikeCount: 2, ReplyCount: 1,
 	}})
 	model.width = 80
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
 	view := model.postView(model.posts[0], true)
 	lines := strings.Split(view, "\n")
 
+	mediaIdx := -1
 	engIdx := -1
 	for i, line := range lines {
+		if mediaIdx < 0 && strings.Contains(line, "MEDIA") {
+			mediaIdx = i
+		}
 		if strings.Contains(line, "Like 2") {
 			engIdx = i
 			break
 		}
 	}
-	if engIdx < 0 {
-		t.Fatalf("missing engagement:\n%s", view)
+	if mediaIdx < 0 || engIdx < 0 {
+		t.Fatalf("missing media or engagement:\n%s", view)
 	}
-
-	gutter := 2 + timelineThumbMaxCols + 1
-	for _, line := range lines[1:engIdx] {
-		if strings.Contains(line, "underwrap") {
-			if idx := strings.Index(line, "underwrap"); idx < gutter {
-				if lipgloss.Width(line) > model.width {
-					t.Fatalf("wrap-under line exceeds terminal width (%d): %q (width %d)", model.width, line, lipgloss.Width(line))
-				}
-			}
+	for _, line := range lines[1:mediaIdx] {
+		if strings.Contains(line, "underwrap") && lipgloss.Width(line) > model.width {
+			t.Fatalf("stacked body line exceeds terminal width (%d): %q (width %d)", model.width, line, lipgloss.Width(line))
 		}
 	}
 }
 
 func TestDetailMediaPostStaysStacked(t *testing.T) {
 	model := NewModel([]domain.Post{{
 		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
 		MediaURLs: []string{"https://example.com/1.jpg"},
 	}})
 	model.width = 80
diff --git a/internal/ui/media_render.go b/internal/ui/media_render.go
index 1bf54a3..109fa8c 100644
--- a/internal/ui/media_render.go
+++ b/internal/ui/media_render.go
@@ -5,21 +5,20 @@ import (
 	"fmt"
 	"os"
 	"strings"
 
 	tea "github.com/charmbracelet/bubbletea"
 	"github.com/charmbracelet/lipgloss"
 	"github.com/local/xeeting/internal/kittyimg"
 )
 
 const (
-	timelineWideMinWidth = 60
 	timelineThumbMaxCols = 24
 	timelineThumbMaxRows = 8
 )
 
 // mediaPrefetch is how many Posts above/below the visible page to start
 // loading Media for, so scrolling feels seamless.
 const mediaPrefetch = 4
 
 type activeMedia struct {
 	postID       string
@@ -65,44 +64,24 @@ func (m Model) mediaCells() (cols, rows int) {
 		w = 80
 	}
 	if m.mode == modeDetail {
 		cols = min(56, max(28, w-4))
 		rows = min(22, max(12, cols*2/5))
 		return cols, rows
 	}
 	return m.timelineThumbCells()
 }
 
-func (m Model) timelineWide() bool {
-	w := m.width
-	if w <= 0 {
-		w = 80
-	}
-	return w >= timelineWideMinWidth
-}
-
 func (m Model) timelineThumbCells() (cols, rows int) {
 	return timelineThumbMaxCols, timelineThumbMaxRows
 }
 
-func (m Model) timelineBodyWidth(thumbCols int) int {
-	w := m.width
-	if w <= 0 {
-		w = 80
-	}
-	body := w - 2 - thumbCols - 1
-	if body < 1 {
-		body = 1
-	}
-	return body
-}
-
 // mediaLoadRange is the visible page expanded by mediaPrefetch Posts.
 func (m Model) mediaLoadRange() (start, end int) {
 	if len(m.posts) == 0 {
 		return 0, 0
 	}
 	start, end = m.visibleRange()
 	start = max(0, start-mediaPrefetch)
 	end = min(len(m.posts), end+mediaPrefetch)
 	return start, end
 }
@@ -357,94 +336,22 @@ func overlayThumbHint(thumbBlock, hint string, cols int) string {
 		plain := lipgloss.NewStyle().Render(existing)
 		if lipgloss.Width(plain)+hintW <= cols {
 			lines[last] = padCellWidth(plain, cols-hintW) + styled
 		} else {
 			lines[last] = padCellWidth("", cols-hintW) + styled
 		}
 	}
 	return strings.Join(lines, "\n")
 }
 
-func joinSideBySide(thumbBlock, bodyBlock string, thumbCols int) string {
-	thumbLines := strings.Split(thumbBlock, "\n")
-	bodyLines := strings.Split(bodyBlock, "\n")
-	rows := max(len(thumbLines), len(bodyLines))
-	out := make([]string, rows)
-	for i := 0; i < rows; i++ {
-		thumbLine := ""
-		if i < len(thumbLines) {
-			thumbLine = thumbLines[i]
-		}
-		bodyLine := ""
-		if i < len(bodyLines) {
-			bodyLine = bodyLines[i]
-		}
-		// Reset SGR after the thumb so body styles cannot affect later rows'
-		// Kitty image-id FG (placeholders are per-row colored, but be explicit).
-		out[i] = padCellWidth(thumbLine, thumbCols) + "\x1b[39m " + bodyLine
-	}
-	return strings.Join(out, "\n")
-}
-
-func (m Model) timelineMediaCard(thumbBlock, text string, thumbCols, thumbRows int) string {
-	narrowW := m.timelineBodyWidth(thumbCols)
-	narrowRendered := textStyle.Width(narrowW).Render(text)
-	narrowLines := strings.Split(narrowRendered, "\n")
-
-	var besideLines []string
-	var underLines []string
-	if len(narrowLines) <= thumbRows {
-		besideLines = narrowLines
-	} else {
-		besideLines = narrowLines[:thumbRows]
-		overflow := strings.Join(narrowLines[thumbRows:], " ")
-		fullW := m.width
-		if fullW <= 0 {
-			fullW = 80
-		}
-		underW := fullW - 2
-		if underW < 1 {
-			underW = 1
-		}
-		underRendered := textStyle.Width(underW).Render(overflow)
-		underLines = strings.Split(underRendered, "\n")
-	}
-
-	card := joinSideBySide(thumbBlock, strings.Join(besideLines, "\n"), thumbCols)
-	if len(underLines) > 0 {
-		card += "\n" + strings.Join(underLines, "\n")
-	}
-	return card
-}
-
-func (m Model) timelineMediaCardLineCount(text string, thumbCols, thumbRows int) int {
-	narrowW := m.timelineBodyWidth(thumbCols)
-	narrowRendered := textStyle.Width(narrowW).Render(text)
-	narrowLines := strings.Split(narrowRendered, "\n")
-	if len(narrowLines) <= thumbRows {
-		return max(thumbRows, len(narrowLines))
-	}
-	overflow := strings.Join(narrowLines[thumbRows:], " ")
-	fullW := m.width
-	if fullW <= 0 {
-		fullW = 80
-	}
-	underW := fullW - 2
-	if underW < 1 {
-		underW = 1
-	}
-	underRendered := textStyle.Width(underW).Render(overflow)
-	return thumbRows + lipgloss.Height(underRendered)
-}
-
-// stackedTimelineMediaBlock is the narrow Timeline fallback: body above, thumb below.
-// Loading and failed states reserve the same ~24×8 box as the wide side-by-side path.
+// stackedTimelineMediaBlock is the Timeline Media card: body above, thumb below.
+// Loading and failed states reserve the same ~24×8 box.
 func (m Model) stackedTimelineMediaBlock(postID string, cols, rows int) string {
 	am, ok := m.media[postID]
 	if ok && am.ready && am.placeholders != "" {
 		return am.placeholders
 	}
 	if ok && am.err != nil {
 		return m.mediaThumbBlock(postID, cols, rows)
 	}
 	if m.visibleMediaLoading(postID) {
 		return m.mediaThumbBlock(postID, cols, rows)
diff --git a/internal/ui/model.go b/internal/ui/model.go
index e9a5ed1..d69dcf2 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -673,26 +673,20 @@ func (m Model) visibleRange() (start, end int) {
 	}
 	return start, end
 }
 
 func (m Model) estimatePostLines(index int) int {
 	if index < 0 || index >= len(m.posts) {
 		return 0
 	}
 	post := m.posts[index]
 
-	if m.mode == modeTimeline && m.timelineWide() && len(post.MediaURLs) > 0 {
-		thumbCols, thumbRows := m.timelineThumbCells()
-		cardLines := m.timelineMediaCardLineCount(post.Text, thumbCols, thumbRows)
-		return 1 + cardLines + 1 + 1
-	}
-
 	// header + wrapped body + engagement + blank gap
 	lines := 1 + lipgloss.Height(m.postBody(post.Text)) + 1 + 1
 	if len(post.MediaURLs) > 0 {
 		_, rows := m.mediaCells()
 		lines += rows
 	}
 	return lines
 }
 
 type timelineLoadedMsg struct {
@@ -806,34 +800,24 @@ func (m Model) postView(post domain.Post, focused bool) string {
 	}
 
 	header := fmt.Sprintf("%s %s  %s  %s", caret, name, handleStyle.Render(post.Handle), meta.Render(post.RelativeTime))
 	likeLabel := "Like"
 	if post.Liked {
 		likeLabel = "Liked"
 	}
 	engagement := meta.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
 
 	hasMedia := len(post.MediaURLs) > 0
-	if m.mode == modeTimeline && m.timelineWide() && hasMedia {
-		thumbCols, thumbRows := m.timelineThumbCells()
-		thumb := m.mediaThumbBlock(post.ID, thumbCols, thumbRows)
-		if hint := mediaExtraHint(post.MediaURLs); hint != "" {
-			thumb = overlayThumbHint(thumb, hint, thumbCols)
-		}
-		card := m.timelineMediaCard(thumb, post.Text, thumbCols, thumbRows)
-		return header + "\n" + indentLines("  ", card) + "\n  " + engagement
-	}
-
 	view := header + "\n" + m.postBody(post.Text)
 	if hasMedia {
 		var block string
-		if m.mode == modeTimeline && !m.timelineWide() {
+		if m.mode == modeTimeline {
 			thumbCols, thumbRows := m.timelineThumbCells()
 			block = m.stackedTimelineMediaBlock(post.ID, thumbCols, thumbRows)
 		} else if line := m.mediaLine(post.ID, focused); line != "" {
 			block = line
 		}
 		if block != "" {
 			if m.mode == modeTimeline {
 				if hint := mediaExtraHint(post.MediaURLs); hint != "" {
 					cols, _ := m.mediaCells()
 					block = overlayThumbHint(block, hint, cols)
diff --git a/internal/ui/placeholder_diag_test.go b/internal/ui/placeholder_diag_test.go
index f7a176f..dbfee92 100644
--- a/internal/ui/placeholder_diag_test.go
+++ b/internal/ui/placeholder_diag_test.go
@@ -2,58 +2,58 @@ package ui
 
 import (
 	"os"
 	"strings"
 	"testing"
 
 	"github.com/local/xeeting/internal/domain"
 	"github.com/local/xeeting/internal/kittyimg"
 )
 
-// Regression: side-by-side body text used to sit on the same lines as Kitty
-// placeholders and wipe the image-id FG SGR, so only the first row painted
-// (thin horizontal sliver in Ghostty).
-func TestSideBySideKeepsImageIDColorOnEveryPlaceholderRow(t *testing.T) {
+// Regression: joining body text onto Kitty placeholder rows wiped the image-id
+// FG SGR, so only the first row painted (thin horizontal sliver in Ghostty).
+// Stacked Timeline must keep per-row FG intact on every placeholder line.
+func TestStackedTimelineKeepsImageIDColorOnEveryPlaceholderRow(t *testing.T) {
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
-		Text:      "Agree? side-by-side body must not kill Kitty rows",
+		Text:      "Agree? stacked body must not kill Kitty rows",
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
-			t.Fatalf("View placeholder row missing FG after side-by-side join:\n%s", line)
+			t.Fatalf("View placeholder row missing FG on stacked Timeline:\n%s", line)
 		}
 	}
 	if phRows != timelineThumbMaxRows {
 		t.Fatalf("placeholder rows = %d, want %d", phRows, timelineThumbMaxRows)
 	}
 }
