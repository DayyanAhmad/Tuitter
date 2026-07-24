package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/local/xeeting/internal/domain"
	"github.com/muesli/termenv"
)

// OSC 8 with ST terminator (brief / Ghostty): ESC ] 8 ; ; URL ST … ESC ] 8 ; ; ST
func osc8Open(url string) string { return "\x1b]8;;" + url + "\x1b\\" }
func osc8Close() string          { return "\x1b]8;;\x1b\\" }

func assertOSC8Link(t *testing.T, view, target, display string) {
	t.Helper()
	open := osc8Open(target)
	if !strings.Contains(view, open) {
		t.Fatalf("View missing OSC 8 open for %q:\n%q", target, view)
	}
	if !strings.Contains(view, osc8Close()) {
		t.Fatalf("View missing OSC 8 close:\n%q", view)
	}
	// Label must appear after the open for this target (same Post body).
	idx := strings.Index(view, open)
	rest := view[idx+len(open):]
	closeIdx := strings.Index(rest, osc8Close())
	if closeIdx < 0 {
		t.Fatalf("View missing OSC 8 close after open for %q:\n%q", target, view)
	}
	plainLabel := ansi.Strip(rest[:closeIdx])
	if !strings.Contains(plainLabel, display) {
		t.Fatalf("OSC 8 span for %q missing display %q (got %q):\n%q", target, display, plainLabel, view)
	}
}

func TestTimelineBodySubstitutesDisplayURLAndStylesLink(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })

	model := NewModel([]domain.Post{{
		ID:          "1",
		DisplayName: "Linky",
		Handle:      "@linky",
		Text:        "Check https://t.co/abc123 please",
		Links: []domain.BodyLink{{
			URL:     "https://t.co/abc123",
			Display: "kero.sh/docs",
			Target:  "https://kero.sh/docs",
			Start:   6,
			End:     25,
		}},
	}})
	model.width = 80
	model.height = 24

	view := model.View()
	plain := ansi.Strip(view)
	if strings.Contains(plain, "t.co/abc123") {
		t.Fatalf("View still shows t.co:\n%s", plain)
	}
	if !strings.Contains(plain, "kero.sh/docs") {
		t.Fatalf("View missing display_url:\n%s", plain)
	}
	styled := linkStyle.Render("kero.sh/docs")
	if !strings.Contains(view, styled) {
		t.Fatalf("View missing link styling for display_url:\n%q", view)
	}
}

func TestTimelineOmitsMediaTailURLWhenMediaShown(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID:          "1",
		DisplayName: "Linky",
		Handle:      "@linky",
		Text:        "Shot https://t.co/abc123 https://t.co/media99",
		MediaURLs:   []string{"https://pbs.twimg.com/media/photo.jpg"},
		Links: []domain.BodyLink{
			{
				URL: "https://t.co/abc123", Display: "kero.sh", Target: "https://kero.sh",
				Start: 5, End: 24,
			},
			{
				URL: "https://t.co/media99", Display: "pic.x.com/media99", Target: "https://x.com/x/status/1/photo/1",
				Start: 25, End: 44, MediaTail: true,
			},
		},
	}})
	model.width = 80
	model.height = 24
	model.fetcher = nil

	plain := ansi.Strip(model.View())
	if strings.Contains(plain, "t.co/media99") || strings.Contains(plain, "pic.x.com") {
		t.Fatalf("View still shows media-tail URL:\n%s", plain)
	}
	if strings.Contains(plain, "t.co/abc123") {
		t.Fatalf("View still shows body t.co:\n%s", plain)
	}
	if !strings.Contains(plain, "kero.sh") {
		t.Fatalf("View missing body display_url:\n%s", plain)
	}
}

func TestDetailAndReplyBodiesUseDisplaySubstitution(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })

	loader := &fakeRepliesLoader{posts: []domain.Post{{
		ID:   "r1",
		Text: "Reply https://t.co/rply99 here",
		Links: []domain.BodyLink{{
			URL: "https://t.co/rply99", Display: "example.com", Target: "https://example.com",
			Start: 6, End: 25,
		}},
	}}}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "Original https://t.co/orig11 end",
		URL: "https://x.com/focal/status/1",
		Links: []domain.BodyLink{{
			URL: "https://t.co/orig11", Display: "docs.dev", Target: "https://docs.dev",
			Start: 9, End: 28,
		}},
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
	model.fetcher = nil
	model.width = 80
	model.height = 40

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if cmd != nil {
		msg := cmd()
		updated, _ = model.Update(msg)
		model = updated.(Model)
	}

	view := model.View()
	plain := ansi.Strip(view)
	if strings.Contains(plain, "t.co/orig11") || strings.Contains(plain, "t.co/rply99") {
		t.Fatalf("Detail still shows t.co:\n%s", plain)
	}
	if !strings.Contains(plain, "docs.dev") {
		t.Fatalf("Detail original missing display_url:\n%s", plain)
	}
	if !strings.Contains(plain, "example.com") {
		t.Fatalf("Detail reply missing display_url:\n%s", plain)
	}
	if !strings.Contains(view, linkStyle.Render("docs.dev")) {
		t.Fatalf("Detail original missing link style:\n%q", view)
	}
	if !strings.Contains(view, linkStyle.Render("example.com")) {
		t.Fatalf("Detail reply missing link style:\n%q", view)
	}
}

func TestTimelineBodyWrapsDisplayLabelInOSC8(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })

	model := NewModel([]domain.Post{{
		ID:          "1",
		DisplayName: "Linky",
		Handle:      "@linky",
		Text:        "Check https://t.co/abc123 please",
		Links: []domain.BodyLink{{
			URL:     "https://t.co/abc123",
			Display: "kero.sh/docs",
			Target:  "https://kero.sh/docs",
			Start:   6,
			End:     25,
		}},
	}})
	model.width = 80
	model.height = 24

	view := model.View()
	assertOSC8Link(t, view, "https://kero.sh/docs", "kero.sh/docs")
	styled := linkStyle.Render("kero.sh/docs")
	if !strings.Contains(view, styled) {
		t.Fatalf("View missing link styling inside/near OSC 8:\n%q", view)
	}
}

func TestTimelineMultipleBodyLinksHaveOSC8(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID:          "1",
		DisplayName: "Linky",
		Handle:      "@linky",
		Text:        "See https://t.co/aaa111 and https://t.co/bbb222 now",
		Links: []domain.BodyLink{
			{
				URL: "https://t.co/aaa111", Display: "one.dev", Target: "https://one.dev/a",
				Start: 4, End: 23,
			},
			{
				URL: "https://t.co/bbb222", Display: "two.dev", Target: "https://two.dev/b",
				Start: 28, End: 47,
			},
		},
	}})
	model.width = 80
	model.height = 24

	view := model.View()
	assertOSC8Link(t, view, "https://one.dev/a", "one.dev")
	assertOSC8Link(t, view, "https://two.dev/b", "two.dev")
}

func TestWrappedBodyKeepsOSC8SequencesIntact(t *testing.T) {
	// Long display_url + narrow width force mid-label wrap so OSC open and close
	// land on different lines; contiguous open/close bytes must still survive.
	const (
		display = "example.com/a/very/long/display/label/that/must/wrap"
		target  = "https://example.com/a/very/long/display/label/that/must/wrap"
	)
	model := NewModel([]domain.Post{{
		ID:          "1",
		DisplayName: "Wrap",
		Handle:      "@wrap",
		Text:        "Go https://t.co/wrap99 end",
		Links: []domain.BodyLink{{
			URL: "https://t.co/wrap99", Display: display,
			Target: target,
			Start:  3, End: 22,
		}},
	}})
	model.width = 20
	model.height = 24

	view := model.postView(model.posts[0], false)
	open := osc8Open(target)
	closeSeq := osc8Close()
	if !strings.Contains(view, open) {
		t.Fatalf("wrapped View corrupted OSC 8 open:\n%q", view)
	}
	if !strings.Contains(view, closeSeq) {
		t.Fatalf("wrapped View missing OSC 8 close:\n%q", view)
	}

	openIdx := strings.Index(view, open)
	closeIdx := strings.Index(view[openIdx+len(open):], closeSeq)
	if closeIdx < 0 {
		t.Fatalf("wrapped View missing OSC 8 close after open:\n%q", view)
	}
	closeAbs := openIdx + len(open) + closeIdx
	between := view[openIdx+len(open) : closeAbs]
	if !strings.Contains(between, "\n") {
		t.Fatalf("expected mid-label wrap (open/close on different lines); span had no newline:\n%q", between)
	}
	// Width.Render inserts newlines + left padding across the label; strip those
	// so the display text is recoverable from the OSC span alone.
	plainLabel := strings.Join(strings.Fields(ansi.Strip(between)), "")
	if plainLabel != display {
		t.Fatalf("ansi.Strip of OSC span want %q, got %q\nview:\n%q", display, plainLabel, view)
	}
}

func TestMediaPostKeepsKittyPlaceholdersWithOSC8BodyLinks(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID:          "1",
		DisplayName: "Media",
		Handle:      "@media",
		Text:        "Shot https://t.co/abc123 https://t.co/media99",
		MediaURLs:   []string{"https://pbs.twimg.com/media/photo.jpg"},
		Links: []domain.BodyLink{
			{
				URL: "https://t.co/abc123", Display: "kero.sh", Target: "https://kero.sh",
				Start: 5, End: 24,
			},
			{
				URL: "https://t.co/media99", Display: "pic.x.com/media99", Target: "https://x.com/x/status/1/photo/1",
				Start: 25, End: 45, MediaTail: true,
			},
		},
	}})
	model.width = 80
	model.height = 40
	model.fetcher = nil
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}

	view := model.postView(model.posts[0], true)
	if !strings.Contains(view, "MEDIA") {
		t.Fatalf("Media Post missing Kitty placeholders:\n%s", view)
	}
	assertOSC8Link(t, view, "https://kero.sh", "kero.sh")
	if strings.Contains(view, osc8Open("https://x.com/x/status/1/photo/1")) {
		t.Fatalf("omitted media-tail must not get OSC 8:\n%q", view)
	}
}

func TestDetailIndentKeepsOSC8OnOriginalAndReply(t *testing.T) {
	loader := &fakeRepliesLoader{posts: []domain.Post{{
		ID:   "r1",
		Text: "Reply https://t.co/rply99 here",
		Links: []domain.BodyLink{{
			URL: "https://t.co/rply99", Display: "example.com", Target: "https://example.com",
			Start: 6, End: 25,
		}},
	}}}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "Original https://t.co/orig11 end",
		URL: "https://x.com/focal/status/1",
		Links: []domain.BodyLink{{
			URL: "https://t.co/orig11", Display: "docs.dev", Target: "https://docs.dev",
			Start: 9, End: 28,
		}},
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
	model.fetcher = nil
	model.width = 80
	model.height = 40

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if cmd != nil {
		msg := cmd()
		updated, _ = model.Update(msg)
		model = updated.(Model)
	}

	view := model.View()
	assertOSC8Link(t, view, "https://docs.dev", "docs.dev")
	assertOSC8Link(t, view, "https://example.com", "example.com")
}
