# Review package Task 03
BASE: d5131310feffa3102a72ebeba261a20cd06e24c6
HEAD: 2698da3544ef7943acf9bed99848a71a75ec9ee6

2698da3 feat(ui): show +N hint on multi-image Timeline cards

 internal/ui/layout_media_test.go | 52 ++++++++++++++++++++++++++++++++++++++++
 internal/ui/media_render.go      | 38 +++++++++++++++++++++++++++++
 internal/ui/model.go             |  9 +++++++
 3 files changed, 99 insertions(+)

diff --git a/internal/ui/layout_media_test.go b/internal/ui/layout_media_test.go
index b364808..e59b5f5 100644
--- a/internal/ui/layout_media_test.go
+++ b/internal/ui/layout_media_test.go
@@ -236,20 +236,72 @@ func TestVisibleRangeBudgetsWrapUnderLines(t *testing.T) {
 	if end-start < 3 {
 		t.Fatalf("visible range %d:%d too small; wrap-under height not budgeted", start, end)
 	}
 
 	view := model.View()
 	if !strings.Contains(view, "short-e") || !strings.Contains(view, "short-g") {
 		t.Fatalf("want neighbors around long Focus Media Post:\n%s", view)
 	}
 }
 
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
diff --git a/internal/ui/media_render.go b/internal/ui/media_render.go
index 4ed8c9b..d13bb8c 100644
--- a/internal/ui/media_render.go
+++ b/internal/ui/media_render.go
@@ -319,20 +319,58 @@ func reserveThumbBox(label string, cols, rows int) string {
 }
 
 func padCellWidth(s string, width int) string {
 	w := lipgloss.Width(s)
 	if w >= width {
 		return s
 	}
 	return s + strings.Repeat(" ", width-w)
 }
 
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
 func joinSideBySide(thumbBlock, bodyBlock string, thumbCols int) string {
 	thumbLines := strings.Split(thumbBlock, "\n")
 	bodyLines := strings.Split(bodyBlock, "\n")
 	rows := max(len(thumbLines), len(bodyLines))
 	out := make([]string, rows)
 	for i := 0; i < rows; i++ {
 		thumbLine := ""
 		if i < len(thumbLines) {
 			thumbLine = thumbLines[i]
 		}
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 8d08d56..2eacb5f 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -532,26 +532,35 @@ func (m Model) postView(post domain.Post, focused bool) string {
 	likeLabel := "Like"
 	if post.Liked {
 		likeLabel = "Liked"
 	}
 	engagement := meta.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
 
 	hasMedia := len(post.MediaURLs) > 0
 	if m.mode == modeTimeline && m.timelineWide() && hasMedia {
 		thumbCols, thumbRows := m.timelineThumbCells()
 		thumb := m.mediaThumbBlock(post.ID, thumbCols, thumbRows)
+		if hint := mediaExtraHint(post.MediaURLs); hint != "" {
+			thumb = overlayThumbHint(thumb, hint, thumbCols)
+		}
 		card := m.timelineMediaCard(thumb, post.Text, thumbCols, thumbRows)
 		return header + "\n" + indentLines("  ", card) + "\n  " + engagement
 	}
 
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
 
 func (m Model) postBody(text string) string {
 	width := m.width
 	if width <= 0 {
 		width = 80
