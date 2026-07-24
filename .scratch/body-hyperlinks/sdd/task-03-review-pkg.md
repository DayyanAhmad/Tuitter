# Review Task 03
BASE e1e9015
HEAD 4db9fa6d0f56858b1595c2bec85638ff9d686f64
4db9fa6 feat(ui): add u picker for body link targets
 internal/ui/link_picker.go      |  59 ++++++++++++
 internal/ui/link_picker_test.go | 198 ++++++++++++++++++++++++++++++++++++++++
 internal/ui/model.go            |  46 +++++++++-
 3 files changed, 299 insertions(+), 4 deletions(-)
diff --git a/internal/ui/link_picker.go b/internal/ui/link_picker.go
new file mode 100644
index 0000000..1e15dc6
--- /dev/null
+++ b/internal/ui/link_picker.go
@@ -0,0 +1,59 @@
+package ui
+
+import (
+	"errors"
+	"fmt"
+	"strings"
+
+	tea "github.com/charmbracelet/bubbletea"
+	"github.com/local/xeeting/internal/domain"
+)
+
+// pickableBodyLinks returns non-MediaTail body links for the u picker.
+func pickableBodyLinks(post domain.Post) []domain.BodyLink {
+	out := make([]domain.BodyLink, 0, len(post.Links))
+	for _, link := range post.Links {
+		if link.MediaTail {
+			continue
+		}
+		out = append(out, link)
+	}
+	return out
+}
+
+func (m Model) linkPickerText() string {
+	var b strings.Builder
+	b.WriteString("body links\n\n")
+	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
+		b.WriteString("No body links\n")
+		return b.String()
+	}
+	links := pickableBodyLinks(m.posts[m.focus])
+	if len(links) == 0 {
+		b.WriteString("No body links\n")
+		return b.String()
+	}
+	for i, link := range links {
+		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, linkLabel(link)))
+	}
+	return b.String()
+}
+
+func (m Model) runOpenBodyLink(raw string) (tea.Model, tea.Cmd) {
+	target := strings.TrimSpace(raw)
+	if target == "" {
+		m.urlErr = errors.New("body link has no target URL")
+		m.linkPicker = false
+		return m, nil
+	}
+	if m.urlActions.open == nil {
+		m.urlErr = errors.New("Post URL action is unavailable")
+		m.linkPicker = false
+		return m, nil
+	}
+	m.urlErr = nil
+	m.linkPicker = false
+	return m, func() tea.Msg {
+		return urlActionedMsg{err: m.urlActions.open(target)}
+	}
+}
diff --git a/internal/ui/link_picker_test.go b/internal/ui/link_picker_test.go
new file mode 100644
index 0000000..6468a88
--- /dev/null
+++ b/internal/ui/link_picker_test.go
@@ -0,0 +1,198 @@
+package ui
+
+import (
+	"strings"
+	"testing"
+
+	tea "github.com/charmbracelet/bubbletea"
+	"github.com/local/xeeting/internal/domain"
+)
+
+func TestUPickerListsBodyLinks(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID:   "1",
+		Text: "See https://t.co/a and https://t.co/b",
+		URL:  "https://x.com/a/status/1",
+		Links: []domain.BodyLink{
+			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
+			{URL: "https://t.co/b", Display: "example.com", Target: "https://example.com/x", Start: 24, End: 39},
+		},
+	}})
+
+	updated, _ := model.Update(key("u"))
+	model = updated.(Model)
+	view := model.View()
+
+	for _, want := range []string{"1. kero.sh", "2. example.com"} {
+		if !strings.Contains(view, want) {
+			t.Fatalf("picker View missing %q:\n%s", want, view)
+		}
+	}
+}
+
+func TestUPickerEmptyWhenNoBodyLinks(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID:   "1",
+		Text: "plain text only",
+		URL:  "https://x.com/a/status/1",
+	}})
+
+	updated, _ := model.Update(key("u"))
+	model = updated.(Model)
+	view := model.View()
+
+	if !strings.Contains(view, "No body links") {
+		t.Fatalf("empty picker should show No body links:\n%s", view)
+	}
+}
+
+func TestUPickerNumberOpensTarget(t *testing.T) {
+	var opened string
+	model := NewModel([]domain.Post{{
+		ID:   "1",
+		Text: "See https://t.co/a",
+		URL:  "https://x.com/a/status/1",
+		Links: []domain.BodyLink{
+			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
+		},
+	}})
+	model.urlActions.open = func(url string) error {
+		opened = url
+		return nil
+	}
+
+	updated, _ := model.Update(key("u"))
+	model = updated.(Model)
+
+	updated, action := model.Update(key("1"))
+	if action == nil {
+		t.Fatal("digit 1 returned no open action")
+	}
+	updated, _ = updated.Update(action())
+	model = updated.(Model)
+
+	if opened != "https://kero.sh/docs" {
+		t.Fatalf("opened = %q, want body link Target", opened)
+	}
+	if model.urlErr != nil {
+		t.Fatalf("urlErr = %v, want nil", model.urlErr)
+	}
+}
+
+func TestUPickerOmitsMediaTail(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID:        "1",
+		Text:      "Photo https://t.co/body https://t.co/media",
+		URL:       "https://x.com/a/status/1",
+		MediaURLs: []string{"https://pbs.twimg.com/media/x.jpg"},
+		Links: []domain.BodyLink{
+			{URL: "https://t.co/body", Display: "kero.sh", Target: "https://kero.sh/", Start: 6, End: 23},
+			{URL: "https://t.co/media", Display: "pic.twitter.com/x", Target: "https://pic.twitter.com/x", Start: 24, End: 42, MediaTail: true},
+		},
+	}})
+
+	updated, _ := model.Update(key("u"))
+	model = updated.(Model)
+	view := model.View()
+
+	if !strings.Contains(view, "1. kero.sh") {
+		t.Fatalf("picker should list non-MediaTail link:\n%s", view)
+	}
+	if strings.Contains(view, "1. pic.twitter.com") || strings.Contains(view, "2. pic.twitter.com") {
+		t.Fatalf("picker should omit MediaTail:\n%s", view)
+	}
+}
+
+func TestUPickerWorksOnDetailOriginal(t *testing.T) {
+	var opened string
+	model := NewModel([]domain.Post{{
+		ID:   "1",
+		Text: "See https://t.co/a",
+		URL:  "https://x.com/a/status/1",
+		Links: []domain.BodyLink{
+			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
+		},
+	}})
+	model.urlActions.open = func(url string) error {
+		opened = url
+		return nil
+	}
+
+	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	if model.mode != modeDetail {
+		t.Fatal("expected Detail mode")
+	}
+
+	updated, _ = model.Update(key("u"))
+	model = updated.(Model)
+	if !strings.Contains(model.View(), "1. kero.sh") {
+		t.Fatalf("Detail picker missing link:\n%s", model.View())
+	}
+
+	updated, action := model.Update(key("1"))
+	if action == nil {
+		t.Fatal("digit 1 returned no open action")
+	}
+	updated, _ = updated.Update(action())
+	model = updated.(Model)
+
+	if opened != "https://kero.sh/docs" {
+		t.Fatalf("opened = %q, want body link Target", opened)
+	}
+}
+
+func TestHelpMentionsULinkPicker(t *testing.T) {
+	model := NewModel(nil)
+
+	updated, _ := model.Update(key("?"))
+	model = updated.(Model)
+	help := model.helpText()
+	if !strings.Contains(help, "u") || !strings.Contains(strings.ToLower(help), "body link") {
+		t.Fatalf("Timeline help should mention u / body links:\n%s", help)
+	}
+
+	model = NewModel([]domain.Post{{ID: "1", Text: "x", URL: "https://x.com/a/status/1"}})
+	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	updated, _ = model.Update(key("?"))
+	model = updated.(Model)
+	help = model.helpText()
+	if !strings.Contains(help, "u") || !strings.Contains(strings.ToLower(help), "body link") {
+		t.Fatalf("Detail help should mention u / body links:\n%s", help)
+	}
+}
+
+func TestOYStayPostPermalinkWithBodyLinks(t *testing.T) {
+	var opened, copied string
+	model := NewModel([]domain.Post{{
+		ID:   "1",
+		Text: "See https://t.co/a",
+		URL:  "https://x.com/focused/status/2",
+		Links: []domain.BodyLink{
+			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
+		},
+	}})
+	model.urlActions.open = func(url string) error {
+		opened = url
+		return nil
+	}
+	model.urlActions.copy = func(url string) error {
+		copied = url
+		return nil
+	}
+
+	updated, action := model.Update(key("o"))
+	updated, _ = updated.Update(action())
+	model = updated.(Model)
+	if opened != "https://x.com/focused/status/2" {
+		t.Fatalf("o opened = %q, want Post permalink", opened)
+	}
+
+	updated, action = model.Update(key("y"))
+	updated, _ = updated.Update(action())
+	model = updated.(Model)
+	if copied != "https://x.com/focused/status/2" {
+		t.Fatalf("y copied = %q, want Post permalink", copied)
+	}
+}
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 22afa1b..61767f6 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -81,12 +81,13 @@ const (
 type Model struct {
 	posts          []domain.Post
 	focus          int
 	mode           viewMode
 	mediaIndex     int // Detail carousel index for the Focused Post
 	help           bool
+	linkPicker     bool // u overlay listing Focused/Detail Post body links
 	loader         TimelineLoader
 	likeToggler    LikeToggler
 	repliesLoader  RepliesLoader
 	fetcher        mediaFetcher
 	seedKitty      func(transmit, placement string) tea.Cmd
 	urlActions     urlActions
@@ -250,23 +251,56 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		if key.String() == "q" || key.String() == "ctrl+c" {
 			return m, tea.Quit
 		}
 		return m, nil
 	}
 
+	if m.linkPicker {
+		switch key.String() {
+		case "q", "ctrl+c":
+			return m, tea.Quit
+		case "esc", "u":
+			m.linkPicker = false
+			return m, nil
+		case "?":
+			m.linkPicker = false
+			m.help = true
+			return m, nil
+		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
+			n := int(key.String()[0] - '0')
+			if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
+				m.linkPicker = false
+				return m, nil
+			}
+			links := pickableBodyLinks(m.posts[m.focus])
+			if n < 1 || n > len(links) {
+				return m, nil
+			}
+			return m.runOpenBodyLink(links[n-1].Target)
+		default:
+			return m, nil
+		}
+	}
+
 	switch key.String() {
 	case "q", "ctrl+c":
 		return m, tea.Quit
 	case "?":
 		m.help = !m.help
+	case "u":
+		if len(m.posts) > 0 {
+			m.help = false
+			m.linkPicker = true
+		}
 	case "enter":
 		if m.mode == modeTimeline && len(m.posts) > 0 {
 			m.mode = modeDetail
 			m.mediaIndex = 0
 			m.media = nil
 			m.detailScroll = 0
+			m.linkPicker = false
 			m.replies = nil
 			m.repliesLoading = m.repliesLoader != nil
 			m.repliesReady = false
 			m.repliesErr = nil
 			m.repliesCursor = ""
 			m.repliesGen++
@@ -279,12 +313,13 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 	case "esc":
 		if m.mode == modeDetail {
 			m.mode = modeTimeline
 			m.mediaIndex = 0
 			m.media = nil
 			m.detailScroll = 0
+			m.linkPicker = false
 			m.replies = nil
 			m.repliesLoading = false
 			m.repliesReady = false
 			m.repliesErr = nil
 			m.repliesCursor = ""
 			m.repliesGen++
@@ -420,16 +455,18 @@ func (m Model) chromeTop() string {
 		top.WriteString(errorStyle.Render("Could not use Post URL: " + m.urlErr.Error()))
 		top.WriteString("\n\n")
 	}
 	return top.String()
 }
 
-// footerBlock is the help overlay (if open) plus the status footer.
+// footerBlock is the help / link-picker overlay (if open) plus the status footer.
 func (m Model) footerBlock() string {
 	footer := footerStyle.Render(m.footerText())
-	if m.help {
+	if m.linkPicker {
+		footer = helpStyle.Render(m.linkPickerText()) + "\n" + footer
+	} else if m.help {
 		footer = helpStyle.Render(m.helpText()) + "\n" + footer
 	}
 	return footer
 }
 
 // detailContentAvail is how many terminal lines Detail content may occupy.
@@ -483,15 +520,15 @@ func (m Model) footerText() string {
 	}
 	return "0/0  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit"
 }
 
 func (m Model) helpText() string {
 	if m.mode == modeDetail {
-		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nm      load more replies\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
+		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nm      load more replies\nn / p  next/previous Media\nl      like/unlike Post\nu      list body links\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
 	}
-	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
+	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\nu      list body links\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
 }
 
 func (m Model) detailView() string {
 	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
 		return metaStyle.Render("No Post")
 	}
@@ -775,12 +812,13 @@ func (m Model) expireSession() Model {
 	m.posts = nil
 	m.focus = 0
 	m.mode = modeTimeline
 	m.mediaIndex = 0
 	m.media = nil
 	m.detailScroll = 0
+	m.linkPicker = false
 	m.replies = nil
 	m.repliesLoading = false
 	m.repliesReady = false
 	m.repliesErr = nil
 	m.repliesCursor = ""
 	m.repliesGen++
