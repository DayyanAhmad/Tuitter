package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/domain"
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
)

// Model is the static Reader state and its Focus.
type Model struct {
	posts []domain.Post
	focus int
	help  bool
}

// NewModel creates a Reader with Focus on the first Post.
func NewModel(posts []domain.Post) Model {
	return Model{posts: posts}
}

func (m Model) Init() tea.Cmd {
	return nil
}

// Update applies provisional Reader keyboard bindings.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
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

	for index, post := range m.posts {
		body.WriteString(m.postView(post, index == m.focus))
		if index < len(m.posts)-1 {
			body.WriteString("\n\n")
		}
	}

	if len(m.posts) > 0 {
		fmt.Fprintf(&body, "\n\n%s", footerStyle.Render(fmt.Sprintf("%d/%d  ·  ? help  ·  q quit", m.focus+1, len(m.posts))))
	} else {
		body.WriteString("\n\n" + footerStyle.Render("0/0  ·  ? help  ·  q quit"))
	}

	if m.help {
		body.WriteString("\n\n")
		body.WriteString(helpStyle.Render("reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\n?      close help\nq      quit"))
	}

	return body.String() + "\n"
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
