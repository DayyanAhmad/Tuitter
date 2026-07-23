package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/domain"
	"github.com/local/xeeting/internal/ui"
)

func main() {
	program := tea.NewProgram(ui.NewModel(domain.FixturePosts()), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "xeeting:", err)
		os.Exit(1)
	}
}
