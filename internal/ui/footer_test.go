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
	last := lines[len(lines)-1]
	if !strings.Contains(last, "enter") && !strings.Contains(last, "like") {
		t.Fatalf("last line should be footer, got %q", last)
	}
}
