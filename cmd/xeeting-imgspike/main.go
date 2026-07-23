// xeeting-imgspike: prove Kitty unicode placeholders (U=1) in Ghostty.
//
// Fresh Ghostty tab only (not Cursor's embedded terminal):
//
//	go run ./cmd/xeeting-imgspike          # Bubble Tea
//	go run ./cmd/xeeting-imgspike --plain  # no TUI — protocol only
package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/kittyimg"
)

const (
	imgCols = 40
	imgRows = 20
	imageID = 42
)

func main() {
	plain := false
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--plain" {
		plain = true
		args = args[1:]
	}

	path := filepath.Join("testdata", "spike.png")
	if len(args) > 0 {
		path = args[0]
	}
	png, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "spike image missing: %v\n", err)
		os.Exit(1)
	}
	payload, err := kittyimg.Build(png, imageID, imgCols, imgRows)
	if err != nil {
		fmt.Fprintf(os.Stderr, "spike setup failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(kittyimg.ClearAll())

	if plain {
		fmt.Printf("xeeting-imgspike --plain\n")
		fmt.Printf("Kitty U=1 · %s · %dx%d · id=%d\n\n", path, imgCols, imgRows, imageID)
		fmt.Print(payload.Transmit)
		fmt.Print(payload.Placement)
		fmt.Print(payload.Placeholders)
		fmt.Print("\n\nPASS if sharp blue/orange checkerboard above. Press Enter to clear+exit.\n")
		_, _ = fmt.Scanln()
		fmt.Print(kittyimg.ClearAll())
		return
	}

	m := model{path: path, payload: payload}
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "spike exited: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(kittyimg.ClearAll())
}

type model struct {
	path    string
	payload kittyimg.Payload
	seeded  bool
}

func (m model) Init() tea.Cmd { return tea.WindowSize() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if !m.seeded {
			m.seeded = true
			return m, func() tea.Msg {
				fmt.Fprint(os.Stdout, m.payload.Transmit)
				fmt.Fprint(os.Stdout, m.payload.Placement)
				return struct{}{}
			}
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	header := lipgloss.NewStyle().Bold(true).Render("xeeting-imgspike")
	meta := lipgloss.NewStyle().Faint(true).Render(
		fmt.Sprintf("Kitty U=1 (a=t + a=p) · %s · %dx%d · id=%d · q quit", m.path, imgCols, imgRows, imageID),
	)
	hint := lipgloss.NewStyle().Faint(true).Render(
		"PASS = sharp blue/orange checkerboard in-grid. FAIL = blurry leftover / full-pane overlay.",
	)
	if !m.seeded {
		return header + "\n" + meta + "\n\nseeding…\n\n" + hint
	}
	return header + "\n" + meta + "\n\n" + m.payload.Placeholders + "\n\n" + hint
}
