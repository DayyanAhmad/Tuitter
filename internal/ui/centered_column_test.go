package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/domain"
)

func TestWideTerminalCenters80ColReaderStrip(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "Ada", Handle: "@ada", Text: "hello-column-body",
	}})
	model.width = 120
	model.height = 24

	view := model.View()
	brandLine := lineContaining(view, "tuitter")
	bodyLine := lineContaining(view, "hello-column-body")
	footerLine := lineContaining(view, "enter detail")
	if brandLine == "" || bodyLine == "" || footerLine == "" {
		t.Fatalf("missing brand/body/footer:\n%s", view)
	}

	// Locked: leftMargin = (120 - 80) / 2 = 20.
	left := leadingSpaces(brandLine)
	if left != 20 {
		t.Fatalf("width 120 brand left margin = %d, want 20:\n%q", left, brandLine)
	}
	if leadingSpaces(footerLine) != 20 {
		t.Fatalf("footer should share 20-col left margin:\n%q", footerLine)
	}
	// Posts keep ~2-col inner indent inside the 80-col strip.
	if leadingSpaces(bodyLine) != 22 {
		t.Fatalf("post body left = %d, want column margin 20 + inner 2:\n%q", leadingSpaces(bodyLine), bodyLine)
	}
	if leadingSpaces(brandLine) != leadingSpaces(footerLine) {
		t.Fatalf("brand and footer must share column left edge:\nbrand=%q\nfooter=%q", brandLine, footerLine)
	}
}

func TestNarrowTerminalIsFullBleed(t *testing.T) {
	for _, width := range []int{80, 60} {
		model := NewModel([]domain.Post{{
			ID: "1", DisplayName: "Ada", Handle: "@ada", Text: "full-bleed-body",
		}})
		model.width = width
		model.height = 24

		view := model.View()
		brandLine := lineContaining(view, "tuitter")
		bodyLine := lineContaining(view, "full-bleed-body")
		footerLine := lineContaining(view, "enter detail")
		if brandLine == "" || bodyLine == "" || footerLine == "" {
			t.Fatalf("width %d missing brand/body/footer:\n%s", width, view)
		}
		if leadingSpaces(brandLine) != 0 {
			t.Fatalf("width %d brand should be full-bleed, got %d spaces:\n%q", width, leadingSpaces(brandLine), brandLine)
		}
		if leadingSpaces(footerLine) != 0 {
			t.Fatalf("width %d footer should be full-bleed, got %d spaces:\n%q", width, leadingSpaces(footerLine), footerLine)
		}
		if leadingSpaces(bodyLine) != 2 {
			t.Fatalf("width %d post body should keep 2-col inner indent only, got %d:\n%q", width, leadingSpaces(bodyLine), bodyLine)
		}
	}
}

func TestWideChromeFitsReaderColumn(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "Ada", Handle: "@ada", Text: "chrome-fit-body",
	}})
	model.width = 120
	model.height = 40
	model.loadErr = errString(strings.Repeat("network-down-", 12))
	model.help = true

	view := model.View()
	const left, contentW = 20, 80 // (120-80)/2, readerColumnCap

	assertFits := func(name, line string) {
		t.Helper()
		if line == "" {
			t.Fatalf("missing %s:\n%s", name, view)
		}
		if leadingSpaces(line) != left {
			t.Fatalf("%s left margin = %d, want %d:\n%q", name, leadingSpaces(line), left, line)
		}
		rest := line[left:]
		if got := lipgloss.Width(rest); got > contentW {
			t.Fatalf("%s after left-margin strip width = %d, want ≤ %d:\n%q", name, got, contentW, line)
		}
		// Equal side margins: line must not spill past left+contentWidth.
		if got := lipgloss.Width(line); got > left+contentW {
			t.Fatalf("%s breaks right margin: width %d > %d:\n%q", name, got, left+contentW, line)
		}
	}

	assertFits("footer", lineContaining(view, "enter detail"))
	assertFits("error", lineContaining(view, "Could not refresh Timeline"))

	sawHelp := false
	for _, line := range strings.Split(view, "\n") {
		trim := strings.TrimLeft(line, " ")
		if !(strings.HasPrefix(trim, "╭") || strings.HasPrefix(trim, "│") || strings.HasPrefix(trim, "╰")) {
			continue
		}
		if leadingSpaces(line) != left {
			continue // reply thread gutter sits at left+2
		}
		sawHelp = true
		assertFits("help/error box", line)
	}
	if !sawHelp {
		t.Fatalf("missing help/error border box:\n%s", view)
	}
}

func TestBrandErrorsHelpFooterShareColumn(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "Ada", Handle: "@ada", Text: "shared-axis-body",
	}})
	model.width = 120
	model.height = 40
	model.loadErr = errString("boom")
	model.help = true

	view := model.View()
	brandLine := lineContaining(view, "tuitter")
	errLine := lineContaining(view, "Could not refresh Timeline")
	helpLine := lineContaining(view, "reader keys")
	footerLine := lineContaining(view, "enter detail")
	bodyLine := lineContaining(view, "shared-axis-body")
	for name, line := range map[string]string{
		"brand": brandLine, "error": errLine, "help": helpLine, "footer": footerLine, "body": bodyLine,
	} {
		if line == "" {
			t.Fatalf("missing %s in view:\n%s", name, view)
		}
	}

	col := leadingSpaces(brandLine)
	if col != 20 {
		t.Fatalf("column left margin = %d, want 20", col)
	}
	for _, line := range []string{errLine, helpLine, footerLine} {
		if leadingSpaces(line) != col {
			t.Fatalf("chrome/help/footer must share column edge %d, got %d:\n%q", col, leadingSpaces(line), line)
		}
	}
	if leadingSpaces(bodyLine) <= col {
		t.Fatalf("posts keep inner indent inside column; body leading=%d col=%d:\n%q", leadingSpaces(bodyLine), col, bodyLine)
	}
}

func TestDetailRepliesKeepRelativeIndentInsideColumn(t *testing.T) {
	replies := &fakeRepliesLoader{posts: []domain.Post{{
		ID: "r1", DisplayName: "Rep", Handle: "@rep", Text: "reply-inside-column", RelativeTime: "1m",
	}}}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original-inside-column", URL: "https://x.com/a/status/1",
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil
	model.width = 120
	model.height = 40

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)

	view := model.View()
	origLine := lineContaining(view, "original-inside-column")
	replyLine := lineContaining(view, "reply-inside-column")
	brandLine := lineContaining(view, "tuitter")
	if origLine == "" || replyLine == "" || brandLine == "" {
		t.Fatalf("missing original/reply/brand:\n%s", view)
	}
	col := leadingSpaces(brandLine)
	if col != 20 {
		t.Fatalf("detail column margin = %d, want 20", col)
	}
	if leadingSpaces(origLine) != col+2 {
		t.Fatalf("original post body should be column+inner indent, got %d want %d:\n%q",
			leadingSpaces(origLine), col+2, origLine)
	}
	// replyThreadIndent is "  │ "; its leading spaces merge with the column margin,
	// so relative structure is the thread gutter after the shared pad.
	trimmedReply := strings.TrimLeft(replyLine, " ")
	if !strings.HasPrefix(trimmedReply, "│") {
		t.Fatalf("reply should keep thread gutter inside column:\n%q", replyLine)
	}
	if leadingSpaces(replyLine) != col+2 {
		t.Fatalf("reply outer pad should be column+2 before │, got %d:\n%q", leadingSpaces(replyLine), replyLine)
	}
	if strings.Contains(origLine, "│") {
		t.Fatalf("original Post body must not use reply thread gutter:\n%q", origLine)
	}
}

func TestWindowSizeMsgRecentersColumn(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "Ada", Handle: "@ada", Text: "recenter-body",
	}})
	model.width = 80
	model.height = 24
	model.fetcher = nil

	view := model.View()
	if leadingSpaces(lineContaining(view, "tuitter")) != 0 {
		t.Fatalf("start at 80 should be full-bleed:\n%s", view)
	}

	updated, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	model = updated.(Model)
	view = model.View()
	brandLine := lineContaining(view, "tuitter")
	bodyLine := lineContaining(view, "recenter-body")
	if leadingSpaces(brandLine) != 20 {
		t.Fatalf("after resize to 120, brand margin = %d, want 20:\n%q", leadingSpaces(brandLine), brandLine)
	}
	if leadingSpaces(bodyLine) != 22 {
		t.Fatalf("after resize, body should be column+inner indent:\n%q", bodyLine)
	}

	updated, _ = model.Update(tea.WindowSizeMsg{Width: 70, Height: 24})
	model = updated.(Model)
	view = model.View()
	if leadingSpaces(lineContaining(view, "tuitter")) != 0 {
		t.Fatalf("after resize to 70, want full-bleed:\n%s", view)
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func lineContaining(view, needle string) string {
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	return ""
}

func leadingSpaces(line string) int {
	n := 0
	for _, r := range line {
		if r != ' ' {
			break
		}
		n++
	}
	return n
}
