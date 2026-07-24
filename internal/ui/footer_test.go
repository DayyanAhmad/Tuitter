package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/domain"
)

func TestFooterSticksToBottomOfTerminal(t *testing.T) {
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "A", Handle: "@a", Text: "short"},
		{ID: "2", DisplayName: "B", Handle: "@b", Text: "also short"},
	})
	model.focus = 0
	model.height = 24
	model.width = 80

	view := model.View()
	if got := lipgloss.Height(view); got != model.height {
		t.Fatalf("View height = %d, want %d (sticky footer fill)", got, model.height)
	}
	lines := strings.Split(view, "\n")
	// Footer may wrap within contentWidth; the bottom lines must still be the footer block.
	footerH := lipgloss.Height(model.footerBlock())
	if footerH < 1 {
		footerH = 1
	}
	if footerH > len(lines) {
		t.Fatalf("footer height %d > view lines %d", footerH, len(lines))
	}
	bottom := strings.Join(lines[len(lines)-footerH:], "\n")
	if !strings.Contains(bottom, "enter") && !strings.Contains(bottom, "like") {
		t.Fatalf("bottom of view should be footer, got %q", bottom)
	}
}
