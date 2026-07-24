// xeeting-videospike — PROTOTYPE TUI for Twitter video extract → play model.
//
// Question: does extract → max-bitrate MP4 → play IN the terminal via
// mpv --vo=kitty (Ghostty) feel right?
//
//	go run ./cmd/xeeting-videospike           # interactive
//	go run ./cmd/xeeting-videospike --play    # play fixture 5 in this TTY
//	go run ./cmd/xeeting-videospike --check
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/local/xeeting/internal/prototype/twittervideo"
)

const bold = "\x1b[1m"
const dim = "\x1b[2m"
const reset = "\x1b[0m"

type fixture struct {
	key   string
	label string
	file  string
}

var fixtures = []fixture{
	{"1", "xeeting skip-video (no video_info)", "01-xeeting-skip-video.json"},
	{"2", "bitrate pick + ignore HLS", "02-bitrate-and-hls.json"},
	{"3", "photo + animated_gif", "03-photo-plus-gif.json"},
	{"4", "embeddable=false", "04-not-embeddable.json"},
	{"5", "real sample MP4 (can actually play)", "05-real-sample-mp4.json"},
}

type model struct {
	fixtureDir string
	fixtureIdx int
	atts       []twittervideo.Attachment
	focus      int
	lastPlan   twittervideo.OpenPlan
	lastNote   string
	err        string
}

func main() {
	dir := filepath.Join("testdata", "prototype-twittervideo")
	if _, err := os.Stat(dir); err != nil {
		dir = filepath.Join("..", "..", "testdata", "prototype-twittervideo")
	}
	if len(os.Args) > 1 && os.Args[1] == "--check" {
		if err := selfCheck(dir); err != nil {
			fmt.Fprintf(os.Stderr, "check failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("check ok")
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--play" {
		if err := playFixture(dir, 4); err != nil {
			fmt.Fprintf(os.Stderr, "play failed: %v\n", err)
			os.Exit(1)
		}
		return
	}
	m := model{fixtureDir: dir}
	if err := m.load(0); err != nil {
		fmt.Fprintf(os.Stderr, "load fixture: %v\n", err)
		os.Exit(1)
	}
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "prototype exited: %v\n", err)
		os.Exit(1)
	}
}

func playFixture(dir string, idx int) error {
	path := filepath.Join(dir, fixtures[idx].file)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	atts, err := twittervideo.ParseMediaJSON(data)
	if err != nil {
		return err
	}
	plan := twittervideo.PlanOpen(atts[0], "mpv-kitty")
	if plan.Action != "mpv-kitty" {
		return fmt.Errorf("cannot play: %s", plan.Reason)
	}
	fmt.Fprintf(os.Stderr, "playing in-terminal via mpv --vo=kitty,tct\n  %s\nq to quit mpv\n", plan.URL)
	cmd := exec.Command("mpv", plan.Args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func selfCheck(dir string) error {
	must := func(file, wantPlay, wantSkip string, idx int) error {
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return err
		}
		atts, err := twittervideo.ParseMediaJSON(data)
		if err != nil {
			return err
		}
		if idx >= len(atts) {
			return fmt.Errorf("%s: missing attachment %d", file, idx)
		}
		a := atts[idx]
		if a.PlayURL != wantPlay {
			return fmt.Errorf("%s[%d]: play=%q want %q", file, idx, a.PlayURL, wantPlay)
		}
		if a.SkipReason != wantSkip {
			return fmt.Errorf("%s[%d]: skip=%q want %q", file, idx, a.SkipReason, wantSkip)
		}
		return nil
	}
	if err := must("02-bitrate-and-hls.json", "https://video-high.mp4", "", 0); err != nil {
		return err
	}
	if err := must("01-xeeting-skip-video.json", "", "missing video_info (poster only)", 1); err != nil {
		return err
	}
	if err := must("04-not-embeddable.json", "", "additional_media_info.embeddable=false", 0); err != nil {
		return err
	}
	gif, err := os.ReadFile(filepath.Join(dir, "03-photo-plus-gif.json"))
	if err != nil {
		return err
	}
	atts, err := twittervideo.ParseMediaJSON(gif)
	if err != nil {
		return err
	}
	if len(atts) != 2 || atts[1].PlayURL == "" || atts[0].Kind != twittervideo.KindPhoto {
		return fmt.Errorf("gif fixture unexpected: %+v", atts)
	}
	plan := twittervideo.PlanOpen(atts[1], "mpv-kitty")
	if plan.Action != "mpv-kitty" || len(plan.Args) < 2 || plan.Args[0] != "--vo=kitty,tct" {
		return fmt.Errorf("kitty plan unexpected: %+v", plan)
	}
	return nil
}

func (m *model) load(idx int) error {
	if idx < 0 || idx >= len(fixtures) {
		return fmt.Errorf("fixture index %d", idx)
	}
	path := filepath.Join(m.fixtureDir, fixtures[idx].file)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	atts, err := twittervideo.ParseMediaJSON(data)
	if err != nil {
		return err
	}
	m.fixtureIdx = idx
	m.atts = atts
	m.focus = 0
	m.lastPlan = twittervideo.OpenPlan{}
	m.lastNote = "loaded " + fixtures[idx].file
	m.err = ""
	return nil
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "j", "down":
			if len(m.atts) > 0 {
				m.focus = (m.focus + 1) % len(m.atts)
				m.lastNote = "focus → attachment " + itoa(m.focus)
			}
		case "k", "up":
			if len(m.atts) > 0 {
				m.focus = (m.focus - 1 + len(m.atts)) % len(m.atts)
				m.lastNote = "focus → attachment " + itoa(m.focus)
			}
		case "o":
			m.lastPlan = twittervideo.PlanOpen(m.focused(), "mpv-kitty")
			m.lastNote = "planned in-terminal kitty play (dry)"
		case "w":
			m.lastPlan = twittervideo.PlanOpen(m.focused(), "mpv-window")
			m.lastNote = "planned external window play (dry)"
		case "x":
			m.lastPlan = twittervideo.PlanOpen(m.focused(), "xdg-open")
			m.lastNote = "planned xdg-open (dry)"
		case "m":
			plan := twittervideo.PlanOpen(m.focused(), "mpv-kitty")
			m.lastPlan = plan
			if plan.Action != "mpv-kitty" {
				m.lastNote = "cannot exec: " + plan.Reason
				break
			}
			cmd := exec.Command("mpv", plan.Args...)
			return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
				if err != nil {
					return openDoneMsg{note: "in-terminal mpv exited: " + err.Error()}
				}
				return openDoneMsg{note: "in-terminal mpv finished ok"}
			})
		case "1", "2", "3", "4", "5":
			idx := int(msg.String()[0] - '1')
			if err := m.load(idx); err != nil {
				m.err = err.Error()
			}
		}
	case openDoneMsg:
		m.lastNote = msg.note
	}
	return m, nil
}

type openDoneMsg struct{ note string }

func (m model) focused() twittervideo.Attachment {
	if len(m.atts) == 0 {
		return twittervideo.Attachment{}
	}
	return m.atts[m.focus]
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString(bold + "PROTOTYPE — twitter video in-terminal" + reset + "\n")
	b.WriteString(dim + "Q: extract → max MP4 → mpv --vo=kitty in this TTY — feel right?" + reset + "\n\n")

	fx := fixtures[m.fixtureIdx]
	b.WriteString(bold + "fixture" + reset + "  [" + fx.key + "] " + fx.label + "\n")
	b.WriteString(dim + "file    " + fx.file + reset + "\n\n")

	b.WriteString(bold + "attachments" + reset + "\n")
	for i, a := range m.atts {
		mark := " "
		if i == m.focus {
			mark = ">"
		}
		line := fmt.Sprintf("%s [%d] kind=%-12s poster=%s", mark, i, a.Kind, short(a.PosterURL))
		b.WriteString(line + "\n")
		b.WriteString(fmt.Sprintf("      play=%s openable=%v\n", short(a.PlayURL), a.OpenExternal))
		if a.SkipReason != "" {
			b.WriteString(dim + "      skip=" + a.SkipReason + reset + "\n")
		}
		if len(a.Variants) > 0 {
			raw, _ := json.Marshal(a.Variants)
			b.WriteString(dim + "      variants=" + string(raw) + reset + "\n")
		}
	}

	b.WriteString("\n" + bold + "focused state" + reset + "\n")
	f := m.focused()
	b.WriteString(fmt.Sprintf("  kind=%s  duration_ms=%d  %dx%d  embeddable=%v\n",
		f.Kind, f.DurationMS, f.Width, f.Height, f.Embeddable))
	b.WriteString("  poster: " + null(f.PosterURL) + "\n")
	b.WriteString("  play:   " + null(f.PlayURL) + "\n")
	b.WriteString("  skip:   " + null(f.SkipReason) + "\n")

	b.WriteString("\n" + bold + "last open plan" + reset + "\n")
	if m.lastPlan.Action == "" {
		b.WriteString(dim + "  (none yet — press o / m)" + reset + "\n")
	} else {
		b.WriteString(fmt.Sprintf("  action=%s\n  url=%s\n  reason=%s\n  args=%v\n",
			m.lastPlan.Action, null(m.lastPlan.URL), m.lastPlan.Reason, m.lastPlan.Args))
	}

	b.WriteString("\n" + bold + "note" + reset + "  " + m.lastNote + "\n")
	if m.err != "" {
		b.WriteString(bold + "err" + reset + "   " + m.err + "\n")
	}

	b.WriteString("\n")
	b.WriteString(bold + "[1-5]" + reset + dim + " fixtures  " + reset)
	b.WriteString(bold + "[j/k]" + reset + dim + " focus  " + reset)
	b.WriteString(bold + "[o]" + reset + dim + " plan kitty  " + reset)
	b.WriteString(bold + "[m]" + reset + dim + " play in terminal  " + reset)
	b.WriteString(bold + "[w]" + reset + dim + " plan window  " + reset)
	b.WriteString(bold + "[q]" + reset + dim + " quit" + reset + "\n")
	return b.String()
}

func short(s string) string {
	if s == "" {
		return "∅"
	}
	if len(s) > 48 {
		return s[:45] + "..."
	}
	return s
}

func null(s string) string {
	if s == "" {
		return "∅"
	}
	return s
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}
