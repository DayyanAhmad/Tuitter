package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/domain"
)

func TestPostTextWrapsInsteadOfTruncating(t *testing.T) {
	long := "If your users have to bridge before they can use your app, you're losing them. Smart Routing Address turns a multi-step funding flow into a single deposit. Users can deposit from anywhere and get started immediately without friction."
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "ZeroDev", Handle: "@zerodev_app", Text: long,
	}})
	model.width = 40
	model.height = 24

	view := model.postView(model.posts[0], false)
	if !strings.Contains(view, "Users can deposit") {
		t.Fatalf("wrapped text missing continuation after wrap point:\n%s", view)
	}
	if lipgloss.Height(view) < 4 {
		t.Fatalf("expected multi-line wrapped post, height=%d:\n%s", lipgloss.Height(view), view)
	}
	for _, line := range strings.Split(view, "\n") {
		// Strip ANSI for width check via lipgloss
		plain := lipgloss.NewStyle().Render(line) // still has ansi from styles in line itself
		_ = plain
		if lipgloss.Width(line) > model.width {
			t.Fatalf("line wider than terminal (%d): %q (width %d)", model.width, line, lipgloss.Width(line))
		}
	}
}
