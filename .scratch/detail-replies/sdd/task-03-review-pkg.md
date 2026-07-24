# Review Task 03
BASE 8a2fbe8e7a43a7a941287f883ae7b25397153397
HEAD e0bd3078552d845fb919839ecb094388f1c28837
e0bd307 feat(ui): scroll whole Detail page with j/k
 internal/ui/detail_test.go | 223 +++++++++++++++++++++++++++++++++++++++++++++
 internal/ui/model.go       |  94 +++++++++++++++++--
 2 files changed, 310 insertions(+), 7 deletions(-)
diff --git a/internal/ui/detail_test.go b/internal/ui/detail_test.go
index a5bb5eb..c26e8a0 100644
--- a/internal/ui/detail_test.go
+++ b/internal/ui/detail_test.go
@@ -79,16 +79,239 @@ func TestDetailIgnoresJKFocusMove(t *testing.T) {
 	model = updated.(Model)
 	updated, _ = model.Update(key("j"))
 	model = updated.(Model)
 	if model.focus != 0 {
 		t.Fatalf("focus moved in Detail: %d", model.focus)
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
 		MediaURLs: []string{"https://a/1.jpg"},
 	}}, nil, fakeLikeToggler{})
 
 	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
 	model = updated.(Model)
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 50536eb..53284e5 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -96,16 +96,17 @@ type Model struct {
 	mediaGen       uint64
 	nextImageID    uint32
 	media          map[string]activeMedia
 	replies        []domain.Post
 	repliesLoading bool
 	repliesReady   bool
 	repliesErr     error
 	repliesGen     uint64
+	detailScroll   int // line offset into Detail content (Post + replies)
 }
 
 // NewModel creates a Reader with Focus on the first Post.
 func NewModel(posts []domain.Post) Model {
 	return Model{
 		posts:       posts,
 		urlActions:  defaultURLActions(),
 		seedKitty:   defaultSeedKitty,
@@ -148,16 +149,17 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 			m.loadErr = loaded.err
 			return m, nil
 		}
 		m.posts = loaded.posts
 		m.focus = 0
 		m.mediaIndex = 0
 		m.mode = modeTimeline
 		m.media = nil
+		m.detailScroll = 0
 		m.replies = nil
 		m.repliesLoading = false
 		m.repliesReady = false
 		m.repliesErr = nil
 		m.repliesGen++
 		m.loadErr = nil
 		return m.reloadMediaFresh()
 	}
@@ -243,32 +245,34 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		return m, tea.Quit
 	case "?":
 		m.help = !m.help
 	case "enter":
 		if m.mode == modeTimeline && len(m.posts) > 0 {
 			m.mode = modeDetail
 			m.mediaIndex = 0
 			m.media = nil
+			m.detailScroll = 0
 			m.replies = nil
 			m.repliesLoading = m.repliesLoader != nil
 			m.repliesReady = false
 			m.repliesErr = nil
 			m.repliesGen++
 			gen := m.repliesGen
 			postID := m.posts[m.focus].ID
 			var mediaCmd tea.Cmd
 			m, mediaCmd = m.reloadMediaFresh()
 			return m, tea.Batch(mediaCmd, m.loadReplies(postID, gen))
 		}
 	case "esc":
 		if m.mode == modeDetail {
 			m.mode = modeTimeline
 			m.mediaIndex = 0
 			m.media = nil
+			m.detailScroll = 0
 			m.replies = nil
 			m.repliesLoading = false
 			m.repliesReady = false
 			m.repliesErr = nil
 			m.repliesGen++
 			return m.reloadMediaFresh()
 		}
 	case "n":
@@ -279,21 +283,31 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		}
 	case "p":
 		if m.mode == modeDetail {
 			m.cycleMedia(-1)
 			m.media = nil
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
 		}
 	case "r":
 		if m.mode == modeTimeline && m.loader != nil {
 			return m, m.loadTimeline()
 		}
@@ -357,32 +371,40 @@ func (m Model) View() string {
 		top.WriteString(errorStyle.Render("Could not update Like: " + m.likeErr.Error()))
 		top.WriteString("\n\n")
 	}
 	if m.urlErr != nil {
 		top.WriteString(errorStyle.Render("Could not use Post URL: " + m.urlErr.Error()))
 		top.WriteString("\n\n")
 	}
 
+	footer := footerStyle.Render(m.footerText())
+	if m.help {
+		footer = helpStyle.Render(m.helpText()) + "\n" + footer
+	}
+
 	if m.mode == modeDetail {
-		top.WriteString(m.detailView())
+		avail := 0
+		if m.height > 0 {
+			avail = m.height - lipgloss.Height(top.String()) - lipgloss.Height(footer) + 1
+			if avail < 1 {
+				avail = 1
+			}
+		}
+		top.WriteString(m.windowedDetailView(avail))
 	} else {
 		start, end := m.visibleRange()
 		for index := start; index < end; index++ {
 			top.WriteString(m.postView(m.posts[index], index == m.focus))
 			if index < end-1 {
 				top.WriteString("\n\n")
 			}
 		}
 	}
 
-	footer := footerStyle.Render(m.footerText())
-	if m.help {
-		footer = helpStyle.Render(m.helpText()) + "\n" + footer
-	}
 	return m.pinFooter(top.String(), footer)
 }
 
 // pinFooter pads the main content so the footer sits on the last terminal row(s).
 func (m Model) pinFooter(top, footer string) string {
 	if footer == "" {
 		return top + "\n"
 	}
@@ -403,40 +425,97 @@ func (m Model) footerText() string {
 	if m.mode == modeDetail {
 		media := "0/0"
 		if len(m.posts) > 0 {
 			n := len(m.posts[m.focus].MediaURLs)
 			if n > 0 {
 				media = fmt.Sprintf("%d/%d", m.mediaIndex+1, n)
 			}
 		}
-		return fmt.Sprintf("%s  ·  n/p media  ·  l like  ·  o open  ·  y copy  ·  esc back  ·  ? help  ·  q quit", media)
+		return fmt.Sprintf("%s  ·  j/k scroll  ·  n/p media  ·  l like  ·  o open  ·  y copy  ·  esc back  ·  ? help  ·  q quit", media)
 	}
 	if len(m.posts) > 0 {
 		return fmt.Sprintf("%d/%d  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit", m.focus+1, len(m.posts))
 	}
 	return "0/0  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit"
 }
 
 func (m Model) helpText() string {
 	if m.mode == modeDetail {
-		return "detail keys\n\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
+		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
 	}
 	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
 }
 
 func (m Model) detailView() string {
 	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
 		return metaStyle.Render("No Post")
 	}
 	view := m.postView(m.posts[m.focus], true)
 	view += "\n\n" + m.repliesSection()
 	return view
 }
 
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
+	content := m.detailView()
+	lines := strings.Split(content, "\n")
+	footer := footerStyle.Render(m.footerText())
+	if m.help {
+		footer = helpStyle.Render(m.helpText()) + "\n" + footer
+	}
+	chrome := brandStyle.Render("tuitter") + "\n" + viewStyle.Render("detail") + "\n\n"
+	avail := m.height - lipgloss.Height(chrome) - lipgloss.Height(footer) + 1
+	if avail < 1 {
+		avail = 1
+	}
+	maxScroll := len(lines) - avail
+	if maxScroll < 0 {
+		maxScroll = 0
+	}
+	if m.detailScroll > maxScroll {
+		m.detailScroll = maxScroll
+	}
+}
+
 func (m Model) repliesSection() string {
 	if m.repliesLoading {
 		return metaStyle.Render("  Loading replies…")
 	}
 	if m.repliesErr != nil {
 		return errorStyle.Render("  Could not load replies: " + m.repliesErr.Error())
 	}
 	if !m.repliesReady {
@@ -613,16 +692,17 @@ func (m Model) runURLAction(action func(string) error) (tea.Model, tea.Cmd) {
 }
 
 func (m Model) expireSession() Model {
 	m.posts = nil
 	m.focus = 0
 	m.mode = modeTimeline
 	m.mediaIndex = 0
 	m.media = nil
+	m.detailScroll = 0
 	m.replies = nil
 	m.repliesLoading = false
 	m.repliesReady = false
 	m.repliesErr = nil
 	m.repliesGen++
 	m.loadErr = nil
 	m.likeErr = nil
 	m.urlErr = nil
