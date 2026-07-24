# Review package Task 01
BASE: f6ec19b13353d21dceff10a2d7243848e32951fd
HEAD: 993b140db0f6a26e2ef406221b64fe8d18765de4

## Commits
993b140 feat(ui): wide Timeline side-by-side media card

## Stat
 internal/ui/layout_media_test.go | 113 +++++++++++++++++++++++++++++++++++++--
 internal/ui/media_render.go      | 108 ++++++++++++++++++++++++++++++++++---
 internal/ui/model.go             |  16 ++++++
 3 files changed, 228 insertions(+), 9 deletions(-)

## Diff
diff --git a/internal/ui/layout_media_test.go b/internal/ui/layout_media_test.go
index 489a0cc..6798e9e 100644
--- a/internal/ui/layout_media_test.go
+++ b/internal/ui/layout_media_test.go
@@ -52,30 +52,137 @@ func TestTimelinePageKeepsNeighborsWhenFocusHasMedia(t *testing.T) {
 	if end-start < 3 {
 		t.Fatalf("visible range %d:%d too small with Focus Media", start, end)
 	}
 
 	view := model.View()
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
+func TestDetailMediaPostStaysStacked(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}})
+	model.width = 80
+	model.mode = modeDetail
 	model.media = map[string]activeMedia{
 		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
 	}
 	view := model.postView(model.posts[0], true)
 	textAt := strings.Index(view, "hello")
 	mediaAt := strings.Index(view, "MEDIA")
-	likeAt := strings.Index(view, "Like 3")
+	likeAt := strings.Index(view, "Like")
 	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
 		t.Fatalf("missing pieces:\n%s", view)
 	}
 	if !(textAt < mediaAt && mediaAt < likeAt) {
-		t.Fatalf("want text → media → engagement, got order in:\n%s", view)
+		t.Fatalf("Detail should stay stacked text → media → engagement:\n%s", view)
 	}
 }
diff --git a/internal/ui/media_render.go b/internal/ui/media_render.go
index 727e2a9..1fccd95 100644
--- a/internal/ui/media_render.go
+++ b/internal/ui/media_render.go
@@ -1,21 +1,29 @@
 package ui
 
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
 	postID       string
 	index        int
 	url          string
 	placeholders string
 	transmit     string
@@ -54,23 +62,45 @@ func defaultSeedKitty(transmit, placement string) tea.Cmd {
 func (m Model) mediaCells() (cols, rows int) {
 	w := m.width
 	if w <= 0 {
 		w = 80
 	}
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
 		return 0, 0
 	}
 	start, end = m.visibleRange()
 	start = max(0, start-mediaPrefetch)
 	end = min(len(m.posts), end+mediaPrefetch)
@@ -232,19 +262,85 @@ func (m Model) mediaLine(postID string, _ bool) string {
 	am, ok := m.media[postID]
 	if ok && am.ready && am.placeholders != "" {
 		return am.placeholders
 	}
 	if ok && am.err != nil {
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
 }
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 475f54d..dc535bb 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -421,20 +421,27 @@ func (m Model) visibleRange() (start, end int) {
 		}
 	}
 	return start, end
 }
 
 func (m Model) estimatePostLines(index int) int {
 	if index < 0 || index >= len(m.posts) {
 		return 0
 	}
 	post := m.posts[index]
+
+	if m.mode == modeTimeline && m.timelineWide() && len(post.MediaURLs) > 0 {
+		thumbCols, thumbRows := m.timelineThumbCells()
+		bodyLines := lipgloss.Height(textStyle.Width(m.timelineBodyWidth(thumbCols)).Render(post.Text))
+		return 1 + max(thumbRows, bodyLines) + 1 + 1
+	}
+
 	// header + wrapped body + engagement + blank gap
 	lines := 1 + lipgloss.Height(m.postBody(post.Text)) + 1 + 1
 	if len(post.MediaURLs) > 0 {
 		_, rows := m.mediaCells()
 		lines += rows
 	}
 	return lines
 }
 
 type timelineLoadedMsg struct {
@@ -521,20 +528,29 @@ func (m Model) postView(post domain.Post, focused bool) string {
 		meta = focusedMetaStyle
 	}
 
 	header := fmt.Sprintf("%s %s  %s  %s", caret, name, handleStyle.Render(post.Handle), meta.Render(post.RelativeTime))
 	likeLabel := "Like"
 	if post.Liked {
 		likeLabel = "Liked"
 	}
 	engagement := meta.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
 
+	hasMedia := len(post.MediaURLs) > 0
+	if m.mode == modeTimeline && m.timelineWide() && hasMedia {
+		thumbCols, thumbRows := m.timelineThumbCells()
+		thumb := m.mediaThumbBlock(post.ID, thumbCols, thumbRows)
+		body := textStyle.Width(m.timelineBodyWidth(thumbCols)).Render(post.Text)
+		card := joinSideBySide(thumb, body, thumbCols)
+		return header + "\n" + indentLines("  ", card) + "\n  " + engagement
+	}
+
 	view := header + "\n" + m.postBody(post.Text)
 	if line := m.mediaLine(post.ID, focused); line != "" {
 		view += "\n" + indentLines("  ", line)
 	}
 	view += "\n  " + engagement
 	return view
 }
 
 func (m Model) postBody(text string) string {
 	width := m.width
