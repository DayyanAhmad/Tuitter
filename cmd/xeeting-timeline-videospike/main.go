// xeeting-timeline-videospike — PROTOTYPE inline Timeline video.
//
// Idle: poster + ▶ VIDEO in the card thumb.
// Active: cycle pre-extracted PNG frames into the SAME Kitty U=1 slot.
// No fullscreen. No tea.ExecProcess / mpv TTY takeover.
//
//	go run ./cmd/xeeting-timeline-videospike
//	go run ./cmd/xeeting-timeline-videospike --variant=B
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/local/xeeting/internal/kittyimg"
	"github.com/local/xeeting/internal/prototype/timelinevideo"
)

const frameInterval = 120 * time.Millisecond

type model struct {
	posts    []timelinevideo.Post
	variant  timelinevideo.VariantID
	focus    int
	hover    int // -1 if none
	width    int
	height   int
	posters  map[string]kittyimg.Payload // idle poster payloads
	frames   [][]byte                    // shared preview frames
	playing  int                         // post index playing, or -1
	frameIdx int
	lastNote string
}

type tickMsg struct{}
type seededMsg struct{}
type frameSentMsg struct{}

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	variant := timelinevideo.VariantA
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "--variant=") {
			variant = timelinevideo.VariantID(strings.ToUpper(strings.TrimPrefix(a, "--variant=")))
		}
	}
	switch variant {
	case timelinevideo.VariantA, timelinevideo.VariantB, timelinevideo.VariantC:
	default:
		fmt.Fprintf(os.Stderr, "unknown variant %q (want A|B|C)\n", variant)
		os.Exit(1)
	}

	m := model{
		posts:    timelinevideo.SampleTimeline(root),
		variant:  variant,
		hover:    -1,
		playing:  -1,
		posters:  map[string]kittyimg.Payload{},
		lastNote: "PROTOTYPE — poster+▶ idle; activate = inline Kitty frames in thumb",
		width:    80,
		height:   24,
	}
	if err := m.loadAssets(); err != nil {
		fmt.Fprintf(os.Stderr, "load assets: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(kittyimg.ClearAll())
}

func (m *model) loadAssets() error {
	for _, p := range m.posts {
		if p.PosterPNG == "" {
			continue
		}
		png, err := os.ReadFile(p.PosterPNG)
		if err != nil {
			return fmt.Errorf("poster %s: %w", p.ID, err)
		}
		payload, err := kittyimg.Build(png, p.ImageID, timelinevideo.ThumbCols, timelinevideo.ThumbRows)
		if err != nil {
			return err
		}
		m.posters[p.ID] = payload
	}
	// Frames shared by all video Posts (same sample clip).
	for _, p := range m.posts {
		if p.Kind == "video" && p.FramesDir != "" {
			frames, err := timelinevideo.LoadFramePNGs(p.FramesDir)
			if err != nil {
				return fmt.Errorf("frames: %w (run ffmpeg extract — see README)", err)
			}
			m.frames = frames
			break
		}
	}
	if len(m.frames) == 0 {
		return fmt.Errorf("no preview frames loaded")
	}
	return nil
}

func (m model) Init() tea.Cmd {
	return m.seedAllPosters()
}

func (m model) seedAllPosters() tea.Cmd {
	var cmds []tea.Cmd
	for _, p := range m.posts {
		payload, ok := m.posters[p.ID]
		if !ok {
			continue
		}
		tx, pl := payload.Transmit, payload.Placement
		cmds = append(cmds, func() tea.Msg {
			fmt.Fprint(os.Stdout, tx)
			fmt.Fprint(os.Stdout, pl)
			return seededMsg{}
		})
	}
	return tea.Batch(cmds...)
}

func tick() tea.Cmd {
	return tea.Tick(frameInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case seededMsg:
		return m, nil
	case frameSentMsg:
		return m, nil
	case tickMsg:
		return m.onTick()
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m model) onTick() (model, tea.Cmd) {
	if m.playing < 0 {
		return m, nil
	}
	p := m.posts[m.playing]
	m.frameIdx = (m.frameIdx + 1) % len(m.frames)
	tx, err := timelinevideo.TransmitPNG(m.frames[m.frameIdx], p.ImageID)
	if err != nil {
		m.lastNote = "frame tx: " + err.Error()
		return m, nil
	}
	return m, tea.Batch(func() tea.Msg {
		fmt.Fprint(os.Stdout, tx)
		return frameSentMsg{}
	}, tick())
}

func (m model) startPlay(idx int) (model, tea.Cmd) {
	if idx < 0 || idx >= len(m.posts) || m.posts[idx].Kind != "video" {
		return m, nil
	}
	if m.playing == idx {
		return m, nil
	}
	var stopCmd tea.Cmd
	if m.playing >= 0 {
		m, stopCmd = m.stopPlay()
	}
	m.playing = idx
	m.frameIdx = 0
	m.lastNote = fmt.Sprintf("inline play Post %s — frames in thumb id=%d", m.posts[idx].ID, m.posts[idx].ImageID)
	tx, err := timelinevideo.TransmitPNG(m.frames[0], m.posts[idx].ImageID)
	if err != nil {
		m.lastNote = err.Error()
		m.playing = -1
		return m, stopCmd
	}
	return m, tea.Batch(stopCmd, func() tea.Msg {
		fmt.Fprint(os.Stdout, tx)
		return frameSentMsg{}
	}, tick())
}

func (m model) stopPlay() (model, tea.Cmd) {
	if m.playing < 0 {
		return m, nil
	}
	idx := m.playing
	p := m.posts[idx]
	m.playing = -1
	m.frameIdx = 0
	payload, ok := m.posters[p.ID]
	if !ok {
		m.lastNote = "stopped — no poster to restore"
		return m, nil
	}
	m.lastNote = fmt.Sprintf("stopped Post %s — poster restored", p.ID)
	tx := payload.Transmit
	return m, func() tea.Msg {
		fmt.Fprint(os.Stdout, tx)
		return frameSentMsg{}
	}
}

func (m model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	idx := m.postAtRow(msg.Y)
	prev := m.hover
	m.hover = idx
	if m.variant != timelinevideo.VariantB {
		return m, nil
	}
	if idx == prev {
		return m, nil
	}
	if idx >= 0 && m.posts[idx].Kind == "video" {
		return m.startPlay(idx)
	}
	if m.playing >= 0 {
		return m.stopPlay()
	}
	m.lastNote = "hover idle (poster)"
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "left", "h":
		was := m.playing
		m.variant = timelinevideo.Cycle(m.variant, -1)
		m.lastNote = "variant " + string(m.variant) + " — " + m.variant.Name()
		m.hover = -1
		if was >= 0 {
			return m.stopPlay()
		}
	case "right", "l":
		was := m.playing
		m.variant = timelinevideo.Cycle(m.variant, 1)
		m.lastNote = "variant " + string(m.variant) + " — " + m.variant.Name()
		m.hover = -1
		if was >= 0 {
			return m.stopPlay()
		}
	case "j", "down":
		if m.focus < len(m.posts)-1 {
			m.focus++
		}
		m.lastNote = fmt.Sprintf("Focus → %s (%s)", m.posts[m.focus].ID, m.posts[m.focus].Kind)
		if m.variant == timelinevideo.VariantA {
			if m.posts[m.focus].Kind == "video" {
				return m.startPlay(m.focus)
			}
			return m.stopPlay()
		}
	case "k", "up":
		if m.focus > 0 {
			m.focus--
		}
		m.lastNote = fmt.Sprintf("Focus → %s (%s)", m.posts[m.focus].ID, m.posts[m.focus].Kind)
		if m.variant == timelinevideo.VariantA {
			if m.posts[m.focus].Kind == "video" {
				return m.startPlay(m.focus)
			}
			return m.stopPlay()
		}
	case " ":
		if m.variant != timelinevideo.VariantC {
			break
		}
		if m.posts[m.focus].Kind != "video" {
			m.lastNote = "Space: Focus is not a video Post"
			break
		}
		if m.playing == m.focus {
			return m.stopPlay()
		}
		return m.startPlay(m.focus)
	case "enter":
		// Manual toggle for exploration on any variant.
		if m.posts[m.focus].Kind != "video" {
			break
		}
		if m.playing == m.focus {
			return m.stopPlay()
		}
		return m.startPlay(m.focus)
	}
	return m, nil
}

func (m model) postAtRow(y int) int {
	y -= 5
	if y < 0 {
		return -1
	}
	for i, p := range m.posts {
		h := cardHeight(p)
		if y < h {
			return i
		}
		y -= h + 1
	}
	return -1
}

func cardHeight(p timelinevideo.Post) int {
	h := 4 // header + engagement + gaps
	if p.Kind == "photo" || p.Kind == "video" {
		h += timelinevideo.ThumbRows + 2
	}
	return h
}

func (m model) View() string {
	var b strings.Builder
	// Quiet prototype chrome — Reader-like brand line, not a fake dashboard.
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#5AA9FF")).Bold(true).Render("tuitter"))
	b.WriteString("  ")
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8")).Render("prototype · Timeline Video"))
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Faint(true).Render(m.variant.Blurb()))
	b.WriteString("\n\n")

	for i, p := range m.posts {
		st := timelinevideo.CardState{
			Focused: i == m.focus,
			Hovered: i == m.hover,
			Playing: i == m.playing,
		}
		ph := ""
		if payload, ok := m.posters[p.ID]; ok {
			ph = payload.Placeholders
		}
		b.WriteString(timelinevideo.RenderCard(p, st, ph, m.width))
		b.WriteString("\n\n")
	}

	playingID := "∅"
	if m.playing >= 0 {
		playingID = m.posts[m.playing].ID
	}
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#718096")).Render(
		fmt.Sprintf("focus=%d playing=%s frame=%d/%d  ·  %s",
			m.focus, playingID, m.frameIdx+1, len(m.frames), m.lastNote),
	))
	b.WriteString("\n")

	bar := fmt.Sprintf(" ← %s — %s →  ·  j/k Focus  enter toggle  q quit ",
		m.variant, m.variant.Name())
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("235")).
		Background(lipgloss.Color("252")).Padding(0, 1).Render(bar))
	b.WriteString("\n")
	return b.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
