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
