# Final body-hyperlinks
BASE 3014372
HEAD ea991aed64d5baf8f4a5feff3042405b5003fe94
ea991ae docs: ADR and glossary for body hyperlinks
4db9fa6 feat(ui): add u picker for body link targets
e1e9015 test(ui): force mid-label wrap for OSC 8 integrity
b8b2d61 feat(ui): wrap body link labels in OSC 8 hyperlinks
ced4e90 feat: substitute entity display URLs in post bodies
 .scratch/body-hyperlinks/sdd/task-01-report.md     |  96 ++++++
 .scratch/body-hyperlinks/sdd/task-04-report.md     |  40 +++
 CONTEXT.md                                         |   6 +-
 docs/adr/0016-body-hyperlinks.md                   |   7 +
 internal/domain/post.go                            |  15 +-
 internal/ui/body_links_test.go                     | 331 +++++++++++++++++++++
 internal/ui/body_render.go                         |  73 +++++
 internal/ui/link_picker.go                         |  59 ++++
 internal/ui/link_picker_test.go                    | 198 ++++++++++++
 internal/ui/media_render.go                        |   9 +-
 internal/ui/model.go                               |  64 +++-
 internal/xclient/client.go                         |  59 +++-
 internal/xclient/client_test.go                    |  65 ++++
 .../xclient/testdata/home_timeline_with_urls.json  | 109 +++++++
 14 files changed, 1110 insertions(+), 21 deletions(-)
diff --git a/.scratch/body-hyperlinks/sdd/task-01-report.md b/.scratch/body-hyperlinks/sdd/task-01-report.md
new file mode 100644
index 0000000..fa547f2
--- /dev/null
+++ b/.scratch/body-hyperlinks/sdd/task-01-report.md
@@ -0,0 +1,96 @@
+# Task 01 Report — Entity links + display substitution
+
+**Status:** DONE  
+**Branch:** `feat/body-hyperlinks` (not pushed)  
+**Commit:** `70bf4d9` feat: substitute entity display URLs in post bodies  
+(hash may shift if report is amended; trust `git log -1` on the branch)
+
+## TDD evidence
+
+### RED (tests before implementation)
+
+```
+go test ./internal/xclient/ -run 'TestLoadHomeTimelineMapsURLEntities' -count=1
+
+# github.com/local/xeeting/internal/xclient [github.com/local/xeeting/internal/xclient.test]
+internal/xclient/client_test.go:118:16: linked.Links undefined (type domain.Post has no field or method Links)
+...
+FAIL	github.com/local/xeeting/internal/xclient [build failed]
+
+go test ./internal/ui/ -run 'TestTimelineBodySubstitutes|TestTimelineOmitsMediaTail|TestDetailAndReplyBodies' -count=1
+
+# github.com/local/xeeting/internal/ui [github.com/local/xeeting/internal/ui.test]
+internal/ui/body_links_test.go:23:19: undefined: domain.BodyLink
+internal/ui/body_links_test.go:41:12: undefined: linkStyle
+...
+FAIL	github.com/local/xeeting/internal/ui [build failed]
+```
+
+### GREEN (after implementation)
+
+```
+go test ./internal/xclient/ -run 'TestLoadHomeTimelineMapsURLEntities' -count=1
+ok  	github.com/local/xeeting/internal/xclient
+
+go test ./internal/ui/ -run 'TestTimelineBodySubstitutes|TestTimelineOmitsMediaTail|TestDetailAndReplyBodies' -count=1
+ok  	github.com/local/xeeting/internal/ui
+
+go test ./... -count=1
+ok  	github.com/local/xeeting/internal/app
+ok  	github.com/local/xeeting/internal/kittyimg
+ok  	github.com/local/xeeting/internal/session
+ok  	github.com/local/xeeting/internal/ui
+ok  	github.com/local/xeeting/internal/xclient
+```
+
+## What changed
+
+### `internal/domain/post.go`
+- Added `BodyLink` (URL/Display/Target/Start/End/MediaTail) and `Post.Links`.
+
+### `internal/xclient/client.go` + `testdata/home_timeline_with_urls.json`
+- Parse `legacy.entities.urls` and media `url` from `extended_entities`.
+- Map entities → `Post.Links`; mark MediaTail when short URL matches media or last entity looks like a photo card.
+- Skip entity mapping when `note_tweet` replaced `full_text` (indices would be wrong).
+
+### `internal/ui/body_render.go` + `model.go` + `media_render.go`
+- Shared `styledPostBody` / `applyBodyLinks`: UTF-16 span substitute → `display_url`, `linkStyle` (blue + underline), omit MediaTail when Media shown.
+- Timeline `postBody`, wide `timelineMediaCard`, Detail original, and reply rows all use that path.
+- No OSC 8, no `u` picker.
+
+### Tests
+- xclient fixture: entities → link fields + MediaTail.
+- UI View: display substitution + style; media-tail omit; Detail + reply shared path.
+
+## Acceptance criteria
+
+| Criterion | Met |
+| --- | --- |
+| X client maps entities.urls onto Post | ✅ |
+| Bodies substitute display labels for t.co | ✅ |
+| Link styling distinct from body text | ✅ |
+| Media-card trailing URL omitted when Media shown | ✅ |
+| Timeline + Detail + reply rows share body path | ✅ |
+| Fixture + View tests cover substitution and omit | ✅ |
+| No OSC 8 / no `u` picker | ✅ |
+
+## Out of scope (deferred)
+
+- OSC 8 clickable hyperlinks
+- `u` picker
+- Docs ADR / help text
+
+## Self-review
+
+**Strengths**
+- Clear domain shape ready for later OSC/`u` (Target kept).
+- Shared render path avoids Timeline/Detail/reply drift.
+
+**Concerns**
+- Media-only t.co that appears solely under `extended_entities.media` (not also in `entities.urls`) is not yet added as an omit span — common when the media short URL is duplicated in both; edge case if only on media.
+- Entity indices skipped entirely when note_tweet overrides text; note_tweet `entity_set` not mapped yet.
+
+## Follow-ups
+
+- Task 02+: OSC 8 wrapper around styled labels.
+- Task later: `u` picker using `Post.Links` targets.
diff --git a/.scratch/body-hyperlinks/sdd/task-04-report.md b/.scratch/body-hyperlinks/sdd/task-04-report.md
new file mode 100644
index 0000000..c9fda13
--- /dev/null
+++ b/.scratch/body-hyperlinks/sdd/task-04-report.md
@@ -0,0 +1,40 @@
+# Task 04 Report — Docs / ADR polish
+
+**Status:** DONE  
+**Branch:** `feat/body-hyperlinks` (not pushed)  
+**Commit:** `47b087f` docs: ADR and glossary for body hyperlinks  
+(hash may shift if report is amended; trust `git log -1` on the branch)
+
+## TDD evidence
+
+n/a — docs only; no behavior change.
+
+## What changed
+
+### `docs/adr/0016-body-hyperlinks.md`
+- Short ADR: entity-backed body links, `display_url` + OSC 8, `u` picker, `o`/`y` = Post URL (ADR 0008), entities only, media-tail omit.
+
+### `CONTEXT.md`
+- Clarified **Post URL** as `o`/`y` permalink only (not in-body).
+- Added **Body link** glossary entry (display label + expanded target; OSC 8; `u`).
+
+## Acceptance criteria
+
+| Criterion | Met |
+| --- | --- |
+| ADR after highest existing (0016) | ✅ |
+| Covers entities, display_url, OSC 8, `u`, `o`/`y`, entities-only, media-tail | ✅ |
+| CONTEXT distinguishes body links vs Post URL | ✅ |
+| No code behavior changes | ✅ |
+
+## Self-review
+
+**Strengths**
+- Matches existing short ADR voice; points at ADR 0008 for permalink keys.
+
+**Concerns**
+- None for docs scope.
+
+## Follow-ups
+
+- None for this ticket.
diff --git a/CONTEXT.md b/CONTEXT.md
index 8203435..3d4ba5d 100644
--- a/CONTEXT.md
+++ b/CONTEXT.md
@@ -45,9 +45,13 @@ The local encrypted copy of Session cookies on the user's machine, created from
 _Avoid_: Config (too vague), keychain (unless we actually use the OS keychain), env
 
 **Post URL**:
-The canonical https link to a Post on x.com. In v1 the Reader can open it in the browser and/or copy it from Focus.
+The canonical https link to a Post on x.com. In v1 the Reader opens (`o`) or copies (`y`) it from Focus / Detail — not an in-body URL.
 _Avoid_: Permalink, status link, tweet URL
 
+**Body link**:
+An entity-backed URL span inside Post text: short display label (`display_url`) plus expanded target. Rendered with link styling and OSC 8; `u` lists them for keyboard open. Distinct from Post URL.
+_Avoid_: Hyperlink (ok informally), t.co (wire detail), permalink
+
 **Session expiry**:
 When X rejects the Session (cookies dead or unauthorized). v1 stops with a clear error and requires a fresh import into the Session store — it does not keep a silently stale Timeline.
 _Avoid_: Logout, revoke, soft fail
diff --git a/docs/adr/0016-body-hyperlinks.md b/docs/adr/0016-body-hyperlinks.md
new file mode 100644
index 0000000..fd3ef07
--- /dev/null
+++ b/docs/adr/0016-body-hyperlinks.md
@@ -0,0 +1,7 @@
+# Body links use entities, display_url, OSC 8, and `u`
+
+In-body URLs come from GraphQL URL entities mapped onto the Post (`display_url` + expanded target). Timeline, Detail, and reply bodies substitute the short display label, style it as a link, and wrap OSC 8 so Ghostty can open the target. Entities only — no bare-domain guesses. Trailing media-card `t.co` is omitted when that URL is already shown as Media. `u` lists non-MediaTail body links on Focus / Detail original for keyboard open-by-number. `o` / `y` stay Post URL open/copy (ADR 0008).
+
+**Status:** accepted
+
+**Considered Options:** `o`/`y` open first body link · entities + OSC 8 + `u` picker · bare-domain autodetection
diff --git a/internal/domain/post.go b/internal/domain/post.go
index 6a924be..00bb9df 100644
--- a/internal/domain/post.go
+++ b/internal/domain/post.go
@@ -1,5 +1,15 @@
 package domain
 
+// BodyLink is an entity-backed URL span inside Post.Text.
+type BodyLink struct {
+	URL       string // t.co (or other short) URL as it appears in Text
+	Display   string // short label (display_url)
+	Target    string // expanded destination URL
+	Start     int    // UTF-16 start index into Text
+	End       int    // UTF-16 end index into Text
+	MediaTail bool   // trailing Media card URL; omit when Media is shown
+}
+
 // Post is a single item in a Timeline.
 type Post struct {
 	ID           string
@@ -10,6 +20,7 @@ type Post struct {
 	LikeCount    int
 	ReplyCount   int
 	Liked        bool
-	MediaURLs    []string // photo URLs in source order; empty if none
-	URL          string   // Post URL on x.com
+	MediaURLs    []string  // photo URLs in source order; empty if none
+	URL          string    // Post URL on x.com
+	Links        []BodyLink // ordered URL entities from X
 }
diff --git a/internal/ui/body_links_test.go b/internal/ui/body_links_test.go
new file mode 100644
index 0000000..fefb1f5
--- /dev/null
+++ b/internal/ui/body_links_test.go
@@ -0,0 +1,331 @@
+package ui
+
+import (
+	"strings"
+	"testing"
+
+	tea "github.com/charmbracelet/bubbletea"
+	"github.com/charmbracelet/lipgloss"
+	"github.com/charmbracelet/x/ansi"
+	"github.com/local/xeeting/internal/domain"
+	"github.com/muesli/termenv"
+)
+
+// OSC 8 with ST terminator (brief / Ghostty): ESC ] 8 ; ; URL ST … ESC ] 8 ; ; ST
+func osc8Open(url string) string { return "\x1b]8;;" + url + "\x1b\\" }
+func osc8Close() string          { return "\x1b]8;;\x1b\\" }
+
+func assertOSC8Link(t *testing.T, view, target, display string) {
+	t.Helper()
+	open := osc8Open(target)
+	if !strings.Contains(view, open) {
+		t.Fatalf("View missing OSC 8 open for %q:\n%q", target, view)
+	}
+	if !strings.Contains(view, osc8Close()) {
+		t.Fatalf("View missing OSC 8 close:\n%q", view)
+	}
+	// Label must appear after the open for this target (same Post body).
+	idx := strings.Index(view, open)
+	rest := view[idx+len(open):]
+	closeIdx := strings.Index(rest, osc8Close())
+	if closeIdx < 0 {
+		t.Fatalf("View missing OSC 8 close after open for %q:\n%q", target, view)
+	}
+	plainLabel := ansi.Strip(rest[:closeIdx])
+	if !strings.Contains(plainLabel, display) {
+		t.Fatalf("OSC 8 span for %q missing display %q (got %q):\n%q", target, display, plainLabel, view)
+	}
+}
+
+func TestTimelineBodySubstitutesDisplayURLAndStylesLink(t *testing.T) {
+	prev := lipgloss.ColorProfile()
+	lipgloss.SetColorProfile(termenv.TrueColor)
+	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
+
+	model := NewModel([]domain.Post{{
+		ID:          "1",
+		DisplayName: "Linky",
+		Handle:      "@linky",
+		Text:        "Check https://t.co/abc123 please",
+		Links: []domain.BodyLink{{
+			URL:     "https://t.co/abc123",
+			Display: "kero.sh/docs",
+			Target:  "https://kero.sh/docs",
+			Start:   6,
+			End:     25,
+		}},
+	}})
+	model.width = 80
+	model.height = 24
+
+	view := model.View()
+	plain := ansi.Strip(view)
+	if strings.Contains(plain, "t.co/abc123") {
+		t.Fatalf("View still shows t.co:\n%s", plain)
+	}
+	if !strings.Contains(plain, "kero.sh/docs") {
+		t.Fatalf("View missing display_url:\n%s", plain)
+	}
+	styled := linkStyle.Render("kero.sh/docs")
+	if !strings.Contains(view, styled) {
+		t.Fatalf("View missing link styling for display_url:\n%q", view)
+	}
+}
+
+func TestTimelineOmitsMediaTailURLWhenMediaShown(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID:          "1",
+		DisplayName: "Linky",
+		Handle:      "@linky",
+		Text:        "Shot https://t.co/abc123 https://t.co/media99",
+		MediaURLs:   []string{"https://pbs.twimg.com/media/photo.jpg"},
+		Links: []domain.BodyLink{
+			{
+				URL: "https://t.co/abc123", Display: "kero.sh", Target: "https://kero.sh",
+				Start: 5, End: 24,
+			},
+			{
+				URL: "https://t.co/media99", Display: "pic.x.com/media99", Target: "https://x.com/x/status/1/photo/1",
+				Start: 25, End: 44, MediaTail: true,
+			},
+		},
+	}})
+	model.width = 80
+	model.height = 24
+	model.fetcher = nil
+
+	plain := ansi.Strip(model.View())
+	if strings.Contains(plain, "t.co/media99") || strings.Contains(plain, "pic.x.com") {
+		t.Fatalf("View still shows media-tail URL:\n%s", plain)
+	}
+	if strings.Contains(plain, "t.co/abc123") {
+		t.Fatalf("View still shows body t.co:\n%s", plain)
+	}
+	if !strings.Contains(plain, "kero.sh") {
+		t.Fatalf("View missing body display_url:\n%s", plain)
+	}
+}
+
+func TestDetailAndReplyBodiesUseDisplaySubstitution(t *testing.T) {
+	prev := lipgloss.ColorProfile()
+	lipgloss.SetColorProfile(termenv.TrueColor)
+	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
+
+	loader := &fakeRepliesLoader{posts: []domain.Post{{
+		ID:   "r1",
+		Text: "Reply https://t.co/rply99 here",
+		Links: []domain.BodyLink{{
+			URL: "https://t.co/rply99", Display: "example.com", Target: "https://example.com",
+			Start: 6, End: 25,
+		}},
+	}}}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "Original https://t.co/orig11 end",
+		URL: "https://x.com/focal/status/1",
+		Links: []domain.BodyLink{{
+			URL: "https://t.co/orig11", Display: "docs.dev", Target: "https://docs.dev",
+			Start: 9, End: 28,
+		}},
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
+	model.fetcher = nil
+	model.width = 80
+	model.height = 40
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	if cmd != nil {
+		msg := cmd()
+		updated, _ = model.Update(msg)
+		model = updated.(Model)
+	}
+
+	view := model.View()
+	plain := ansi.Strip(view)
+	if strings.Contains(plain, "t.co/orig11") || strings.Contains(plain, "t.co/rply99") {
+		t.Fatalf("Detail still shows t.co:\n%s", plain)
+	}
+	if !strings.Contains(plain, "docs.dev") {
+		t.Fatalf("Detail original missing display_url:\n%s", plain)
+	}
+	if !strings.Contains(plain, "example.com") {
+		t.Fatalf("Detail reply missing display_url:\n%s", plain)
+	}
+	if !strings.Contains(view, linkStyle.Render("docs.dev")) {
+		t.Fatalf("Detail original missing link style:\n%q", view)
+	}
+	if !strings.Contains(view, linkStyle.Render("example.com")) {
+		t.Fatalf("Detail reply missing link style:\n%q", view)
+	}
+}
+
+func TestTimelineBodyWrapsDisplayLabelInOSC8(t *testing.T) {
+	prev := lipgloss.ColorProfile()
+	lipgloss.SetColorProfile(termenv.TrueColor)
+	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
+
+	model := NewModel([]domain.Post{{
+		ID:          "1",
+		DisplayName: "Linky",
+		Handle:      "@linky",
+		Text:        "Check https://t.co/abc123 please",
+		Links: []domain.BodyLink{{
+			URL:     "https://t.co/abc123",
+			Display: "kero.sh/docs",
+			Target:  "https://kero.sh/docs",
+			Start:   6,
+			End:     25,
+		}},
+	}})
+	model.width = 80
+	model.height = 24
+
+	view := model.View()
+	assertOSC8Link(t, view, "https://kero.sh/docs", "kero.sh/docs")
+	styled := linkStyle.Render("kero.sh/docs")
+	if !strings.Contains(view, styled) {
+		t.Fatalf("View missing link styling inside/near OSC 8:\n%q", view)
+	}
+}
+
+func TestTimelineMultipleBodyLinksHaveOSC8(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID:          "1",
+		DisplayName: "Linky",
+		Handle:      "@linky",
+		Text:        "See https://t.co/aaa111 and https://t.co/bbb222 now",
+		Links: []domain.BodyLink{
+			{
+				URL: "https://t.co/aaa111", Display: "one.dev", Target: "https://one.dev/a",
+				Start: 4, End: 23,
+			},
+			{
+				URL: "https://t.co/bbb222", Display: "two.dev", Target: "https://two.dev/b",
+				Start: 28, End: 47,
+			},
+		},
+	}})
+	model.width = 80
+	model.height = 24
+
+	view := model.View()
+	assertOSC8Link(t, view, "https://one.dev/a", "one.dev")
+	assertOSC8Link(t, view, "https://two.dev/b", "two.dev")
+}
+
+func TestWrappedBodyKeepsOSC8SequencesIntact(t *testing.T) {
+	// Long display_url + narrow width force mid-label wrap so OSC open and close
+	// land on different lines; contiguous open/close bytes must still survive.
+	const (
+		display = "example.com/a/very/long/display/label/that/must/wrap"
+		target  = "https://example.com/a/very/long/display/label/that/must/wrap"
+	)
+	model := NewModel([]domain.Post{{
+		ID:          "1",
+		DisplayName: "Wrap",
+		Handle:      "@wrap",
+		Text:        "Go https://t.co/wrap99 end",
+		Links: []domain.BodyLink{{
+			URL: "https://t.co/wrap99", Display: display,
+			Target: target,
+			Start:  3, End: 22,
+		}},
+	}})
+	model.width = 20
+	model.height = 24
+
+	view := model.postView(model.posts[0], false)
+	open := osc8Open(target)
+	closeSeq := osc8Close()
+	if !strings.Contains(view, open) {
+		t.Fatalf("wrapped View corrupted OSC 8 open:\n%q", view)
+	}
+	if !strings.Contains(view, closeSeq) {
+		t.Fatalf("wrapped View missing OSC 8 close:\n%q", view)
+	}
+
+	openIdx := strings.Index(view, open)
+	closeIdx := strings.Index(view[openIdx+len(open):], closeSeq)
+	if closeIdx < 0 {
+		t.Fatalf("wrapped View missing OSC 8 close after open:\n%q", view)
+	}
+	closeAbs := openIdx + len(open) + closeIdx
+	between := view[openIdx+len(open) : closeAbs]
+	if !strings.Contains(between, "\n") {
+		t.Fatalf("expected mid-label wrap (open/close on different lines); span had no newline:\n%q", between)
+	}
+	// Width.Render inserts newlines + left padding across the label; strip those
+	// so the display text is recoverable from the OSC span alone.
+	plainLabel := strings.Join(strings.Fields(ansi.Strip(between)), "")
+	if plainLabel != display {
+		t.Fatalf("ansi.Strip of OSC span want %q, got %q\nview:\n%q", display, plainLabel, view)
+	}
+}
+
+func TestMediaPostKeepsKittyPlaceholdersWithOSC8BodyLinks(t *testing.T) {
+	model := NewModel([]domain.Post{{
+		ID:          "1",
+		DisplayName: "Media",
+		Handle:      "@media",
+		Text:        "Shot https://t.co/abc123 https://t.co/media99",
+		MediaURLs:   []string{"https://pbs.twimg.com/media/photo.jpg"},
+		Links: []domain.BodyLink{
+			{
+				URL: "https://t.co/abc123", Display: "kero.sh", Target: "https://kero.sh",
+				Start: 5, End: 24,
+			},
+			{
+				URL: "https://t.co/media99", Display: "pic.x.com/media99", Target: "https://x.com/x/status/1/photo/1",
+				Start: 25, End: 45, MediaTail: true,
+			},
+		},
+	}})
+	model.width = 80
+	model.height = 40
+	model.fetcher = nil
+	model.media = map[string]activeMedia{
+		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
+	}
+
+	view := model.postView(model.posts[0], true)
+	if !strings.Contains(view, "MEDIA") {
+		t.Fatalf("Media Post missing Kitty placeholders:\n%s", view)
+	}
+	assertOSC8Link(t, view, "https://kero.sh", "kero.sh")
+	if strings.Contains(view, osc8Open("https://x.com/x/status/1/photo/1")) {
+		t.Fatalf("omitted media-tail must not get OSC 8:\n%q", view)
+	}
+}
+
+func TestDetailIndentKeepsOSC8OnOriginalAndReply(t *testing.T) {
+	loader := &fakeRepliesLoader{posts: []domain.Post{{
+		ID:   "r1",
+		Text: "Reply https://t.co/rply99 here",
+		Links: []domain.BodyLink{{
+			URL: "https://t.co/rply99", Display: "example.com", Target: "https://example.com",
+			Start: 6, End: 25,
+		}},
+	}}}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", Text: "Original https://t.co/orig11 end",
+		URL: "https://x.com/focal/status/1",
+		Links: []domain.BodyLink{{
+			URL: "https://t.co/orig11", Display: "docs.dev", Target: "https://docs.dev",
+			Start: 9, End: 28,
+		}},
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
+	model.fetcher = nil
+	model.width = 80
+	model.height = 40
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	if cmd != nil {
+		msg := cmd()
+		updated, _ = model.Update(msg)
+		model = updated.(Model)
+	}
+
+	view := model.View()
+	assertOSC8Link(t, view, "https://docs.dev", "docs.dev")
+	assertOSC8Link(t, view, "https://example.com", "example.com")
+}
diff --git a/internal/ui/body_render.go b/internal/ui/body_render.go
new file mode 100644
index 0000000..44f02bd
--- /dev/null
+++ b/internal/ui/body_render.go
@@ -0,0 +1,73 @@
+package ui
+
+import (
+	"sort"
+	"strings"
+	"unicode/utf16"
+
+	"github.com/charmbracelet/lipgloss"
+	"github.com/local/xeeting/internal/domain"
+)
+
+// osc8 wraps visible text in an OSC 8 hyperlink (ST-terminated) to target URL.
+// Isolated so wrap/layout tests can assert sequences without Kitty APC confusion.
+func osc8(target, visible string) string {
+	if target == "" {
+		return visible
+	}
+	return "\x1b]8;;" + target + "\x1b\\" + visible + "\x1b]8;;\x1b\\"
+}
+
+// applyBodyLinks substitutes display labels for entity URL spans, styles them as
+// links, wraps them in OSC 8 to the expanded target, and omits media-tail URLs
+// when Media is shown. Plain segments use bodyStyle.
+func applyBodyLinks(post domain.Post, bodyStyle, link lipgloss.Style) string {
+	if len(post.Links) == 0 {
+		return bodyStyle.Render(post.Text)
+	}
+
+	links := append([]domain.BodyLink(nil), post.Links...)
+	sort.Slice(links, func(i, j int) bool {
+		return links[i].Start < links[j].Start
+	})
+
+	units := utf16.Encode([]rune(post.Text))
+	mediaShown := len(post.MediaURLs) > 0
+	var b strings.Builder
+	pos := 0
+	for _, linkEnt := range links {
+		if linkEnt.Start < pos || linkEnt.End > len(units) || linkEnt.Start > linkEnt.End {
+			continue
+		}
+		plainEnd := linkEnt.Start
+		omit := linkEnt.MediaTail && mediaShown
+		if omit && plainEnd > pos && units[plainEnd-1] == ' ' {
+			plainEnd--
+		}
+		if plainEnd > pos {
+			b.WriteString(bodyStyle.Render(string(utf16.Decode(units[pos:plainEnd]))))
+		}
+		if !omit {
+			b.WriteString(osc8(linkEnt.Target, link.Render(linkLabel(linkEnt))))
+		}
+		pos = linkEnt.End
+	}
+	if pos < len(units) {
+		b.WriteString(bodyStyle.Render(string(utf16.Decode(units[pos:]))))
+	}
+	return b.String()
+}
+
+func linkLabel(link domain.BodyLink) string {
+	if link.Display != "" {
+		return link.Display
+	}
+	if link.Target != "" {
+		return link.Target
+	}
+	return link.URL
+}
+
+func styledPostBody(post domain.Post) string {
+	return applyBodyLinks(post, textStyle, linkStyle)
+}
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
diff --git a/internal/ui/media_render.go b/internal/ui/media_render.go
index 1bf54a3..3421356 100644
--- a/internal/ui/media_render.go
+++ b/internal/ui/media_render.go
@@ -387,7 +387,8 @@ func joinSideBySide(thumbBlock, bodyBlock string, thumbCols int) string {
 
 func (m Model) timelineMediaCard(thumbBlock, text string, thumbCols, thumbRows int) string {
 	narrowW := m.timelineBodyWidth(thumbCols)
-	narrowRendered := textStyle.Width(narrowW).Render(text)
+	// text is already color-styled (body + links); Width only here.
+	narrowRendered := lipgloss.NewStyle().Width(narrowW).Render(text)
 	narrowLines := strings.Split(narrowRendered, "\n")
 
 	var besideLines []string
@@ -405,7 +406,7 @@ func (m Model) timelineMediaCard(thumbBlock, text string, thumbCols, thumbRows i
 		if underW < 1 {
 			underW = 1
 		}
-		underRendered := textStyle.Width(underW).Render(overflow)
+		underRendered := lipgloss.NewStyle().Width(underW).Render(overflow)
 		underLines = strings.Split(underRendered, "\n")
 	}
 
@@ -418,7 +419,7 @@ func (m Model) timelineMediaCard(thumbBlock, text string, thumbCols, thumbRows i
 
 func (m Model) timelineMediaCardLineCount(text string, thumbCols, thumbRows int) int {
 	narrowW := m.timelineBodyWidth(thumbCols)
-	narrowRendered := textStyle.Width(narrowW).Render(text)
+	narrowRendered := lipgloss.NewStyle().Width(narrowW).Render(text)
 	narrowLines := strings.Split(narrowRendered, "\n")
 	if len(narrowLines) <= thumbRows {
 		return max(thumbRows, len(narrowLines))
@@ -432,7 +433,7 @@ func (m Model) timelineMediaCardLineCount(text string, thumbCols, thumbRows int)
 	if underW < 1 {
 		underW = 1
 	}
-	underRendered := textStyle.Width(underW).Render(overflow)
+	underRendered := lipgloss.NewStyle().Width(underW).Render(overflow)
 	return thumbRows + lipgloss.Height(underRendered)
 }
 
diff --git a/internal/ui/model.go b/internal/ui/model.go
index e9a5ed1..61767f6 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -28,6 +28,9 @@ var (
 			Foreground(lipgloss.Color("#8B9BB2"))
 	textStyle = lipgloss.NewStyle().
 			Foreground(lipgloss.Color("#D6DEEA"))
+	linkStyle = lipgloss.NewStyle().
+			Foreground(lipgloss.Color("#5AA9FF")).
+			Underline(true)
 	metaStyle = lipgloss.NewStyle().
 			Foreground(lipgloss.Color("#718096"))
 	focusedMetaStyle = lipgloss.NewStyle().
@@ -81,6 +84,7 @@ type Model struct {
 	mode           viewMode
 	mediaIndex     int // Detail carousel index for the Focused Post
 	help           bool
+	linkPicker     bool // u overlay listing Focused/Detail Post body links
 	loader         TimelineLoader
 	likeToggler    LikeToggler
 	repliesLoader  RepliesLoader
@@ -250,17 +254,50 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
@@ -279,6 +316,7 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 			m.mediaIndex = 0
 			m.media = nil
 			m.detailScroll = 0
+			m.linkPicker = false
 			m.replies = nil
 			m.repliesLoading = false
 			m.repliesReady = false
@@ -420,10 +458,12 @@ func (m Model) chromeTop() string {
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
@@ -483,9 +523,9 @@ func (m Model) footerText() string {
 
 func (m Model) helpText() string {
 	if m.mode == modeDetail {
-		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nm      load more replies\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
+		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nm      load more replies\nn / p  next/previous Media\nl      like/unlike Post\nu      list body links\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
 	}
-	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
+	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\nu      list body links\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
 }
 
 func (m Model) detailView() string {
@@ -601,7 +641,7 @@ func (m Model) replyRowView(post domain.Post) string {
 	if bodyWidth < 1 {
 		bodyWidth = 1
 	}
-	body := textStyle.Width(bodyWidth).Render(post.Text)
+	body := lipgloss.NewStyle().Width(bodyWidth).Render(styledPostBody(post))
 	view := header + "\n" + body
 	if marker := replyPhotoMarker(post.MediaURLs); marker != "" {
 		view += "\n" + metaStyle.Render(marker)
@@ -682,12 +722,12 @@ func (m Model) estimatePostLines(index int) int {
 
 	if m.mode == modeTimeline && m.timelineWide() && len(post.MediaURLs) > 0 {
 		thumbCols, thumbRows := m.timelineThumbCells()
-		cardLines := m.timelineMediaCardLineCount(post.Text, thumbCols, thumbRows)
+		cardLines := m.timelineMediaCardLineCount(styledPostBody(post), thumbCols, thumbRows)
 		return 1 + cardLines + 1 + 1
 	}
 
 	// header + wrapped body + engagement + blank gap
-	lines := 1 + lipgloss.Height(m.postBody(post.Text)) + 1 + 1
+	lines := 1 + lipgloss.Height(m.postBody(post)) + 1 + 1
 	if len(post.MediaURLs) > 0 {
 		_, rows := m.mediaCells()
 		lines += rows
@@ -775,6 +815,7 @@ func (m Model) expireSession() Model {
 	m.mediaIndex = 0
 	m.media = nil
 	m.detailScroll = 0
+	m.linkPicker = false
 	m.replies = nil
 	m.repliesLoading = false
 	m.repliesReady = false
@@ -819,11 +860,11 @@ func (m Model) postView(post domain.Post, focused bool) string {
 		if hint := mediaExtraHint(post.MediaURLs); hint != "" {
 			thumb = overlayThumbHint(thumb, hint, thumbCols)
 		}
-		card := m.timelineMediaCard(thumb, post.Text, thumbCols, thumbRows)
+		card := m.timelineMediaCard(thumb, styledPostBody(post), thumbCols, thumbRows)
 		return header + "\n" + indentLines("  ", card) + "\n  " + engagement
 	}
 
-	view := header + "\n" + m.postBody(post.Text)
+	view := header + "\n" + m.postBody(post)
 	if hasMedia {
 		var block string
 		if m.mode == modeTimeline && !m.timelineWide() {
@@ -846,13 +887,14 @@ func (m Model) postView(post domain.Post, focused bool) string {
 	return view
 }
 
-func (m Model) postBody(text string) string {
+func (m Model) postBody(post domain.Post) string {
 	width := m.width
 	if width <= 0 {
 		width = 80
 	}
 	// Indent inside the width so wrapped lines stay within the terminal.
-	return textStyle.Width(width).PaddingLeft(2).Render(text)
+	// Color is already applied in styledPostBody; Width/Padding only here.
+	return lipgloss.NewStyle().Width(width).PaddingLeft(2).Render(styledPostBody(post))
 }
 
 func indentLines(prefix, block string) string {
diff --git a/internal/xclient/client.go b/internal/xclient/client.go
index 51b26d7..afb52a8 100644
--- a/internal/xclient/client.go
+++ b/internal/xclient/client.go
@@ -319,7 +319,10 @@ type graphQLTweet struct {
 		FavoriteCount int    `json:"favorite_count"`
 		ReplyCount    int    `json:"reply_count"`
 		Favorited     bool   `json:"favorited"`
-		Extended      struct {
+		Entities      struct {
+			URLs []graphQLURL `json:"urls"`
+		} `json:"entities"`
+		Extended struct {
 			Media []graphQLMedia `json:"media"`
 		} `json:"extended_entities"`
 		RetweetedStatus struct {
@@ -340,9 +343,20 @@ type graphQLUser struct {
 	ScreenName string `json:"screen_name"`
 }
 
+type graphQLURL struct {
+	URL         string `json:"url"`
+	ExpandedURL string `json:"expanded_url"`
+	DisplayURL  string `json:"display_url"`
+	Indices     []int  `json:"indices"`
+}
+
 type graphQLMedia struct {
-	Type  string `json:"type"`
-	Image string `json:"media_url_https"`
+	Type        string `json:"type"`
+	Image       string `json:"media_url_https"`
+	URL         string `json:"url"`
+	ExpandedURL string `json:"expanded_url"`
+	DisplayURL  string `json:"display_url"`
+	Indices     []int  `json:"indices"`
 }
 
 func (payload homeTimelineResponse) posts() []domain.Post {
@@ -427,14 +441,53 @@ func (tweet *graphQLTweet) post() domain.Post {
 		Liked:        tweet.Legacy.Favorited,
 		URL:          "https://x.com/" + screenName + "/status/" + tweet.ID,
 	}
+	mediaShort := make(map[string]bool)
 	for _, media := range tweet.Legacy.Extended.Media {
 		if media.Type == "photo" && media.Image != "" {
 			post.MediaURLs = append(post.MediaURLs, media.Image)
 		}
+		if media.URL != "" {
+			mediaShort[media.URL] = true
+		}
+	}
+	// Entity indices apply to legacy full_text; skip when note_tweet replaced the body.
+	if text == tweet.Legacy.FullText {
+		post.Links = mapBodyLinks(tweet.Legacy.Entities.URLs, mediaShort, len(post.MediaURLs) > 0)
 	}
 	return post
 }
 
+func mapBodyLinks(urls []graphQLURL, mediaShort map[string]bool, hasMedia bool) []domain.BodyLink {
+	if len(urls) == 0 {
+		return nil
+	}
+	links := make([]domain.BodyLink, 0, len(urls))
+	for i, u := range urls {
+		link := domain.BodyLink{
+			URL:     u.URL,
+			Display: u.DisplayURL,
+			Target:  u.ExpandedURL,
+		}
+		if len(u.Indices) == 2 {
+			link.Start, link.End = u.Indices[0], u.Indices[1]
+		}
+		if mediaShort[u.URL] {
+			link.MediaTail = true
+		} else if hasMedia && i == len(urls)-1 && isMediaExpandedURL(u.ExpandedURL) {
+			// Last entity often is the Media card t.co when photos are attached.
+			link.MediaTail = true
+		}
+		links = append(links, link)
+	}
+	return links
+}
+
+func isMediaExpandedURL(expanded string) bool {
+	return strings.Contains(expanded, "/photo/") ||
+		strings.Contains(expanded, "pic.twitter.com/") ||
+		strings.Contains(expanded, "pic.x.com/")
+}
+
 func relativeTime(createdAt string, now time.Time) string {
 	created, err := time.Parse(time.RubyDate, createdAt)
 	if err != nil {
diff --git a/internal/xclient/client_test.go b/internal/xclient/client_test.go
index 5b06bc1..a8a775e 100644
--- a/internal/xclient/client_test.go
+++ b/internal/xclient/client_test.go
@@ -88,6 +88,71 @@ func TestLoadHomeTimelineMapsFixtureAndAuthenticatesRequest(t *testing.T) {
 	}
 }
 
+func TestLoadHomeTimelineMapsURLEntitiesOntoPostLinks(t *testing.T) {
+	fixture, err := os.ReadFile("testdata/home_timeline_with_urls.json")
+	if err != nil {
+		t.Fatal(err)
+	}
+
+	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
+		w.Header().Set("Content-Type", "application/json")
+		_, _ = w.Write(fixture)
+	}))
+	defer server.Close()
+
+	posts, err := New(server.Client(), server.URL).LoadHomeTimeline(
+		context.Background(),
+		Session{AuthToken: "session-token", CT0: "csrf-value"},
+	)
+	if err != nil {
+		t.Fatal(err)
+	}
+	if len(posts) != 2 {
+		t.Fatalf("got %d posts, want 2", len(posts))
+	}
+
+	linked := posts[0]
+	if linked.ID != "50" {
+		t.Fatalf("first ID = %q, want 50", linked.ID)
+	}
+	if len(linked.Links) != 2 {
+		t.Fatalf("Links = %#v, want 2 entities", linked.Links)
+	}
+
+	body := linked.Links[0]
+	if body.URL != "https://t.co/abc123" {
+		t.Errorf("body link URL = %q", body.URL)
+	}
+	if body.Display != "kero.sh/docs" {
+		t.Errorf("body link Display = %q, want kero.sh/docs", body.Display)
+	}
+	if body.Target != "https://kero.sh/docs" {
+		t.Errorf("body link Target = %q, want expanded URL", body.Target)
+	}
+	if body.Start != 6 || body.End != 25 {
+		t.Errorf("body link indices = [%d,%d], want [6,25]", body.Start, body.End)
+	}
+	if body.MediaTail {
+		t.Error("body link should not be MediaTail")
+	}
+
+	tail := linked.Links[1]
+	if tail.URL != "https://t.co/media99" {
+		t.Errorf("media link URL = %q", tail.URL)
+	}
+	if !tail.MediaTail {
+		t.Error("media-card URL entity should be MediaTail")
+	}
+	if len(linked.MediaURLs) != 1 || linked.MediaURLs[0] != "https://pbs.twimg.com/media/photo.jpg" {
+		t.Errorf("MediaURLs = %#v", linked.MediaURLs)
+	}
+
+	plain := posts[1]
+	if len(plain.Links) != 0 {
+		t.Errorf("plain post Links = %#v, want empty", plain.Links)
+	}
+}
+
 func TestLoadHomeTimelineMapsAuthFailureToSessionExpired(t *testing.T) {
 	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
 		t.Run(http.StatusText(status), func(t *testing.T) {
diff --git a/internal/xclient/testdata/home_timeline_with_urls.json b/internal/xclient/testdata/home_timeline_with_urls.json
new file mode 100644
index 0000000..8cdb996
--- /dev/null
+++ b/internal/xclient/testdata/home_timeline_with_urls.json
@@ -0,0 +1,109 @@
+{
+  "data": {
+    "home": {
+      "home_timeline_urt": {
+        "instructions": [
+          {
+            "type": "TimelineAddEntries",
+            "entries": [
+              {
+                "entryId": "tweet-link",
+                "content": {
+                  "itemContent": {
+                    "tweet_results": {
+                      "result": {
+                        "__typename": "Tweet",
+                        "rest_id": "50",
+                        "core": {
+                          "user_results": {
+                            "result": {
+                              "legacy": {
+                                "name": "Linky",
+                                "screen_name": "linky"
+                              }
+                            }
+                          }
+                        },
+                        "legacy": {
+                          "full_text": "Check https://t.co/abc123 and https://t.co/media99",
+                          "created_at": "Sat Mar 08 12:00:00 +0000 2026",
+                          "favorite_count": 3,
+                          "reply_count": 0,
+                          "favorited": false,
+                          "entities": {
+                            "urls": [
+                              {
+                                "url": "https://t.co/abc123",
+                                "expanded_url": "https://kero.sh/docs",
+                                "display_url": "kero.sh/docs",
+                                "indices": [6, 25]
+                              },
+                              {
+                                "url": "https://t.co/media99",
+                                "expanded_url": "https://x.com/linky/status/50/photo/1",
+                                "display_url": "pic.x.com/media99",
+                                "indices": [30, 49]
+                              }
+                            ]
+                          },
+                          "extended_entities": {
+                            "media": [
+                              {
+                                "type": "photo",
+                                "media_url_https": "https://pbs.twimg.com/media/photo.jpg",
+                                "url": "https://t.co/media99",
+                                "expanded_url": "https://x.com/linky/status/50/photo/1",
+                                "display_url": "pic.x.com/media99",
+                                "indices": [30, 49]
+                              }
+                            ]
+                          }
+                        }
+                      }
+                    }
+                  }
+                }
+              },
+              {
+                "entryId": "tweet-plain",
+                "content": {
+                  "itemContent": {
+                    "tweet_results": {
+                      "result": {
+                        "__typename": "Tweet",
+                        "rest_id": "51",
+                        "core": {
+                          "user_results": {
+                            "result": {
+                              "legacy": {
+                                "name": "Plain",
+                                "screen_name": "plain"
+                              }
+                            }
+                          }
+                        },
+                        "legacy": {
+                          "full_text": "No links here",
+                          "created_at": "Sat Mar 08 11:59:00 +0000 2026",
+                          "favorite_count": 0,
+                          "reply_count": 0
+                        }
+                      }
+                    }
+                  }
+                }
+              },
+              {
+                "entryId": "cursor-bottom",
+                "content": {
+                  "cursorType": "Bottom",
+                  "value": "cursor-urls"
+                }
+              }
+            ]
+          }
+        ]
+      }
+    }
+  }
+}
