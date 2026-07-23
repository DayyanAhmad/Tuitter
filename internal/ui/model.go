package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/domain"
	"github.com/local/xeeting/internal/xclient"
)

var (
	brandStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5AA9FF")).
			Bold(true)
	viewStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))
	nameStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E5EEF9")).
			Bold(true)
	focusedNameStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7DB7FF")).
				Bold(true)
	handleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8B9BB2"))
	textStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D6DEEA"))
	metaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#718096"))
	focusedMetaStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#76A9E8"))
	caretStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5AA9FF")).
			Bold(true)
	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#718096"))
	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D6DEEA")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#5AA9FF")).
			Padding(1, 2)
	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FCA5A5")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#EF4444")).
			Padding(0, 1)
)

// TimelineLoader loads Posts for the Reader. It lets the UI remain independent
// of X's HTTP and Session details.
type TimelineLoader interface {
	LoadHomeTimeline(context.Context) ([]domain.Post, error)
}

// Model is the Reader state and its Focus.
type Model struct {
	posts   []domain.Post
	focus   int
	help    bool
	loader  TimelineLoader
	loadErr error
	expired bool
}

// NewModel creates a Reader with Focus on the first Post.
func NewModel(posts []domain.Post) Model {
	return Model{posts: posts}
}

// NewLiveModel creates a Reader that loads and refreshes its Timeline through
// loader. Initial Posts may be supplied while a refresh is in progress.
func NewLiveModel(posts []domain.Post, loader TimelineLoader) Model {
	return Model{posts: posts, loader: loader}
}

func (m Model) Init() tea.Cmd {
	return m.loadTimeline()
}

// Update applies provisional Reader keyboard bindings.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if loaded, ok := msg.(timelineLoadedMsg); ok {
		if errors.Is(loaded.err, xclient.ErrSessionExpired) {
			m.posts = nil
			m.focus = 0
			m.loadErr = nil
			m.expired = true
			return m, nil
		}
		if loaded.err != nil {
			m.loadErr = loaded.err
			return m, nil
		}
		m.posts = loaded.posts
		if m.focus >= len(m.posts) {
			m.focus = max(0, len(m.posts)-1)
		}
		m.loadErr = nil
		return m, nil
	}

	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if m.expired {
		if key.String() == "q" || key.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m, nil
	}

	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "?":
		m.help = !m.help
	case "j", "down":
		if m.focus < len(m.posts)-1 {
			m.focus++
		}
	case "k", "up":
		if m.focus > 0 {
			m.focus--
		}
	case "r":
		if m.loader != nil {
			return m, m.loadTimeline()
		}
	}

	return m, nil
}

// View renders the Reader chrome and the current Timeline.
func (m Model) View() string {
	var body strings.Builder

	body.WriteString(brandStyle.Render("xeeting"))
	body.WriteString("\n")
	body.WriteString(viewStyle.Render("home"))
	body.WriteString("\n\n")

	if m.expired {
		body.WriteString(errorStyle.Render("Session expired; please re-import auth_token and ct0, then restart xeeting."))
		return body.String() + "\n"
	}

	if m.loadErr != nil {
		body.WriteString(errorStyle.Render("Could not refresh Timeline: " + m.loadErr.Error()))
		body.WriteString("\n\n")
	}

	for index, post := range m.posts {
		body.WriteString(m.postView(post, index == m.focus))
		if index < len(m.posts)-1 {
			body.WriteString("\n\n")
		}
	}

	if len(m.posts) > 0 {
		fmt.Fprintf(&body, "\n\n%s", footerStyle.Render(fmt.Sprintf("%d/%d  ·  r refresh  ·  ? help  ·  q quit", m.focus+1, len(m.posts))))
	} else {
		body.WriteString("\n\n" + footerStyle.Render("0/0  ·  r refresh  ·  ? help  ·  q quit"))
	}

	if m.help {
		body.WriteString("\n\n")
		body.WriteString(helpStyle.Render("reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nr      refresh Timeline\n?      close help\nq      quit"))
	}

	return body.String() + "\n"
}

type timelineLoadedMsg struct {
	posts []domain.Post
	err   error
}

func (m Model) loadTimeline() tea.Cmd {
	if m.loader == nil {
		return nil
	}
	return func() tea.Msg {
		posts, err := m.loader.LoadHomeTimeline(context.Background())
		return timelineLoadedMsg{posts: posts, err: err}
	}
}

func (m Model) postView(post domain.Post, focused bool) string {
	caret := " "
	name := nameStyle.Render(post.DisplayName)
	meta := metaStyle
	if focused {
		caret = caretStyle.Render(">")
		name = focusedNameStyle.Render(post.DisplayName)
		meta = focusedMetaStyle
	}

	header := fmt.Sprintf("%s %s  %s  %s", caret, name, handleStyle.Render(post.Handle), meta.Render(post.RelativeTime))
	engagement := meta.Render(fmt.Sprintf("↩ %d    ♥ %d", post.ReplyCount, post.LikeCount))

	return header + "\n" + textStyle.Render("  "+post.Text) + "\n" + "  " + engagement
}
