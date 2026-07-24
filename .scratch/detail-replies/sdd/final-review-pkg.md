# Final Detail replies review
BASE b8f141e
HEAD 1556c5def2aca703b3396a5217ab86775a1b3b04

1556c5d feat(ui): mark reply photos and document Detail replies
bdccb24 test(ui): assert load-more hint specifically
604472c feat(ui): load more Detail replies with m
e2f8476 fix(ui): align Detail scroll clamp with View chrome
e0bd307 feat(ui): scroll whole Detail page with j/k
8a2fbe8 fix(ui): hard-stop on stale Session expiry from replies fetch
ac4e508 feat(ui): handle empty, error, expiry, and stale Detail replies
66f2b70 test(ui): strengthen Detail first-page replies assertions
51ef493 feat: load first-page replies under Detail

 CONTEXT.md                                    |   4 +-
 docs/adr/0015-detail-replies-thread-reader.md |   9 +
 internal/app/app.go                           |  10 +-
 internal/ui/detail_test.go                    | 798 ++++++++++++++++++++++++++
 internal/ui/model.go                          | 349 +++++++++--
 internal/xclient/client.go                    | 152 ++++-
 internal/xclient/client_test.go               |  87 +++
 internal/xclient/testdata/tweet_detail.json   | 131 +++++
 8 files changed, 1488 insertions(+), 52 deletions(-)

diff --git a/CONTEXT.md b/CONTEXT.md
index 3af63c0..8203435 100644
--- a/CONTEXT.md
+++ b/CONTEXT.md
@@ -33,8 +33,8 @@ The single Post currently selected in the Timeline for keyboard actions (e.g. Li
 _Avoid_: Cursor, selection (ok informally), active tweet
 
 **Detail**:
-A single-Post view entered from the Timeline. Shows that Post’s Media carousel (cycle images). Replies are deferred.
-_Avoid_: Thread (implies replies), modal, expand
+A single-Post view entered from the Timeline. Shows that Post’s Media carousel (cycle images) and a flat list of replies underneath (text-only; photo-count marker when a reply has Media).
+_Avoid_: Thread (as the domain noun), modal, expand
 
 **Media**:
 An image attached to a Post. Crisp inline Media uses Kitty unicode placeholders in the Reader grid for every visible Timeline Post that has a photo (first image); Detail can cycle that Post’s images.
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
diff --git a/internal/app/app.go b/internal/app/app.go
index 120db58..bc22e8d 100644
--- a/internal/app/app.go
+++ b/internal/app/app.go
@@ -29,7 +29,7 @@ func Main(progName string) {
 			client:  xclient.New(nil, ""),
 			session: sess,
 		}
-		program := tea.NewProgram(ui.NewLiveModel(nil, loader, loader), tea.WithAltScreen())
+		program := tea.NewProgram(ui.NewLiveModel(nil, loader, loader).WithRepliesLoader(loader), tea.WithAltScreen())
 		model, err := program.Run()
 		fmt.Fprint(os.Stdout, "\x1b_Ga=d\x1b\\")
 		return model, err
@@ -137,3 +137,11 @@ func (l timelineLoader) LoadHomeTimeline(ctx context.Context) ([]domain.Post, er
 func (l timelineLoader) ToggleLike(ctx context.Context, postID string, liked bool) error {
 	return l.client.ToggleLike(ctx, l.session, postID, liked)
 }
+
+func (l timelineLoader) LoadReplies(ctx context.Context, postID, cursor string) ([]domain.Post, string, error) {
+	page, err := l.client.LoadTweetReplies(ctx, l.session, postID, cursor)
+	if err != nil {
+		return nil, "", err
+	}
+	return page.Posts, page.NextCursor, nil
+}
diff --git a/internal/ui/detail_test.go b/internal/ui/detail_test.go
index 30fc50c..90ec44e 100644
--- a/internal/ui/detail_test.go
+++ b/internal/ui/detail_test.go
@@ -1,11 +1,14 @@
 package ui
 
 import (
+	"context"
+	"errors"
 	"strings"
 	"testing"
 
 	tea "github.com/charmbracelet/bubbletea"
 	"github.com/local/xeeting/internal/domain"
+	"github.com/local/xeeting/internal/xclient"
 )
 
 func TestEnterOpensDetailEscReturnsToTimeline(t *testing.T) {
@@ -81,6 +84,266 @@ func TestDetailIgnoresJKFocusMove(t *testing.T) {
 	}
 }
 
+func TestDetailJKAndArrowsScrollWholePage(t *testing.T) {
+	replies := make([]domain.Post, 12)
+	for i := range replies {
+		replies[i] = domain.Post{
+			ID:   string(rune('a' + i)),
+			Text: "reply-marker-" + string(rune('A'+i)),
+		}
+	}
+	loader := &fakeRepliesLoader{posts: replies}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original-post-body", URL: "https://x.com/focal/status/1",
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
+	model.fetcher = nil
+	model.height = 16
+	model.width = 80
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+
+	view := model.View()
+	if !strings.Contains(view, "original-post-body") {
+		t.Fatalf("short Detail should show original Post:\n%s", view)
+	}
+	if !strings.Contains(view, "reply-marker-A") {
+		t.Fatalf("short Detail should show early reply:\n%s", view)
+	}
+	if strings.Contains(view, "reply-marker-L") {
+		t.Fatalf("short Detail must not show last reply before scroll:\n%s", view)
+	}
+
+	for i := 0; i < 40; i++ {
+		updated, _ = model.Update(key("j"))
+		model = updated.(Model)
+	}
+	view = model.View()
+	if model.focus != 0 {
+		t.Fatalf("j scroll must not move Focus: %d", model.focus)
+	}
+	if !strings.Contains(view, "reply-marker-L") {
+		t.Fatalf("after j scroll, want last reply visible:\n%s", view)
+	}
+	if strings.Contains(view, "original-post-body") {
+		t.Fatalf("after scrolling down, original Post should leave viewport:\n%s", view)
+	}
+
+	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
+	model = updated.(Model)
+	for i := 0; i < 40; i++ {
+		updated, _ = model.Update(key("k"))
+		model = updated.(Model)
+	}
+	view = model.View()
+	if !strings.Contains(view, "original-post-body") {
+		t.Fatalf("after k scroll, want original Post again:\n%s", view)
+	}
+	if model.focus != 0 {
+		t.Fatalf("k scroll must not move Focus: %d", model.focus)
+	}
+
+	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
+	model = updated.(Model)
+	if model.focus != 0 {
+		t.Fatalf("arrow scroll must not move Focus: %d", model.focus)
+	}
+}
+
+func TestDetailScrollWithErrorBannerReachesLastReply(t *testing.T) {
+	replies := make([]domain.Post, 12)
+	for i := range replies {
+		replies[i] = domain.Post{
+			ID:   string(rune('a' + i)),
+			Text: "reply-marker-" + string(rune('A'+i)),
+		}
+	}
+	loader := &fakeRepliesLoader{posts: replies}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original-post-body", URL: "https://x.com/focal/status/1",
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
+	model.fetcher = nil
+	model.height = 16
+	model.width = 80
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+
+	// Banner shrinks View avail; clamp must use the same math or last reply is unreachable.
+	model.likeErr = errors.New("like failed")
+
+	for i := 0; i < 80; i++ {
+		updated, _ = model.Update(key("j"))
+		model = updated.(Model)
+	}
+	view := model.View()
+	if !strings.Contains(view, "Could not update Like") {
+		t.Fatalf("want like error banner:\n%s", view)
+	}
+	if !strings.Contains(view, "reply-marker-L") {
+		t.Fatalf("with banner up, j scroll must still reach last reply:\n%s", view)
+	}
+}
+
+func TestDetailScrollKeepsActionsOnOriginalPost(t *testing.T) {
+	replies := make([]domain.Post, 10)
+	for i := range replies {
+		replies[i] = domain.Post{ID: "r" + string(rune('a'+i)), Text: "long-reply-" + strings.Repeat("x", 40)}
+	}
+	loader := &fakeRepliesLoader{posts: replies}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original", Liked: false, LikeCount: 1,
+		URL: "https://x.com/focal/status/9",
+		MediaURLs: []string{"https://a/1.jpg", "https://a/2.jpg"},
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
+	model.fetcher = nil
+	model.height = 14
+	model.width = 80
+	var opened, copied string
+	model.urlActions = urlActions{
+		open: func(u string) error { opened = u; return nil },
+		copy: func(u string) error { copied = u; return nil },
+	}
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+	for i := 0; i < 30; i++ {
+		updated, _ = model.Update(key("j"))
+		model = updated.(Model)
+	}
+
+	updated, likeCmd := model.Update(key("l"))
+	model = updated.(Model)
+	if !model.posts[0].Liked || model.posts[0].LikeCount != 2 {
+		t.Fatalf("Like after scroll must target original Post: %+v", model.posts[0])
+	}
+	if likeCmd == nil {
+		t.Fatal("expected like cmd")
+	}
+
+	updated, openCmd := model.Update(key("o"))
+	model = updated.(Model)
+	if openCmd == nil {
+		t.Fatal("expected open cmd")
+	}
+	updated, _ = model.Update(openCmd())
+	model = updated.(Model)
+	if opened != "https://x.com/focal/status/9" {
+		t.Fatalf("open after scroll = %q, want original Post URL", opened)
+	}
+
+	updated, copyCmd := model.Update(key("y"))
+	model = updated.(Model)
+	if copyCmd == nil {
+		t.Fatal("expected copy cmd")
+	}
+	updated, _ = model.Update(copyCmd())
+	model = updated.(Model)
+	if copied != "https://x.com/focal/status/9" {
+		t.Fatalf("copy after scroll = %q, want original Post URL", copied)
+	}
+
+	updated, _ = model.Update(key("n"))
+	model = updated.(Model)
+	if model.mediaIndex != 1 {
+		t.Fatalf("n after scroll = %d, want 1", model.mediaIndex)
+	}
+	updated, _ = model.Update(key("p"))
+	model = updated.(Model)
+	if model.mediaIndex != 0 {
+		t.Fatalf("p after scroll = %d, want 0", model.mediaIndex)
+	}
+
+	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
+	model = updated.(Model)
+	if model.mode != modeTimeline {
+		t.Fatalf("Esc after scroll = %v, want timeline", model.mode)
+	}
+	if model.detailScroll != 0 {
+		t.Fatalf("Esc should reset detailScroll, got %d", model.detailScroll)
+	}
+}
+
+func TestDetailHelpAndFooterReflectScroll(t *testing.T) {
+	model := NewModel([]domain.Post{{ID: "1", Text: "x", MediaURLs: []string{"https://a/1.jpg"}}})
+	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+
+	footer := model.footerText()
+	if !strings.Contains(footer, "j/k scroll") && !strings.Contains(footer, "scroll") {
+		t.Fatalf("Detail footer should mention scroll:\n%s", footer)
+	}
+
+	updated, _ = model.Update(key("?"))
+	model = updated.(Model)
+	help := model.helpText()
+	if !strings.Contains(help, "scroll") {
+		t.Fatalf("Detail help should mention scroll:\n%s", help)
+	}
+	if !strings.Contains(strings.ToLower(help), "j") || !strings.Contains(strings.ToLower(help), "k") {
+		t.Fatalf("Detail help should list j/k scroll:\n%s", help)
+	}
+}
+
+func TestDetailScrollPreservesKittyPlaceholderFG(t *testing.T) {
+	fg := "\x1b[38;2;0;0;7m"
+	var ph strings.Builder
+	for i := 0; i < 4; i++ {
+		if i > 0 {
+			ph.WriteByte('\n')
+		}
+		ph.WriteString(fg)
+		ph.WriteString("\U0010EEEE-ROW")
+		ph.WriteString(string(rune('0' + i)))
+		ph.WriteString("\x1b[39m")
+	}
+	replies := make([]domain.Post, 8)
+	for i := range replies {
+		replies[i] = domain.Post{ID: "r" + string(rune('a'+i)), Text: "tail-reply-" + string(rune('A'+i))}
+	}
+	loader := &fakeRepliesLoader{posts: replies}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "with-media",
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
+	model.fetcher = nil
+	model.height = 18
+	model.width = 80
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+	model.media = map[string]activeMedia{
+		"focal": {postID: "focal", ready: true, placeholders: ph.String()},
+	}
+
+	// Scroll a little so content windows, but Media rows may still be partially visible.
+	updated, _ = model.Update(key("j"))
+	model = updated.(Model)
+	updated, _ = model.Update(key("j"))
+	model = updated.(Model)
+
+	view := model.View()
+	for _, line := range strings.Split(view, "\n") {
+		if !strings.Contains(line, "\U0010EEEE") {
+			continue
+		}
+		if !strings.Contains(line, fg) {
+			t.Fatalf("scrolled Detail placeholder row missing per-line FG:\n%s", line)
+		}
+		if !strings.Contains(line, "\x1b[39m") {
+			t.Fatalf("scrolled Detail placeholder row missing FG reset:\n%s", line)
+		}
+	}
+}
+
 func TestDetailLStillLikes(t *testing.T) {
 	model := NewLiveModel([]domain.Post{{
 		ID: "post-1", Text: "x", Liked: false, LikeCount: 1,
@@ -103,3 +366,538 @@ func TestDetailLStillLikes(t *testing.T) {
 		t.Fatal("like should remain after successful toggle")
 	}
 }
+
+func TestEnterShowsPostThenLoadingThenReplies(t *testing.T) {
+	replies := &fakeRepliesLoader{posts: []domain.Post{
+		{
+			ID: "r1", DisplayName: "Reply Author", Handle: "@reply",
+			RelativeTime: "2m", Text: "first reply body", LikeCount: 3, ReplyCount: 1,
+		},
+		{
+			ID: "r2", DisplayName: "Other", Handle: "@other",
+			RelativeTime: "1m", Text: "second reply body", LikeCount: 0, ReplyCount: 0,
+			MediaURLs: []string{"https://example.com/photo.jpg"},
+		},
+	}}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", DisplayName: "Focal", Handle: "@focal",
+		RelativeTime: "1h", Text: "original post body", LikeCount: 10, ReplyCount: 2,
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	// Avoid real media HTTP and Kitty clear in this replies-focused test.
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	if model.mode != modeDetail {
+		t.Fatalf("mode = %v, want detail", model.mode)
+	}
+	// Seed ready Media placeholders: Enter clears media when fetcher is nil,
+	// but Post + Media must still be assertable before replies arrive.
+	model.media = map[string]activeMedia{
+		"focal": {postID: "focal", ready: true, placeholders: "MEDIA"},
+	}
+	view := model.View()
+	if !strings.Contains(view, "original post body") {
+		t.Fatalf("Detail should show original Post immediately:\n%s", view)
+	}
+	if !strings.Contains(view, "MEDIA") {
+		t.Fatalf("Detail should show ready Media placeholders immediately:\n%s", view)
+	}
+	bodyPos := strings.Index(view, "original post body")
+	mediaPos := strings.Index(view, "MEDIA")
+	engagementPos := strings.Index(view, "Like 10")
+	if bodyPos < 0 || mediaPos < 0 || engagementPos < 0 {
+		t.Fatalf("missing Post layout pieces before replies:\n%s", view)
+	}
+	if !(bodyPos < mediaPos && mediaPos < engagementPos) {
+		t.Fatalf("want body → Media → engagement before replies arrive:\n%s", view)
+	}
+	if !strings.Contains(view, "Loading replies") {
+		t.Fatalf("Detail should show replies loading state:\n%s", view)
+	}
+	if strings.Contains(view, "first reply body") || strings.Contains(view, "second reply body") {
+		t.Fatalf("replies must not appear before async load finishes:\n%s", view)
+	}
+	if cmd == nil {
+		t.Fatal("expected replies load command on Enter")
+	}
+
+	msg := execCmd(cmd)
+	if replies.calledWith != "focal" {
+		t.Fatalf("LoadReplies called with %q, want focal", replies.calledWith)
+	}
+
+	updated, _ = model.Update(msg)
+	model = updated.(Model)
+	view = model.View()
+	if strings.Contains(view, "Loading replies") {
+		t.Fatalf("loading should clear after replies arrive:\n%s", view)
+	}
+	if !strings.Contains(view, "original post body") {
+		t.Fatalf("original Post must remain:\n%s", view)
+	}
+	focalPos := strings.Index(view, "original post body")
+	mediaPos = strings.Index(view, "MEDIA")
+	engagementPos = strings.Index(view, "Like 10")
+	replyAPos := strings.Index(view, "first reply body")
+	replyBPos := strings.Index(view, "second reply body")
+	if focalPos < 0 || mediaPos < 0 || engagementPos < 0 || replyAPos < 0 || replyBPos < 0 {
+		t.Fatalf("missing layout pieces:\n%s", view)
+	}
+	if !(focalPos < mediaPos && mediaPos < engagementPos && engagementPos < replyAPos) {
+		t.Fatalf("want body → Media → engagement → replies order:\n%s", view)
+	}
+	if !(replyAPos < replyBPos) {
+		t.Fatalf("want reply A before reply B:\n%s", view)
+	}
+	if !strings.Contains(view, "Reply Author") || !strings.Contains(view, "@reply") {
+		t.Fatalf("reply chrome missing author:\n%s", view)
+	}
+	if !strings.Contains(view, "2m") {
+		t.Fatalf("reply RelativeTime missing:\n%s", view)
+	}
+	if !strings.Contains(view, "Like 3") || !strings.Contains(view, "Reply 1") {
+		t.Fatalf("reply engagement missing:\n%s", view)
+	}
+	// Reply Media must stay text-only (no Kitty placeholder path for replies).
+	if strings.Contains(view, "U+") || strings.Contains(view, "\x1b_G") {
+		t.Fatalf("reply rows must not render Kitty Media:\n%s", view)
+	}
+}
+
+func TestDetailEmptyRepliesShowsEmptyState(t *testing.T) {
+	replies := &fakeRepliesLoader{posts: nil}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original", ReplyCount: 0,
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	if !strings.Contains(model.View(), "Loading replies") {
+		t.Fatalf("want loading before empty result:\n%s", model.View())
+	}
+
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+	view := model.View()
+	if strings.Contains(view, "Loading replies") {
+		t.Fatalf("empty must not leave endless spinner:\n%s", view)
+	}
+	if !strings.Contains(view, "No replies") {
+		t.Fatalf("want empty replies state:\n%s", view)
+	}
+	if !strings.Contains(view, "original") {
+		t.Fatalf("original Post must remain:\n%s", view)
+	}
+}
+
+func TestDetailRepliesFetchErrorShowsErrorState(t *testing.T) {
+	replies := &fakeRepliesLoader{err: errors.New("network unavailable")}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original", ReplyCount: 2,
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+
+	view := model.View()
+	if strings.Contains(view, "Loading replies") {
+		t.Fatalf("error must clear loading:\n%s", view)
+	}
+	if !strings.Contains(view, "Could not load replies") || !strings.Contains(view, "network unavailable") {
+		t.Fatalf("want replies error state:\n%s", view)
+	}
+	if !strings.Contains(view, "original") {
+		t.Fatalf("original Post must remain on replies error:\n%s", view)
+	}
+}
+
+func TestDetailRepliesSessionExpiryHardStopsReader(t *testing.T) {
+	replies := &fakeRepliesLoader{err: xclient.ErrSessionExpired}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original",
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, quit := model.Update(execCmd(cmd))
+	model = updated.(Model)
+
+	if !model.SessionExpired() {
+		t.Fatal("SessionExpired() = false, want true after replies auth failure")
+	}
+	if len(model.posts) != 0 {
+		t.Fatalf("posts after Session expiry = %#v, want none", model.posts)
+	}
+	if !strings.Contains(model.View(), "re-import") {
+		t.Fatalf("View() = %q, want re-import guidance", model.View())
+	}
+	if quit == nil {
+		t.Fatal("Session expiry must quit the Reader")
+	}
+	if _, ok := quit().(tea.QuitMsg); !ok {
+		t.Fatalf("quit command message = %T, want tea.QuitMsg", quit())
+	}
+	_, retry := model.Update(key("r"))
+	if retry != nil {
+		t.Fatal("refresh must be disabled after Session expiry")
+	}
+}
+
+func TestDetailStaleSessionExpiryAfterEscHardStopsReader(t *testing.T) {
+	replies := &fakeRepliesLoader{err: xclient.ErrSessionExpired}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original",
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	staleExpiry := execCmd(cmd)
+
+	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
+	model = updated.(Model)
+	if model.SessionExpired() {
+		t.Fatal("Esc alone must not expire Session")
+	}
+
+	updated, quit := model.Update(staleExpiry)
+	model = updated.(Model)
+
+	if !model.SessionExpired() {
+		t.Fatal("SessionExpired() = false, want true after stale replies auth failure")
+	}
+	if len(model.posts) != 0 {
+		t.Fatalf("posts after Session expiry = %#v, want none", model.posts)
+	}
+	if !strings.Contains(model.View(), "re-import") {
+		t.Fatalf("View() = %q, want re-import guidance", model.View())
+	}
+	if quit == nil {
+		t.Fatal("stale Session expiry must quit the Reader")
+	}
+	if _, ok := quit().(tea.QuitMsg); !ok {
+		t.Fatalf("quit command message = %T, want tea.QuitMsg", quit())
+	}
+}
+
+func TestDetailIgnoresStaleRepliesAfterEscAndReEnter(t *testing.T) {
+	replies := &fakeRepliesLoader{posts: []domain.Post{
+		{ID: "a1", Text: "reply for post A"},
+	}}
+	model := NewLiveModel([]domain.Post{
+		{ID: "post-a", Text: "post A body"},
+		{ID: "post-b", Text: "post B body"},
+	}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmdA := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	staleMsg := execCmd(cmdA)
+
+	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
+	model = updated.(Model)
+
+	replies.posts = []domain.Post{{ID: "b1", Text: "reply for post B"}}
+	updated, _ = model.Update(key("j"))
+	model = updated.(Model)
+	updated, cmdB := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	if !strings.Contains(model.View(), "Loading replies") {
+		t.Fatalf("re-Enter should show loading for post B:\n%s", model.View())
+	}
+
+	updated, _ = model.Update(staleMsg)
+	model = updated.(Model)
+	view := model.View()
+	if strings.Contains(view, "reply for post A") {
+		t.Fatalf("stale replies for post A must be ignored:\n%s", view)
+	}
+	if !strings.Contains(view, "Loading replies") {
+		t.Fatalf("stale apply must leave post B loading:\n%s", view)
+	}
+
+	updated, _ = model.Update(execCmd(cmdB))
+	model = updated.(Model)
+	view = model.View()
+	if !strings.Contains(view, "reply for post B") {
+		t.Fatalf("want post B replies after fresh load:\n%s", view)
+	}
+	if strings.Contains(view, "reply for post A") {
+		t.Fatalf("post A replies must never appear:\n%s", view)
+	}
+}
+
+func TestDetailShowsLoadMoreHintWhenCursorExists(t *testing.T) {
+	replies := &fakeRepliesLoader{
+		posts:      []domain.Post{{ID: "r1", Text: "page-one reply"}},
+		nextCursor: "cursor-2",
+	}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original",
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+
+	view := model.View()
+	if !strings.Contains(view, "page-one reply") {
+		t.Fatalf("want first-page reply:\n%s", view)
+	}
+	if !strings.Contains(view, "More replies · press m") {
+		t.Fatalf("want load-more hint when cursor exists:\n%s", view)
+	}
+	footer := model.footerText()
+	if !strings.Contains(footer, "m more") {
+		t.Fatalf("Detail footer should mention m more when more replies exist:\n%s", footer)
+	}
+}
+
+func TestDetailMAppendsNextRepliesPage(t *testing.T) {
+	replies := &fakeRepliesLoader{
+		pages: map[string]fakeRepliesPage{
+			"": {
+				posts:      []domain.Post{{ID: "r1", Text: "reply-page-1"}},
+				nextCursor: "cursor-2",
+			},
+			"cursor-2": {
+				posts:      []domain.Post{{ID: "r2", Text: "reply-page-2"}},
+				nextCursor: "",
+			},
+		},
+	}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original",
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+	if replies.calledCursor != "" {
+		t.Fatalf("first page cursor = %q, want empty", replies.calledCursor)
+	}
+	view := model.View()
+	if !strings.Contains(view, "reply-page-1") {
+		t.Fatalf("want page 1:\n%s", view)
+	}
+	if strings.Contains(view, "reply-page-2") {
+		t.Fatalf("page 2 must not appear before m:\n%s", view)
+	}
+
+	updated, moreCmd := model.Update(key("m"))
+	model = updated.(Model)
+	if moreCmd == nil {
+		t.Fatal("expected load-more command on m")
+	}
+	// Existing replies stay visible while more load (no full-section wipe).
+	if !strings.Contains(model.View(), "reply-page-1") {
+		t.Fatalf("page 1 must remain while loading more:\n%s", model.View())
+	}
+
+	updated, _ = model.Update(execCmd(moreCmd))
+	model = updated.(Model)
+	if replies.calledCursor != "cursor-2" {
+		t.Fatalf("LoadReplies cursor = %q, want cursor-2", replies.calledCursor)
+	}
+	view = model.View()
+	pos1 := strings.Index(view, "reply-page-1")
+	pos2 := strings.Index(view, "reply-page-2")
+	if pos1 < 0 || pos2 < 0 {
+		t.Fatalf("want both pages appended:\n%s", view)
+	}
+	if !(pos1 < pos2) {
+		t.Fatalf("want API order page1 then page2:\n%s", view)
+	}
+	if strings.Contains(strings.ToLower(view), "more replies") ||
+		(strings.Contains(view, "press m") && strings.Contains(strings.ToLower(view), "more")) {
+		t.Fatalf("end-of-list must clear load-more hint:\n%s", view)
+	}
+}
+
+func TestDetailMWithNoCursorDoesNotFetch(t *testing.T) {
+	replies := &fakeRepliesLoader{
+		posts:      []domain.Post{{ID: "r1", Text: "only reply"}},
+		nextCursor: "",
+	}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "original",
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(execCmd(cmd))
+	model = updated.(Model)
+	callsAfterFirst := replies.calls
+
+	updated, moreCmd := model.Update(key("m"))
+	model = updated.(Model)
+	if moreCmd != nil {
+		t.Fatal("m with no cursor must not start a fetch")
+	}
+	if replies.calls != callsAfterFirst {
+		t.Fatalf("LoadReplies calls = %d, want %d (no extra fetch)", replies.calls, callsAfterFirst)
+	}
+	view := model.View()
+	if strings.Contains(view, "Loading replies") {
+		t.Fatalf("m with no cursor must not spin loading:\n%s", view)
+	}
+	if !strings.Contains(view, "only reply") {
+		t.Fatalf("replies must remain:\n%s", view)
+	}
+}
+
+func TestDetailHelpListsLoadMore(t *testing.T) {
+	model := NewModel([]domain.Post{{ID: "1", Text: "x"}})
+	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+
+	updated, _ = model.Update(key("?"))
+	model = updated.(Model)
+	help := model.helpText()
+	if !strings.Contains(help, "m      load more replies") {
+		t.Fatalf("Detail help should list m for load more:\n%s", help)
+	}
+}
+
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
+// execCmd runs a Cmd, expanding BatchMsg until a concrete Msg is returned.
+func execCmd(cmd tea.Cmd) tea.Msg {
+	if cmd == nil {
+		return nil
+	}
+	msg := cmd()
+	for {
+		batch, ok := msg.(tea.BatchMsg)
+		if !ok {
+			return msg
+		}
+		var next tea.Msg
+		for _, c := range batch {
+			if c == nil {
+				continue
+			}
+			got := c()
+			if _, isBatch := got.(tea.BatchMsg); isBatch {
+				next = got
+				break
+			}
+			if got != nil {
+				// Prefer repliesLoadedMsg when batched with media cmds.
+				if _, isReplies := got.(repliesLoadedMsg); isReplies {
+					return got
+				}
+				if next == nil {
+					next = got
+				}
+			}
+		}
+		msg = next
+		if msg == nil {
+			return nil
+		}
+	}
+}
+
+type fakeRepliesPage struct {
+	posts      []domain.Post
+	nextCursor string
+	err        error
+}
+
+type fakeRepliesLoader struct {
+	posts        []domain.Post
+	nextCursor   string
+	err          error
+	pages        map[string]fakeRepliesPage
+	calledWith   string
+	calledCursor string
+	calls        int
+}
+
+func (l *fakeRepliesLoader) LoadReplies(_ context.Context, postID, cursor string) ([]domain.Post, string, error) {
+	l.calledWith = postID
+	l.calledCursor = cursor
+	l.calls++
+	if l.pages != nil {
+		page, ok := l.pages[cursor]
+		if !ok {
+			return nil, "", nil
+		}
+		return page.posts, page.nextCursor, page.err
+	}
+	return l.posts, l.nextCursor, l.err
+}
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 704a59c..8f904a9 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -61,6 +61,12 @@ type LikeToggler interface {
 	ToggleLike(context.Context, string, bool) error
 }
 
+// RepliesLoader loads a page of replies for a Post under Detail.
+// Pass an empty cursor for the first page; a non-empty cursor requests the next page.
+type RepliesLoader interface {
+	LoadReplies(ctx context.Context, postID, cursor string) (posts []domain.Post, nextCursor string, err error)
+}
+
 type viewMode int
 
 const (
@@ -70,26 +76,34 @@ const (
 
 // Model is the Reader state and its Focus.
 type Model struct {
-	posts       []domain.Post
-	focus       int
-	mode        viewMode
-	mediaIndex  int // Detail carousel index for the Focused Post
-	help        bool
-	loader      TimelineLoader
-	likeToggler LikeToggler
-	fetcher     mediaFetcher
-	seedKitty   func(transmit, placement string) tea.Cmd
-	urlActions  urlActions
-	loadErr     error
-	likeErr     error
-	urlErr      error
-	likePending bool
-	expired     bool
-	width       int
-	height      int
-	mediaGen    uint64
-	nextImageID uint32
-	media       map[string]activeMedia
+	posts          []domain.Post
+	focus          int
+	mode           viewMode
+	mediaIndex     int // Detail carousel index for the Focused Post
+	help           bool
+	loader         TimelineLoader
+	likeToggler    LikeToggler
+	repliesLoader  RepliesLoader
+	fetcher        mediaFetcher
+	seedKitty      func(transmit, placement string) tea.Cmd
+	urlActions     urlActions
+	loadErr        error
+	likeErr        error
+	urlErr         error
+	likePending    bool
+	expired        bool
+	width          int
+	height         int
+	mediaGen       uint64
+	nextImageID    uint32
+	media          map[string]activeMedia
+	replies        []domain.Post
+	repliesLoading bool
+	repliesReady   bool
+	repliesErr     error
+	repliesCursor  string // opaque next-page token; empty means end of list
+	repliesGen     uint64
+	detailScroll   int // line offset into Detail content (Post + replies)
 }
 
 // NewModel creates a Reader with Focus on the first Post.
@@ -117,6 +131,12 @@ func NewLiveModel(posts []domain.Post, loader TimelineLoader, likeToggler LikeTo
 	}
 }
 
+// WithRepliesLoader attaches a replies fetcher used when opening Detail.
+func (m Model) WithRepliesLoader(loader RepliesLoader) Model {
+	m.repliesLoader = loader
+	return m
+}
+
 func (m Model) Init() tea.Cmd {
 	return m.loadTimeline()
 }
@@ -136,6 +156,13 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		m.mediaIndex = 0
 		m.mode = modeTimeline
 		m.media = nil
+		m.detailScroll = 0
+		m.replies = nil
+		m.repliesLoading = false
+		m.repliesReady = false
+		m.repliesErr = nil
+		m.repliesCursor = ""
+		m.repliesGen++
 		m.loadErr = nil
 		return m.reloadMediaFresh()
 	}
@@ -175,6 +202,35 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		return m, nil
 	}
 
+	if loaded, ok := msg.(repliesLoadedMsg); ok {
+		// Auth expiry hard-stops even if the user left Detail (gen bumped via Esc /
+		// re-Enter) before the fetch returned — same as Timeline/Like.
+		if errors.Is(loaded.err, xclient.ErrSessionExpired) {
+			return m.expireSession(), tea.Quit
+		}
+		if loaded.gen != m.repliesGen {
+			return m, nil
+		}
+		m.repliesLoading = false
+		if loaded.err != nil {
+			if !loaded.append {
+				m.replies = nil
+			}
+			m.repliesErr = loaded.err
+			m.repliesReady = true
+			return m, nil
+		}
+		m.repliesErr = nil
+		if loaded.append {
+			m.replies = append(m.replies, loaded.posts...)
+		} else {
+			m.replies = loaded.posts
+		}
+		m.repliesCursor = loaded.nextCursor
+		m.repliesReady = true
+		return m, nil
+	}
+
 	if size, ok := msg.(tea.WindowSizeMsg); ok {
 		m.width = size.Width
 		m.height = size.Height
@@ -204,15 +260,42 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 			m.mode = modeDetail
 			m.mediaIndex = 0
 			m.media = nil
-			return m.reloadMediaFresh()
+			m.detailScroll = 0
+			m.replies = nil
+			m.repliesLoading = m.repliesLoader != nil
+			m.repliesReady = false
+			m.repliesErr = nil
+			m.repliesCursor = ""
+			m.repliesGen++
+			gen := m.repliesGen
+			postID := m.posts[m.focus].ID
+			var mediaCmd tea.Cmd
+			m, mediaCmd = m.reloadMediaFresh()
+			return m, tea.Batch(mediaCmd, m.loadReplies(postID, "", gen, false))
 		}
 	case "esc":
 		if m.mode == modeDetail {
 			m.mode = modeTimeline
 			m.mediaIndex = 0
 			m.media = nil
+			m.detailScroll = 0
+			m.replies = nil
+			m.repliesLoading = false
+			m.repliesReady = false
+			m.repliesErr = nil
+			m.repliesCursor = ""
+			m.repliesGen++
 			return m.reloadMediaFresh()
 		}
+	case "m":
+		if m.mode == modeDetail && m.repliesCursor != "" && !m.repliesLoading && m.repliesLoader != nil {
+			m.repliesLoading = true
+			m.repliesErr = nil
+			gen := m.repliesGen
+			postID := m.posts[m.focus].ID
+			cursor := m.repliesCursor
+			return m, m.loadReplies(postID, cursor, gen, true)
+		}
 	case "n":
 		if m.mode == modeDetail {
 			m.cycleMedia(1)
@@ -226,11 +309,21 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 			return m.reloadMediaFresh()
 		}
 	case "j", "down":
+		if m.mode == modeDetail {
+			m.detailScroll++
+			m.clampDetailScroll()
+			return m, nil
+		}
 		if m.mode == modeTimeline && m.focus < len(m.posts)-1 {
 			m.focus++
 			return m.reloadMedia()
 		}
 	case "k", "up":
+		if m.mode == modeDetail {
+			m.detailScroll--
+			m.clampDetailScroll()
+			return m, nil
+		}
 		if m.mode == modeTimeline && m.focus > 0 {
 			m.focus--
 			return m.reloadMedia()
@@ -275,8 +368,32 @@ func (m *Model) cycleMedia(delta int) {
 
 // View renders the Reader chrome and either the Timeline page or Detail.
 func (m Model) View() string {
-	var top strings.Builder
+	top := m.chromeTop()
+	if m.expired {
+		top += errorStyle.Render("Session expired; Session cookies must be re-imported.")
+		return m.pinFooter(top, "")
+	}
+
+	footer := m.footerBlock()
+	var body strings.Builder
+	body.WriteString(top)
+	if m.mode == modeDetail {
+		body.WriteString(m.windowedDetailView(m.detailContentAvail()))
+	} else {
+		start, end := m.visibleRange()
+		for index := start; index < end; index++ {
+			body.WriteString(m.postView(m.posts[index], index == m.focus))
+			if index < end-1 {
+				body.WriteString("\n\n")
+			}
+		}
+	}
+	return m.pinFooter(body.String(), footer)
+}
 
+// chromeTop is brand + view label + load/like/url error banners above page content.
+func (m Model) chromeTop() string {
+	var top strings.Builder
 	top.WriteString(brandStyle.Render("tuitter"))
 	top.WriteString("\n")
 	if m.mode == modeDetail {
@@ -285,12 +402,9 @@ func (m Model) View() string {
 		top.WriteString(viewStyle.Render("home"))
 	}
 	top.WriteString("\n\n")
-
 	if m.expired {
-		top.WriteString(errorStyle.Render("Session expired; Session cookies must be re-imported."))
-		return m.pinFooter(top.String(), "")
+		return top.String()
 	}
-
 	if m.loadErr != nil {
 		top.WriteString(errorStyle.Render("Could not refresh Timeline: " + m.loadErr.Error()))
 		top.WriteString("\n\n")
@@ -303,24 +417,29 @@ func (m Model) View() string {
 		top.WriteString(errorStyle.Render("Could not use Post URL: " + m.urlErr.Error()))
 		top.WriteString("\n\n")
 	}
+	return top.String()
+}
 
-	if m.mode == modeDetail {
-		top.WriteString(m.detailView())
-	} else {
-		start, end := m.visibleRange()
-		for index := start; index < end; index++ {
-			top.WriteString(m.postView(m.posts[index], index == m.focus))
-			if index < end-1 {
-				top.WriteString("\n\n")
-			}
-		}
-	}
-
+// footerBlock is the help overlay (if open) plus the status footer.
+func (m Model) footerBlock() string {
 	footer := footerStyle.Render(m.footerText())
 	if m.help {
 		footer = helpStyle.Render(m.helpText()) + "\n" + footer
 	}
-	return m.pinFooter(top.String(), footer)
+	return footer
+}
+
+// detailContentAvail is how many terminal lines Detail content may occupy.
+// Matches View's chrome/footer math (including error banners). height <= 0 → 0 (no budget).
+func (m Model) detailContentAvail() int {
+	if m.height <= 0 {
+		return 0
+	}
+	avail := m.height - lipgloss.Height(m.chromeTop()) - lipgloss.Height(m.footerBlock()) + 1
+	if avail < 1 {
+		return 1
+	}
+	return avail
 }
 
 // pinFooter pads the main content so the footer sits on the last terminal row(s).
@@ -350,7 +469,11 @@ func (m Model) footerText() string {
 				media = fmt.Sprintf("%d/%d", m.mediaIndex+1, n)
 			}
 		}
-		return fmt.Sprintf("%s  ·  n/p media  ·  l like  ·  o open  ·  y copy  ·  esc back  ·  ? help  ·  q quit", media)
+		more := ""
+		if m.repliesCursor != "" {
+			more = "  ·  m more"
+		}
+		return fmt.Sprintf("%s  ·  j/k scroll%s  ·  n/p media  ·  l like  ·  o open  ·  y copy  ·  esc back  ·  ? help  ·  q quit", media, more)
 	}
 	if len(m.posts) > 0 {
 		return fmt.Sprintf("%d/%d  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit", m.focus+1, len(m.posts))
@@ -360,7 +483,7 @@ func (m Model) footerText() string {
 
 func (m Model) helpText() string {
 	if m.mode == modeDetail {
-		return "detail keys\n\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
+		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nm      load more replies\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
 	}
 	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
 }
@@ -369,7 +492,123 @@ func (m Model) detailView() string {
 	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
 		return metaStyle.Render("No Post")
 	}
-	return m.postView(m.posts[m.focus], true)
+	view := m.postView(m.posts[m.focus], true)
+	view += "\n\n" + m.repliesSection()
+	return view
+}
+
+// windowedDetailView returns Detail content clipped to avail terminal lines.
+// Line slicing preserves per-row Kitty placeholder FG SGR (no re-styling).
+// avail <= 0 means no height budget yet — return the full page.
+func (m Model) windowedDetailView(avail int) string {
+	content := m.detailView()
+	if avail <= 0 {
+		return content
+	}
+	lines := strings.Split(content, "\n")
+	maxScroll := len(lines) - avail
+	if maxScroll < 0 {
+		maxScroll = 0
+	}
+	scroll := m.detailScroll
+	if scroll > maxScroll {
+		scroll = maxScroll
+	}
+	if scroll < 0 {
+		scroll = 0
+	}
+	end := scroll + avail
+	if end > len(lines) {
+		end = len(lines)
+	}
+	if scroll >= len(lines) {
+		return ""
+	}
+	return strings.Join(lines[scroll:end], "\n")
+}
+
+func (m *Model) clampDetailScroll() {
+	if m.detailScroll < 0 {
+		m.detailScroll = 0
+	}
+	if m.mode != modeDetail || m.height <= 0 {
+		return
+	}
+	lines := strings.Split(m.detailView(), "\n")
+	avail := m.detailContentAvail()
+	maxScroll := len(lines) - avail
+	if maxScroll < 0 {
+		maxScroll = 0
+	}
+	if m.detailScroll > maxScroll {
+		m.detailScroll = maxScroll
+	}
+}
+
+func (m Model) repliesSection() string {
+	if m.repliesLoading && len(m.replies) == 0 {
+		return metaStyle.Render("  Loading replies…")
+	}
+	if m.repliesErr != nil && len(m.replies) == 0 {
+		return errorStyle.Render("  Could not load replies: " + m.repliesErr.Error())
+	}
+	if !m.repliesReady && len(m.replies) == 0 {
+		return ""
+	}
+	if len(m.replies) == 0 {
+		return metaStyle.Render("  No replies")
+	}
+	var b strings.Builder
+	for i, reply := range m.replies {
+		if i > 0 {
+			b.WriteString("\n\n")
+		}
+		b.WriteString(m.replyRowView(reply))
+	}
+	if m.repliesLoading {
+		b.WriteString("\n\n")
+		b.WriteString(metaStyle.Render("  Loading more replies…"))
+	} else if m.repliesCursor != "" {
+		b.WriteString("\n\n")
+		b.WriteString(metaStyle.Render("  More replies · press m"))
+	}
+	if m.repliesErr != nil {
+		b.WriteString("\n\n")
+		b.WriteString(errorStyle.Render("  Could not load replies: " + m.repliesErr.Error()))
+	}
+	return b.String()
+}
+
+func (m Model) replyRowView(post domain.Post) string {
+	header := fmt.Sprintf("  %s  %s  %s",
+		nameStyle.Render(post.DisplayName),
+		handleStyle.Render(post.Handle),
+		metaStyle.Render(post.RelativeTime),
+	)
+	likeLabel := "Like"
+	if post.Liked {
+		likeLabel = "Liked"
+	}
+	engagement := metaStyle.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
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
@@ -449,6 +688,14 @@ type timelineLoadedMsg struct {
 	err   error
 }
 
+type repliesLoadedMsg struct {
+	posts      []domain.Post
+	nextCursor string
+	err        error
+	gen        uint64
+	append     bool
+}
+
 type likeToggledMsg struct {
 	postID string
 	liked  bool
@@ -469,6 +716,17 @@ func (m Model) loadTimeline() tea.Cmd {
 	}
 }
 
+func (m Model) loadReplies(postID, cursor string, gen uint64, appendPage bool) tea.Cmd {
+	if m.repliesLoader == nil {
+		return nil
+	}
+	loader := m.repliesLoader
+	return func() tea.Msg {
+		posts, nextCursor, err := loader.LoadReplies(context.Background(), postID, cursor)
+		return repliesLoadedMsg{posts: posts, nextCursor: nextCursor, err: err, gen: gen, append: appendPage}
+	}
+}
+
 func (m Model) toggleLike(postID string, liked bool) tea.Cmd {
 	return func() tea.Msg {
 		err := m.likeToggler.ToggleLike(context.Background(), postID, liked)
@@ -504,6 +762,13 @@ func (m Model) expireSession() Model {
 	m.mode = modeTimeline
 	m.mediaIndex = 0
 	m.media = nil
+	m.detailScroll = 0
+	m.replies = nil
+	m.repliesLoading = false
+	m.repliesReady = false
+	m.repliesErr = nil
+	m.repliesCursor = ""
+	m.repliesGen++
 	m.loadErr = nil
 	m.likeErr = nil
 	m.urlErr = nil
diff --git a/internal/xclient/client.go b/internal/xclient/client.go
index edabf19..23bd115 100644
--- a/internal/xclient/client.go
+++ b/internal/xclient/client.go
@@ -17,11 +17,18 @@ import (
 const (
 	defaultBaseURL       = "https://x.com"
 	homeTimelineQuery    = "c-CzHF1LboFilMpsx4ZCrQ"
+	tweetDetailQuery     = "xd_EMdYvB9hfZsZ6Idri0w"
 	favoriteTweetQuery   = "lI07N6Otwv1PhnEgXILM7A"
 	unfavoriteTweetQuery = "ZYKSe-w7KEslx3JhSIk5LA"
 	webBearerToken       = "AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs%3D1Zv7ttfk8LF81IUq16cHjhLTvJu4FA33AGWWjCpTnA"
 )
 
+// ConversationPage is one page of replies under a Post (API default order).
+type ConversationPage struct {
+	Posts      []domain.Post
+	NextCursor string
+}
+
 // ErrSessionExpired indicates that X rejected the supplied Session.
 var ErrSessionExpired = errors.New("session expired")
 
@@ -85,6 +92,41 @@ func (c *Client) LoadHomeTimeline(ctx context.Context, session Session) ([]domai
 	return payload.posts(), nil
 }
 
+// LoadTweetReplies loads one page of replies for the given Post via TweetDetail.
+// Pass an empty cursor for the first page; a non-empty cursor requests the next page.
+func (c *Client) LoadTweetReplies(ctx context.Context, session Session, tweetID, cursor string) (ConversationPage, error) {
+	endpoint, err := c.tweetDetailURL(tweetID, cursor)
+	if err != nil {
+		return ConversationPage{}, err
+	}
+
+	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
+	if err != nil {
+		return ConversationPage{}, fmt.Errorf("create TweetDetail request: %w", err)
+	}
+	setSessionHeaders(request, session)
+
+	response, err := c.httpClient.Do(request)
+	if err != nil {
+		return ConversationPage{}, fmt.Errorf("load TweetDetail: %w", err)
+	}
+	defer response.Body.Close()
+
+	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
+		return ConversationPage{}, ErrSessionExpired
+	}
+	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
+		return ConversationPage{}, fmt.Errorf("load TweetDetail: unexpected HTTP status %s", response.Status)
+	}
+
+	var payload tweetDetailResponse
+	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
+		return ConversationPage{}, fmt.Errorf("decode TweetDetail response: %w", err)
+	}
+
+	return payload.page(tweetID), nil
+}
+
 // ToggleLike likes a Post when liked is false and unlikes it when liked is true.
 func (c *Client) ToggleLike(ctx context.Context, session Session, postID string, liked bool) error {
 	queryID := favoriteTweetQuery
@@ -166,6 +208,57 @@ func (c *Client) homeTimelineURL() (string, error) {
 	return parsed.String(), nil
 }
 
+func (c *Client) tweetDetailURL(tweetID, cursor string) (string, error) {
+	variables := map[string]any{
+		"focalTweetId":                           tweetID,
+		"referrer":                               "tweet",
+		"with_rux_injections":                    false,
+		"includePromotedContent":                 true,
+		"rankingMode":                            "Relevance",
+		"withCommunity":                          true,
+		"withQuickPromoteEligibilityTweetFields": true,
+		"withBirdwatchNotes":                     true,
+		"withVoice":                              true,
+		"count":                                  20,
+	}
+	if cursor != "" {
+		variables["cursor"] = cursor
+	}
+	variablesJSON, err := json.Marshal(variables)
+	if err != nil {
+		return "", fmt.Errorf("encode TweetDetail variables: %w", err)
+	}
+	features, err := json.Marshal(map[string]bool{
+		"responsive_web_graphql_timeline_navigation_enabled": true,
+		"longform_notetweets_consumption_enabled":            true,
+		"view_counts_everywhere_api_enabled":                 true,
+	})
+	if err != nil {
+		return "", fmt.Errorf("encode TweetDetail features: %w", err)
+	}
+	fieldToggles, err := json.Marshal(map[string]bool{
+		"withArticleRichContentState":   true,
+		"withArticlePlainText":          false,
+		"withGrokAnalyze":               false,
+		"withDisallowedReplyControls":   false,
+	})
+	if err != nil {
+		return "", fmt.Errorf("encode TweetDetail fieldToggles: %w", err)
+	}
+
+	endpoint := c.baseURL + "/i/api/graphql/" + tweetDetailQuery + "/TweetDetail"
+	parsed, err := url.Parse(endpoint)
+	if err != nil {
+		return "", fmt.Errorf("parse TweetDetail endpoint: %w", err)
+	}
+	query := parsed.Query()
+	query.Set("variables", string(variablesJSON))
+	query.Set("features", string(features))
+	query.Set("fieldToggles", string(fieldToggles))
+	parsed.RawQuery = query.Encode()
+	return parsed.String(), nil
+}
+
 type homeTimelineResponse struct {
 	Data struct {
 		Home struct {
@@ -176,18 +269,39 @@ type homeTimelineResponse struct {
 	} `json:"data"`
 }
 
+type tweetDetailResponse struct {
+	Data struct {
+		ThreadedConversation struct {
+			Instructions []timelineInstruction `json:"instructions"`
+		} `json:"threaded_conversation_with_injections_v2"`
+	} `json:"data"`
+}
+
 type timelineInstruction struct {
 	Entries []timelineEntry `json:"entries"`
 }
 
 type timelineEntry struct {
-	Content struct {
-		ItemContent struct {
-			TweetResults struct {
-				Result *graphQLTweet `json:"result"`
-			} `json:"tweet_results"`
-		} `json:"itemContent"`
-	} `json:"content"`
+	Content timelineEntryContent `json:"content"`
+}
+
+type timelineEntryContent struct {
+	ItemContent tweetItemContent `json:"itemContent"`
+	Items       []nestedTimelineItem `json:"items"`
+	CursorType  string               `json:"cursorType"`
+	Value       string               `json:"value"`
+}
+
+type nestedTimelineItem struct {
+	Item struct {
+		ItemContent tweetItemContent `json:"itemContent"`
+	} `json:"item"`
+}
+
+type tweetItemContent struct {
+	TweetResults struct {
+		Result *graphQLTweet `json:"result"`
+	} `json:"tweet_results"`
 }
 
 type graphQLTweet struct {
@@ -243,6 +357,30 @@ func (payload homeTimelineResponse) posts() []domain.Post {
 	return posts
 }
 
+func (payload tweetDetailResponse) page(focalTweetID string) ConversationPage {
+	var page ConversationPage
+	for _, instruction := range payload.Data.ThreadedConversation.Instructions {
+		for _, entry := range instruction.Entries {
+			if entry.Content.CursorType == "Bottom" && entry.Content.Value != "" {
+				page.NextCursor = entry.Content.Value
+			}
+			if tweet := entry.Content.ItemContent.TweetResults.Result; tweet != nil {
+				if post := tweet.post(); post.ID != "" && post.ID != focalTweetID {
+					page.Posts = append(page.Posts, post)
+				}
+			}
+			for _, nested := range entry.Content.Items {
+				if tweet := nested.Item.ItemContent.TweetResults.Result; tweet != nil {
+					if post := tweet.post(); post.ID != "" && post.ID != focalTweetID {
+						page.Posts = append(page.Posts, post)
+					}
+				}
+			}
+		}
+	}
+	return page
+}
+
 func (tweet *graphQLTweet) post() domain.Post {
 	for tweet.Legacy.RetweetedStatus.Result != nil {
 		tweet = tweet.Legacy.RetweetedStatus.Result
diff --git a/internal/xclient/client_test.go b/internal/xclient/client_test.go
index ca79b28..0cf8770 100644
--- a/internal/xclient/client_test.go
+++ b/internal/xclient/client_test.go
@@ -176,3 +176,90 @@ func TestToggleLikeMapsAuthFailureToSessionExpired(t *testing.T) {
 		})
 	}
 }
+
+func TestLoadTweetRepliesMapsFixtureAndAuthenticatesRequest(t *testing.T) {
+	fixture, err := os.ReadFile("testdata/tweet_detail.json")
+	if err != nil {
+		t.Fatal(err)
+	}
+
+	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
+		if !strings.HasPrefix(r.URL.Path, "/i/api/graphql/") || !strings.HasSuffix(r.URL.Path, "/TweetDetail") {
+			t.Fatalf("path = %q, want TweetDetail GraphQL path", r.URL.Path)
+		}
+		if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Bearer ") {
+			t.Errorf("Authorization = %q, want Bearer token", got)
+		}
+		if got := r.Header.Get("X-Csrf-Token"); got != "csrf-value" {
+			t.Errorf("X-Csrf-Token = %q, want %q", got, "csrf-value")
+		}
+		if got := r.Header.Get("Cookie"); got != "auth_token=session-token; ct0=csrf-value" {
+			t.Errorf("Cookie = %q", got)
+		}
+		variables := r.URL.Query().Get("variables")
+		if !strings.Contains(variables, `"focalTweetId":"100"`) {
+			t.Errorf("variables = %q, want focalTweetId 100", variables)
+		}
+		w.Header().Set("Content-Type", "application/json")
+		_, _ = w.Write(fixture)
+	}))
+	defer server.Close()
+
+	page, err := New(server.Client(), server.URL).LoadTweetReplies(
+		context.Background(),
+		Session{AuthToken: "session-token", CT0: "csrf-value"},
+		"100",
+		"",
+	)
+	if err != nil {
+		t.Fatal(err)
+	}
+
+	if page.NextCursor != "conversation-cursor" {
+		t.Errorf("NextCursor = %q, want conversation-cursor", page.NextCursor)
+	}
+	if len(page.Posts) != 2 {
+		t.Fatalf("got %d replies, want 2 (focal tweet excluded)", len(page.Posts))
+	}
+
+	first := page.Posts[0]
+	if first.ID != "101" || first.DisplayName != "Author B" || first.Handle != "@authorb" {
+		t.Errorf("first identity = %+v", first)
+	}
+	if first.Text != "reply tweet" || first.LikeCount != 5 || first.ReplyCount != 0 || !first.Liked {
+		t.Errorf("first content = %+v", first)
+	}
+	if first.URL != "https://x.com/authorb/status/101" {
+		t.Errorf("first URL = %q", first.URL)
+	}
+	if first.RelativeTime == "" {
+		t.Error("first RelativeTime is empty")
+	}
+
+	second := page.Posts[1]
+	if second.ID != "102" || second.DisplayName != "Author C" || second.Handle != "@authorc" {
+		t.Errorf("second identity = %+v", second)
+	}
+	if second.Text != "second reply" || second.LikeCount != 2 || second.ReplyCount != 1 {
+		t.Errorf("second content = %+v", second)
+	}
+	if len(second.MediaURLs) != 1 || second.MediaURLs[0] != "https://pbs.twimg.com/reply-photo.jpg" {
+		t.Errorf("second MediaURLs = %#v", second.MediaURLs)
+	}
+}
+
+func TestLoadTweetRepliesMapsAuthFailureToSessionExpired(t *testing.T) {
+	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
+		t.Run(http.StatusText(status), func(t *testing.T) {
+			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
+				w.WriteHeader(status)
+			}))
+			defer server.Close()
+
+			_, err := New(server.Client(), server.URL).LoadTweetReplies(context.Background(), Session{}, "100", "")
+			if !errors.Is(err, ErrSessionExpired) {
+				t.Fatalf("error = %v, want ErrSessionExpired", err)
+			}
+		})
+	}
+}
diff --git a/internal/xclient/testdata/tweet_detail.json b/internal/xclient/testdata/tweet_detail.json
new file mode 100644
index 0000000..0e8e47b
--- /dev/null
+++ b/internal/xclient/testdata/tweet_detail.json
@@ -0,0 +1,131 @@
+{
+  "data": {
+    "threaded_conversation_with_injections_v2": {
+      "instructions": [
+        {
+          "type": "TimelineAddEntries",
+          "entries": [
+            {
+              "entryId": "conversation-thread",
+              "content": {
+                "items": [
+                  {
+                    "item": {
+                      "itemContent": {
+                        "tweet_results": {
+                          "result": {
+                            "__typename": "Tweet",
+                            "rest_id": "100",
+                            "core": {
+                              "user_results": {
+                                "result": {
+                                  "legacy": {
+                                    "name": "Author A",
+                                    "screen_name": "authora"
+                                  }
+                                }
+                              }
+                            },
+                            "legacy": {
+                              "full_text": "root tweet",
+                              "created_at": "Sat Mar 08 12:10:00 +0000 2026",
+                              "favorite_count": 100,
+                              "reply_count": 2,
+                              "favorited": false,
+                              "extended_entities": {
+                                "media": [
+                                  {
+                                    "type": "photo",
+                                    "media_url_https": "https://pbs.twimg.com/root.jpg"
+                                  }
+                                ]
+                              }
+                            }
+                          }
+                        }
+                      }
+                    }
+                  },
+                  {
+                    "item": {
+                      "itemContent": {
+                        "tweet_results": {
+                          "result": {
+                            "__typename": "Tweet",
+                            "rest_id": "101",
+                            "core": {
+                              "user_results": {
+                                "result": {
+                                  "legacy": {
+                                    "name": "Author B",
+                                    "screen_name": "authorb"
+                                  }
+                                }
+                              }
+                            },
+                            "legacy": {
+                              "full_text": "reply tweet",
+                              "created_at": "Sat Mar 08 12:12:00 +0000 2026",
+                              "favorite_count": 5,
+                              "reply_count": 0,
+                              "favorited": true
+                            }
+                          }
+                        }
+                      }
+                    }
+                  },
+                  {
+                    "item": {
+                      "itemContent": {
+                        "tweet_results": {
+                          "result": {
+                            "__typename": "Tweet",
+                            "rest_id": "102",
+                            "core": {
+                              "user_results": {
+                                "result": {
+                                  "legacy": {
+                                    "name": "Author C",
+                                    "screen_name": "authorc"
+                                  }
+                                }
+                              }
+                            },
+                            "legacy": {
+                              "full_text": "second reply",
+                              "created_at": "Sat Mar 08 12:15:00 +0000 2026",
+                              "favorite_count": 2,
+                              "reply_count": 1,
+                              "favorited": false,
+                              "extended_entities": {
+                                "media": [
+                                  {
+                                    "type": "photo",
+                                    "media_url_https": "https://pbs.twimg.com/reply-photo.jpg"
+                                  }
+                                ]
+                              }
+                            }
+                          }
+                        }
+                      }
+                    }
+                  }
+                ]
+              }
+            },
+            {
+              "entryId": "cursor-bottom",
+              "content": {
+                "entryType": "TimelineTimelineCursor",
+                "cursorType": "Bottom",
+                "value": "conversation-cursor"
+              }
+            }
+          ]
+        }
+      ]
+    }
+  }
+}
