# Review Task 05
BASE bdccb248ee5dd2d866f24667151c8acdaff28590
HEAD 1556c5def2aca703b3396a5217ab86775a1b3b04
1556c5d feat(ui): mark reply photos and document Detail replies
 CONTEXT.md                                    |  4 +-
 docs/adr/0015-detail-replies-thread-reader.md |  9 ++++
 internal/ui/detail_test.go                    | 63 +++++++++++++++++++++++++++
 internal/ui/model.go                          | 20 ++++++++-
 4 files changed, 93 insertions(+), 3 deletions(-)
diff --git a/CONTEXT.md b/CONTEXT.md
index 3af63c0..8203435 100644
--- a/CONTEXT.md
+++ b/CONTEXT.md
@@ -30,14 +30,14 @@ _Avoid_: Favorite (except when quoting X’s API), heart, engagement (broader th
 
 **Focus**:
 The single Post currently selected in the Timeline for keyboard actions (e.g. Like) and stronger visual highlight.
 _Avoid_: Cursor, selection (ok informally), active tweet
 
 **Detail**:
-A single-Post view entered from the Timeline. Shows that Post’s Media carousel (cycle images). Replies are deferred.
-_Avoid_: Thread (implies replies), modal, expand
+A single-Post view entered from the Timeline. Shows that Post’s Media carousel (cycle images) and a flat list of replies underneath (text-only; photo-count marker when a reply has Media).
+_Avoid_: Thread (as the domain noun), modal, expand
 
 **Media**:
 An image attached to a Post. Crisp inline Media uses Kitty unicode placeholders in the Reader grid for every visible Timeline Post that has a photo (first image); Detail can cycle that Post’s images.
 _Avoid_: Attachment, photo, graphic (except when quoting protocols)
 
 **Session store**:
diff --git a/docs/adr/0015-detail-replies-thread-reader.md b/docs/adr/0015-detail-replies-thread-reader.md
new file mode 100644
index 0000000..02f6460
--- /dev/null
+++ b/docs/adr/0015-detail-replies-thread-reader.md
@@ -0,0 +1,9 @@
+# Detail shows flat replies under the Focused Post
+
+Detail is a thread reader: original Post + Media carousel, then a flat replies list loaded asynchronously. Reply rows are text-only (compact photo-count marker when MediaURLs exist); Kitty images stay on the original Post only. Focus/actions stay on the original Post.
+
+Supersedes ADR 0012’s “replies remain deferred” for Detail. Keeps 0012’s Media carousel decisions.
+
+**Status:** accepted
+
+**Considered Options:** replies deferred · Detail as thread reader (flat) · nested reply trees + Focus on replies
diff --git a/internal/ui/detail_test.go b/internal/ui/detail_test.go
index ff605b3..90ec44e 100644
--- a/internal/ui/detail_test.go
+++ b/internal/ui/detail_test.go
@@ -768,12 +768,75 @@ func TestDetailHelpListsLoadMore(t *testing.T) {
 	help := model.helpText()
 	if !strings.Contains(help, "m      load more replies") {
 		t.Fatalf("Detail help should list m for load more:\n%s", help)
 	}
 }
 
+func TestDetailReplyPhotoMarkerNoKitty(t *testing.T) {
+	replies := &fakeRepliesLoader{posts: []domain.Post{
+		{
+			ID: "r1", DisplayName: "TextOnly", Handle: "@text",
+			RelativeTime: "3m", Text: "no media reply",
+		},
+		{
+			ID: "r2", DisplayName: "OneShot", Handle: "@one",
+			RelativeTime: "2m", Text: "single photo reply",
+			MediaURLs: []string{"https://example.com/a.jpg"},
+		},
+		{
+			ID: "r3", DisplayName: "Album", Handle: "@album",
+			RelativeTime: "1m", Text: "multi photo reply",
+			MediaURLs: []string{
+				"https://example.com/1.jpg",
+				"https://example.com/2.jpg",
+				"https://example.com/3.jpg",
+			},
+		},
+	}}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", DisplayName: "Focal", Handle: "@focal",
+		Text: "original", MediaURLs: []string{"https://example.com/focal.jpg"},
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	if cmd == nil {
+		t.Fatal("expected replies load command on Enter")
+	}
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+	view := model.View()
+
+	if !strings.Contains(view, "1 photo") {
+		t.Fatalf("reply with one MediaURL should show photo marker:\n%s", view)
+	}
+	if !strings.Contains(view, "3 photos") {
+		t.Fatalf("reply with three MediaURLs should show count marker:\n%s", view)
+	}
+	textOnlyPos := strings.Index(view, "no media reply")
+	onePos := strings.Index(view, "single photo reply")
+	multiPos := strings.Index(view, "multi photo reply")
+	marker1 := strings.Index(view, "1 photo")
+	marker3 := strings.Index(view, "3 photos")
+	if textOnlyPos < 0 || onePos < 0 || multiPos < 0 || marker1 < 0 || marker3 < 0 {
+		t.Fatalf("missing reply layout pieces:\n%s", view)
+	}
+	if !(textOnlyPos < onePos && onePos < marker1 && marker1 < multiPos && multiPos < marker3) {
+		t.Fatalf("want text-only reply before single marker before multi marker:\n%s", view)
+	}
+	// Text-only reply must not get a photo marker between its body and the next reply.
+	between := view[textOnlyPos:onePos]
+	if strings.Contains(between, "photo") {
+		t.Fatalf("text-only reply must not show photo marker:\n%s", between)
+	}
+	if strings.Contains(view, "U+") || strings.Contains(view, "\x1b_G") {
+		t.Fatalf("reply rows must not render Kitty Media:\n%s", view)
+	}
+}
+
 // execCmd runs a Cmd, expanding BatchMsg until a concrete Msg is returned.
 func execCmd(cmd tea.Cmd) tea.Msg {
 	if cmd == nil {
 		return nil
 	}
 	msg := cmd()
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 1ebfa6e..8f904a9 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -587,13 +587,31 @@ func (m Model) replyRowView(post domain.Post) string {
 	)
 	likeLabel := "Like"
 	if post.Liked {
 		likeLabel = "Liked"
 	}
 	engagement := metaStyle.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
-	return header + "\n" + m.postBody(post.Text) + "\n  " + engagement
+	view := header + "\n" + m.postBody(post.Text)
+	if marker := replyPhotoMarker(post.MediaURLs); marker != "" {
+		view += "\n  " + metaStyle.Render(marker)
+	}
+	view += "\n  " + engagement
+	return view
+}
+
+// replyPhotoMarker is a compact text-only hint when a reply has Media.
+// Detail never renders Kitty placeholders for reply rows.
+func replyPhotoMarker(urls []string) string {
+	n := len(urls)
+	if n == 0 {
+		return ""
+	}
+	if n == 1 {
+		return "1 photo"
+	}
+	return fmt.Sprintf("%d photos", n)
 }
 
 // visibleRange returns the inclusive-exclusive Post slice for the current page.
 // Packs Posts around Focus until the terminal height is filled.
 func (m Model) visibleRange() (start, end int) {
 	n := len(m.posts)
