# Review Task 04
BASE e2f84764234be364d378984842210bded24181c1
HEAD 604472c44acba0ca3b70afe0502421fe81262251
604472c feat(ui): load more Detail replies with m
 internal/app/app.go        |   8 +--
 internal/ui/detail_test.go | 164 +++++++++++++++++++++++++++++++++++++++++++--
 internal/ui/model.go       |  71 +++++++++++++++-----
 3 files changed, 219 insertions(+), 24 deletions(-)
diff --git a/internal/app/app.go b/internal/app/app.go
index c112cd0..bc22e8d 100644
--- a/internal/app/app.go
+++ b/internal/app/app.go
@@ -135,13 +135,13 @@ func (l timelineLoader) LoadHomeTimeline(ctx context.Context) ([]domain.Post, er
 }
 
 func (l timelineLoader) ToggleLike(ctx context.Context, postID string, liked bool) error {
 	return l.client.ToggleLike(ctx, l.session, postID, liked)
 }
 
-func (l timelineLoader) LoadReplies(ctx context.Context, postID string) ([]domain.Post, error) {
-	page, err := l.client.LoadTweetReplies(ctx, l.session, postID, "")
+func (l timelineLoader) LoadReplies(ctx context.Context, postID, cursor string) ([]domain.Post, string, error) {
+	page, err := l.client.LoadTweetReplies(ctx, l.session, postID, cursor)
 	if err != nil {
-		return nil, err
+		return nil, "", err
 	}
-	return page.Posts, nil
+	return page.Posts, page.NextCursor, nil
 }
diff --git a/internal/ui/detail_test.go b/internal/ui/detail_test.go
index 76c8ea3..482220e 100644
--- a/internal/ui/detail_test.go
+++ b/internal/ui/detail_test.go
@@ -631,12 +631,149 @@ func TestDetailIgnoresStaleRepliesAfterEscAndReEnter(t *testing.T) {
 	}
 	if strings.Contains(view, "reply for post A") {
 		t.Fatalf("post A replies must never appear:\n%s", view)
 	}
 }
 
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
+	if !strings.Contains(strings.ToLower(view), "more") || !strings.Contains(view, "m") {
+		t.Fatalf("want load-more hint when cursor exists:\n%s", view)
+	}
+	footer := model.footerText()
+	if !strings.Contains(footer, "m") {
+		t.Fatalf("Detail footer should mention m when more replies exist:\n%s", footer)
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
+	if !strings.Contains(help, "m") || !strings.Contains(strings.ToLower(help), "more") {
+		t.Fatalf("Detail help should list m for load more:\n%s", help)
+	}
+}
+
 // execCmd runs a Cmd, expanding BatchMsg until a concrete Msg is returned.
 func execCmd(cmd tea.Cmd) tea.Msg {
 	if cmd == nil {
 		return nil
 	}
 	msg := cmd()
@@ -669,16 +806,35 @@ func execCmd(cmd tea.Cmd) tea.Msg {
 		if msg == nil {
 			return nil
 		}
 	}
 }
 
-type fakeRepliesLoader struct {
+type fakeRepliesPage struct {
 	posts      []domain.Post
+	nextCursor string
 	err        error
-	calledWith string
 }
 
-func (l *fakeRepliesLoader) LoadReplies(_ context.Context, postID string) ([]domain.Post, error) {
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
 	l.calledWith = postID
-	return l.posts, l.err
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
 }
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 8b82098..1ebfa6e 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -58,15 +58,16 @@ type TimelineLoader interface {
 // LikeToggler toggles a Like on a Post. It lets the UI remain independent of
 // X's HTTP and Session details.
 type LikeToggler interface {
 	ToggleLike(context.Context, string, bool) error
 }
 
-// RepliesLoader loads the first page of replies for a Post under Detail.
+// RepliesLoader loads a page of replies for a Post under Detail.
+// Pass an empty cursor for the first page; a non-empty cursor requests the next page.
 type RepliesLoader interface {
-	LoadReplies(context.Context, string) ([]domain.Post, error)
+	LoadReplies(ctx context.Context, postID, cursor string) (posts []domain.Post, nextCursor string, err error)
 }
 
 type viewMode int
 
 const (
 	modeTimeline viewMode = iota
@@ -97,12 +98,13 @@ type Model struct {
 	nextImageID    uint32
 	media          map[string]activeMedia
 	replies        []domain.Post
 	repliesLoading bool
 	repliesReady   bool
 	repliesErr     error
+	repliesCursor  string // opaque next-page token; empty means end of list
 	repliesGen     uint64
 	detailScroll   int // line offset into Detail content (Post + replies)
 }
 
 // NewModel creates a Reader with Focus on the first Post.
 func NewModel(posts []domain.Post) Model {
@@ -156,12 +158,13 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		m.media = nil
 		m.detailScroll = 0
 		m.replies = nil
 		m.repliesLoading = false
 		m.repliesReady = false
 		m.repliesErr = nil
+		m.repliesCursor = ""
 		m.repliesGen++
 		m.loadErr = nil
 		return m.reloadMediaFresh()
 	}
 
 	if ready, ok := msg.(mediaReadyMsg); ok {
@@ -207,19 +210,26 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		}
 		if loaded.gen != m.repliesGen {
 			return m, nil
 		}
 		m.repliesLoading = false
 		if loaded.err != nil {
-			m.replies = nil
+			if !loaded.append {
+				m.replies = nil
+			}
 			m.repliesErr = loaded.err
 			m.repliesReady = true
 			return m, nil
 		}
 		m.repliesErr = nil
-		m.replies = loaded.posts
+		if loaded.append {
+			m.replies = append(m.replies, loaded.posts...)
+		} else {
+			m.replies = loaded.posts
+		}
+		m.repliesCursor = loaded.nextCursor
 		m.repliesReady = true
 		return m, nil
 	}
 
 	if size, ok := msg.(tea.WindowSizeMsg); ok {
 		m.width = size.Width
@@ -252,32 +262,43 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 			m.media = nil
 			m.detailScroll = 0
 			m.replies = nil
 			m.repliesLoading = m.repliesLoader != nil
 			m.repliesReady = false
 			m.repliesErr = nil
+			m.repliesCursor = ""
 			m.repliesGen++
 			gen := m.repliesGen
 			postID := m.posts[m.focus].ID
 			var mediaCmd tea.Cmd
 			m, mediaCmd = m.reloadMediaFresh()
-			return m, tea.Batch(mediaCmd, m.loadReplies(postID, gen))
+			return m, tea.Batch(mediaCmd, m.loadReplies(postID, "", gen, false))
 		}
 	case "esc":
 		if m.mode == modeDetail {
 			m.mode = modeTimeline
 			m.mediaIndex = 0
 			m.media = nil
 			m.detailScroll = 0
 			m.replies = nil
 			m.repliesLoading = false
 			m.repliesReady = false
 			m.repliesErr = nil
+			m.repliesCursor = ""
 			m.repliesGen++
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
 			m.media = nil
 			return m.reloadMediaFresh()
 		}
@@ -445,23 +466,27 @@ func (m Model) footerText() string {
 		if len(m.posts) > 0 {
 			n := len(m.posts[m.focus].MediaURLs)
 			if n > 0 {
 				media = fmt.Sprintf("%d/%d", m.mediaIndex+1, n)
 			}
 		}
-		return fmt.Sprintf("%s  ·  j/k scroll  ·  n/p media  ·  l like  ·  o open  ·  y copy  ·  esc back  ·  ? help  ·  q quit", media)
+		more := ""
+		if m.repliesCursor != "" {
+			more = "  ·  m more"
+		}
+		return fmt.Sprintf("%s  ·  j/k scroll%s  ·  n/p media  ·  l like  ·  o open  ·  y copy  ·  esc back  ·  ? help  ·  q quit", media, more)
 	}
 	if len(m.posts) > 0 {
 		return fmt.Sprintf("%d/%d  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit", m.focus+1, len(m.posts))
 	}
 	return "0/0  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit"
 }
 
 func (m Model) helpText() string {
 	if m.mode == modeDetail {
-		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
+		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nm      load more replies\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
 	}
 	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
 }
 
 func (m Model) detailView() string {
 	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
@@ -518,31 +543,42 @@ func (m *Model) clampDetailScroll() {
 	if m.detailScroll > maxScroll {
 		m.detailScroll = maxScroll
 	}
 }
 
 func (m Model) repliesSection() string {
-	if m.repliesLoading {
+	if m.repliesLoading && len(m.replies) == 0 {
 		return metaStyle.Render("  Loading replies…")
 	}
-	if m.repliesErr != nil {
+	if m.repliesErr != nil && len(m.replies) == 0 {
 		return errorStyle.Render("  Could not load replies: " + m.repliesErr.Error())
 	}
-	if !m.repliesReady {
+	if !m.repliesReady && len(m.replies) == 0 {
 		return ""
 	}
 	if len(m.replies) == 0 {
 		return metaStyle.Render("  No replies")
 	}
 	var b strings.Builder
 	for i, reply := range m.replies {
 		if i > 0 {
 			b.WriteString("\n\n")
 		}
 		b.WriteString(m.replyRowView(reply))
 	}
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
 	return b.String()
 }
 
 func (m Model) replyRowView(post domain.Post) string {
 	header := fmt.Sprintf("  %s  %s  %s",
 		nameStyle.Render(post.DisplayName),
@@ -632,15 +668,17 @@ func (m Model) estimatePostLines(index int) int {
 type timelineLoadedMsg struct {
 	posts []domain.Post
 	err   error
 }
 
 type repliesLoadedMsg struct {
-	posts []domain.Post
-	err   error
-	gen   uint64
+	posts      []domain.Post
+	nextCursor string
+	err        error
+	gen        uint64
+	append     bool
 }
 
 type likeToggledMsg struct {
 	postID string
 	liked  bool
 	err    error
@@ -657,20 +695,20 @@ func (m Model) loadTimeline() tea.Cmd {
 	return func() tea.Msg {
 		posts, err := m.loader.LoadHomeTimeline(context.Background())
 		return timelineLoadedMsg{posts: posts, err: err}
 	}
 }
 
-func (m Model) loadReplies(postID string, gen uint64) tea.Cmd {
+func (m Model) loadReplies(postID, cursor string, gen uint64, appendPage bool) tea.Cmd {
 	if m.repliesLoader == nil {
 		return nil
 	}
 	loader := m.repliesLoader
 	return func() tea.Msg {
-		posts, err := loader.LoadReplies(context.Background(), postID)
-		return repliesLoadedMsg{posts: posts, err: err, gen: gen}
+		posts, nextCursor, err := loader.LoadReplies(context.Background(), postID, cursor)
+		return repliesLoadedMsg{posts: posts, nextCursor: nextCursor, err: err, gen: gen, append: appendPage}
 	}
 }
 
 func (m Model) toggleLike(postID string, liked bool) tea.Cmd {
 	return func() tea.Msg {
 		err := m.likeToggler.ToggleLike(context.Background(), postID, liked)
@@ -708,12 +746,13 @@ func (m Model) expireSession() Model {
 	m.media = nil
 	m.detailScroll = 0
 	m.replies = nil
 	m.repliesLoading = false
 	m.repliesReady = false
 	m.repliesErr = nil
+	m.repliesCursor = ""
 	m.repliesGen++
 	m.loadErr = nil
 	m.likeErr = nil
 	m.urlErr = nil
 	m.likePending = false
 	m.expired = true
