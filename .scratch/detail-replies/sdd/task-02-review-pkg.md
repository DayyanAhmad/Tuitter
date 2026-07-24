# Review Task 02
BASE 66f2b707e3e2ed6a8a340be797119f6917555e62
HEAD ac4e50854f879b24376a7bcb9ac7c52bd8763239
ac4e508 feat(ui): handle empty, error, expiry, and stale Detail replies
 internal/ui/detail_test.go | 133 +++++++++++++++++++++++++++++++++++++++++++++
 internal/ui/model.go       |  23 +++++++-
 2 files changed, 154 insertions(+), 2 deletions(-)
diff --git a/internal/ui/detail_test.go b/internal/ui/detail_test.go
index 55da557..86be778 100644
--- a/internal/ui/detail_test.go
+++ b/internal/ui/detail_test.go
@@ -1,17 +1,19 @@
 package ui
 
 import (
 	"context"
+	"errors"
 	"strings"
 	"testing"
 
 	tea "github.com/charmbracelet/bubbletea"
 	"github.com/local/xeeting/internal/domain"
+	"github.com/local/xeeting/internal/xclient"
 )
 
 func TestEnterOpensDetailEscReturnsToTimeline(t *testing.T) {
 	model := NewModel([]domain.Post{
 		{ID: "1", DisplayName: "A", Handle: "@a", Text: "hello", MediaURLs: []string{"https://example.com/1.jpg"}},
 	})
 
 	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
@@ -199,16 +201,147 @@ func TestEnterShowsPostThenLoadingThenReplies(t *testing.T) {
 		t.Fatalf("reply engagement missing:\n%s", view)
 	}
 	// Reply Media must stay text-only (no Kitty placeholder path for replies).
 	if strings.Contains(view, "U+") || strings.Contains(view, "\x1b_G") {
 		t.Fatalf("reply rows must not render Kitty Media:\n%s", view)
 	}
 }
 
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
 // execCmd runs a Cmd, expanding BatchMsg until a concrete Msg is returned.
 func execCmd(cmd tea.Cmd) tea.Msg {
 	if cmd == nil {
 		return nil
 	}
 	msg := cmd()
 	for {
 		batch, ok := msg.(tea.BatchMsg)
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 4ed411f..8f94b57 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -93,16 +93,18 @@ type Model struct {
 	expired        bool
 	width          int
 	height         int
 	mediaGen       uint64
 	nextImageID    uint32
 	media          map[string]activeMedia
 	replies        []domain.Post
 	repliesLoading bool
+	repliesReady   bool
+	repliesErr     error
 	repliesGen     uint64
 }
 
 // NewModel creates a Reader with Focus on the first Post.
 func NewModel(posts []domain.Post) Model {
 	return Model{
 		posts:       posts,
 		urlActions:  defaultURLActions(),
@@ -148,16 +150,18 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		}
 		m.posts = loaded.posts
 		m.focus = 0
 		m.mediaIndex = 0
 		m.mode = modeTimeline
 		m.media = nil
 		m.replies = nil
 		m.repliesLoading = false
+		m.repliesReady = false
+		m.repliesErr = nil
 		m.repliesGen++
 		m.loadErr = nil
 		return m.reloadMediaFresh()
 	}
 
 	if ready, ok := msg.(mediaReadyMsg); ok {
 		return m.applyMediaReady(ready)
 	}
@@ -197,21 +201,24 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		if loaded.gen != m.repliesGen {
 			return m, nil
 		}
 		if errors.Is(loaded.err, xclient.ErrSessionExpired) {
 			return m.expireSession(), tea.Quit
 		}
 		m.repliesLoading = false
 		if loaded.err != nil {
-			// Task 02 covers empty/error UI; keep replies empty on failure for now.
 			m.replies = nil
+			m.repliesErr = loaded.err
+			m.repliesReady = true
 			return m, nil
 		}
+		m.repliesErr = nil
 		m.replies = loaded.posts
+		m.repliesReady = true
 		return m, nil
 	}
 
 	if size, ok := msg.(tea.WindowSizeMsg); ok {
 		m.width = size.Width
 		m.height = size.Height
 		m.media = nil
 		return m.reloadMediaFresh()
@@ -236,30 +243,34 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		m.help = !m.help
 	case "enter":
 		if m.mode == modeTimeline && len(m.posts) > 0 {
 			m.mode = modeDetail
 			m.mediaIndex = 0
 			m.media = nil
 			m.replies = nil
 			m.repliesLoading = m.repliesLoader != nil
+			m.repliesReady = false
+			m.repliesErr = nil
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
 			m.replies = nil
 			m.repliesLoading = false
+			m.repliesReady = false
+			m.repliesErr = nil
 			m.repliesGen++
 			return m.reloadMediaFresh()
 		}
 	case "n":
 		if m.mode == modeDetail {
 			m.cycleMedia(1)
 			m.media = nil
 			return m.reloadMediaFresh()
@@ -418,19 +429,25 @@ func (m Model) detailView() string {
 	view += "\n\n" + m.repliesSection()
 	return view
 }
 
 func (m Model) repliesSection() string {
 	if m.repliesLoading {
 		return metaStyle.Render("  Loading replies…")
 	}
-	if len(m.replies) == 0 {
+	if m.repliesErr != nil {
+		return errorStyle.Render("  Could not load replies: " + m.repliesErr.Error())
+	}
+	if !m.repliesReady {
 		return ""
 	}
+	if len(m.replies) == 0 {
+		return metaStyle.Render("  No replies")
+	}
 	var b strings.Builder
 	for i, reply := range m.replies {
 		if i > 0 {
 			b.WriteString("\n\n")
 		}
 		b.WriteString(m.replyRowView(reply))
 	}
 	return b.String()
@@ -596,16 +613,18 @@ func (m Model) runURLAction(action func(string) error) (tea.Model, tea.Cmd) {
 func (m Model) expireSession() Model {
 	m.posts = nil
 	m.focus = 0
 	m.mode = modeTimeline
 	m.mediaIndex = 0
 	m.media = nil
 	m.replies = nil
 	m.repliesLoading = false
+	m.repliesReady = false
+	m.repliesErr = nil
 	m.repliesGen++
 	m.loadErr = nil
 	m.likeErr = nil
 	m.urlErr = nil
 	m.likePending = false
 	m.expired = true
 	return m
 }
