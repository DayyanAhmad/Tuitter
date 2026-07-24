# Review package Task 02
BASE: 993b140db0f6a26e2ef406221b64fe8d18765de4
HEAD: a695a8de148323c4968a9563c70e6c2712c03b36

## Commits
a695a8d feat(ui): long media post body wraps under thumb

## Stat
 internal/ui/layout_media_test.go | 78 ++++++++++++++++++++++++++++++++++++++++
 internal/ui/media_render.go      | 43 ++++++++++++++++++++++
 internal/ui/model.go             |  7 ++--
 3 files changed, 124 insertions(+), 4 deletions(-)

## Diff
diff --git a/internal/ui/layout_media_test.go b/internal/ui/layout_media_test.go
index 6798e9e..1ff6ea4 100644
--- a/internal/ui/layout_media_test.go
+++ b/internal/ui/layout_media_test.go
@@ -158,20 +158,98 @@ func TestLoadingMediaReservesThumbBoxHeight(t *testing.T) {
 			engIdx = i
 			break
 		}
 	}
 	cardRows := engIdx - 1
 	if cardRows < 8 {
 		t.Fatalf("loading should reserve thumb box (>=8 rows), got %d card rows:\n%s", cardRows, view)
 	}
 }
 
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
+		"g": {postID: "g", ready: true, placeholders: "IMG"},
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
index 1fccd95..4ed8c9b 100644
--- a/internal/ui/media_render.go
+++ b/internal/ui/media_render.go
@@ -337,10 +337,53 @@ func joinSideBySide(thumbBlock, bodyBlock string, thumbCols int) string {
 			thumbLine = thumbLines[i]
 		}
 		bodyLine := ""
 		if i < len(bodyLines) {
 			bodyLine = bodyLines[i]
 		}
 		out[i] = padCellWidth(thumbLine, thumbCols) + " " + bodyLine
 	}
 	return strings.Join(out, "\n")
 }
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
+}
diff --git a/internal/ui/model.go b/internal/ui/model.go
index dc535bb..8d08d56 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -424,22 +424,22 @@ func (m Model) visibleRange() (start, end int) {
 }
 
 func (m Model) estimatePostLines(index int) int {
 	if index < 0 || index >= len(m.posts) {
 		return 0
 	}
 	post := m.posts[index]
 
 	if m.mode == modeTimeline && m.timelineWide() && len(post.MediaURLs) > 0 {
 		thumbCols, thumbRows := m.timelineThumbCells()
-		bodyLines := lipgloss.Height(textStyle.Width(m.timelineBodyWidth(thumbCols)).Render(post.Text))
-		return 1 + max(thumbRows, bodyLines) + 1 + 1
+		cardLines := m.timelineMediaCardLineCount(post.Text, thumbCols, thumbRows)
+		return 1 + cardLines + 1 + 1
 	}
 
 	// header + wrapped body + engagement + blank gap
 	lines := 1 + lipgloss.Height(m.postBody(post.Text)) + 1 + 1
 	if len(post.MediaURLs) > 0 {
 		_, rows := m.mediaCells()
 		lines += rows
 	}
 	return lines
 }
@@ -532,22 +532,21 @@ func (m Model) postView(post domain.Post, focused bool) string {
 	likeLabel := "Like"
 	if post.Liked {
 		likeLabel = "Liked"
 	}
 	engagement := meta.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
 
 	hasMedia := len(post.MediaURLs) > 0
 	if m.mode == modeTimeline && m.timelineWide() && hasMedia {
 		thumbCols, thumbRows := m.timelineThumbCells()
 		thumb := m.mediaThumbBlock(post.ID, thumbCols, thumbRows)
-		body := textStyle.Width(m.timelineBodyWidth(thumbCols)).Render(post.Text)
-		card := joinSideBySide(thumb, body, thumbCols)
+		card := m.timelineMediaCard(thumb, post.Text, thumbCols, thumbRows)
 		return header + "\n" + indentLines("  ", card) + "\n  " + engagement
 	}
 
 	view := header + "\n" + m.postBody(post.Text)
 	if line := m.mediaLine(post.ID, focused); line != "" {
 		view += "\n" + indentLines("  ", line)
 	}
 	view += "\n  " + engagement
 	return view
 }
