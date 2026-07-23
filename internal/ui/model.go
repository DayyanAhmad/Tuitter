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

// LikeToggler toggles a Like on a Post. It lets the UI remain independent of
// X's HTTP and Session details.
type LikeToggler interface {
	ToggleLike(context.Context, string, bool) error
}

type viewMode int

const (
	modeTimeline viewMode = iota
	modeDetail
)

// Model is the Reader state and its Focus.
type Model struct {
	posts       []domain.Post
	focus       int
	mode        viewMode
	mediaIndex  int // Detail carousel index for the Focused Post
	help        bool
	loader      TimelineLoader
	likeToggler LikeToggler
	fetcher     mediaFetcher
	seedKitty   func(transmit, placement string) tea.Cmd
	urlActions  urlActions
	loadErr     error
	likeErr     error
	urlErr      error
	likePending bool
	expired     bool
	width       int
	height      int
	mediaGen    uint64
	nextImageID uint32
	active      activeMedia
}

// NewModel creates a Reader with Focus on the first Post.
func NewModel(posts []domain.Post) Model {
	return Model{
		posts:       posts,
		urlActions:  defaultURLActions(),
		seedKitty:   defaultSeedKitty,
		nextImageID: 100,
	}
}

// NewLiveModel creates a Reader that loads and refreshes its Timeline through
// loader and toggles Likes through likeToggler. Initial Posts may be supplied
// while a refresh is in progress.
func NewLiveModel(posts []domain.Post, loader TimelineLoader, likeToggler LikeToggler) Model {
	return Model{
		posts:       posts,
		loader:      loader,
		likeToggler: likeToggler,
		fetcher:     newHTTPMediaFetcher(),
		urlActions:  defaultURLActions(),
		seedKitty:   defaultSeedKitty,
		nextImageID: 100,
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadTimeline()
}

// Update applies provisional Reader keyboard bindings.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if loaded, ok := msg.(timelineLoadedMsg); ok {
		if errors.Is(loaded.err, xclient.ErrSessionExpired) {
			return m.expireSession(), tea.Quit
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
		m.active = activeMedia{}
		return m.reloadMedia()
	}

	if ready, ok := msg.(mediaReadyMsg); ok {
		return m.applyMediaReady(ready)
	}
	if _, ok := msg.(kittySeededMsg); ok {
		return m, nil
	}

	if toggled, ok := msg.(likeToggledMsg); ok {
		m.likePending = false
		if errors.Is(toggled.err, xclient.ErrSessionExpired) {
			return m.expireSession(), tea.Quit
		}
		if toggled.err != nil {
			for index := range m.posts {
				if m.posts[index].ID != toggled.postID {
					continue
				}
				m.posts[index].Liked = toggled.liked
				if toggled.liked {
					m.posts[index].LikeCount++
				} else {
					m.posts[index].LikeCount = max(0, m.posts[index].LikeCount-1)
				}
				break
			}
			m.likeErr = toggled.err
		}
		return m, nil
	}

	if actioned, ok := msg.(urlActionedMsg); ok {
		m.urlErr = actioned.err
		return m, nil
	}

	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = size.Width
		m.height = size.Height
		m.active = activeMedia{}
		return m.reloadMedia()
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
	case "enter":
		if m.mode == modeTimeline && len(m.posts) > 0 {
			m.mode = modeDetail
			m.mediaIndex = 0
			m.active = activeMedia{}
			return m.reloadMedia()
		}
	case "esc":
		if m.mode == modeDetail {
			m.mode = modeTimeline
			m.mediaIndex = 0
			m.active = activeMedia{}
			return m.reloadMedia()
		}
	case "n":
		if m.mode == modeDetail {
			m.cycleMedia(1)
			m.active = activeMedia{}
			return m.reloadMedia()
		}
	case "p":
		if m.mode == modeDetail {
			m.cycleMedia(-1)
			m.active = activeMedia{}
			return m.reloadMedia()
		}
	case "j", "down":
		if m.mode == modeTimeline && m.focus < len(m.posts)-1 {
			m.focus++
			m.active = activeMedia{}
			return m.reloadMedia()
		}
	case "k", "up":
		if m.mode == modeTimeline && m.focus > 0 {
			m.focus--
			m.active = activeMedia{}
			return m.reloadMedia()
		}
	case "r":
		if m.mode == modeTimeline && m.loader != nil {
			return m, m.loadTimeline()
		}
	case "l":
		if m.likeToggler != nil && !m.likePending && len(m.posts) > 0 {
			post := &m.posts[m.focus]
			liked := post.Liked
			post.Liked = !liked
			if post.Liked {
				post.LikeCount++
			} else {
				post.LikeCount = max(0, post.LikeCount-1)
			}
			m.likeErr = nil
			m.likePending = true
			return m, m.toggleLike(post.ID, liked)
		}
	case "o":
		return m.runURLAction(m.urlActions.open)
	case "y":
		return m.runURLAction(m.urlActions.copy)
	}

	return m, nil
}

func (m *Model) cycleMedia(delta int) {
	if m.focus < 0 || m.focus >= len(m.posts) {
		return
	}
	n := len(m.posts[m.focus].MediaURLs)
	if n == 0 {
		return
	}
	m.mediaIndex = (m.mediaIndex + delta%n + n) % n
}

// View renders the Reader chrome and either the Timeline page or Detail.
func (m Model) View() string {
	var body strings.Builder

	body.WriteString(brandStyle.Render("xeeting"))
	body.WriteString("\n")
	if m.mode == modeDetail {
		body.WriteString(viewStyle.Render("detail"))
	} else {
		body.WriteString(viewStyle.Render("home"))
	}
	body.WriteString("\n\n")

	if m.expired {
		body.WriteString(errorStyle.Render("Session expired; Session cookies must be re-imported."))
		return body.String() + "\n"
	}

	if m.loadErr != nil {
		body.WriteString(errorStyle.Render("Could not refresh Timeline: " + m.loadErr.Error()))
		body.WriteString("\n\n")
	}
	if m.likeErr != nil {
		body.WriteString(errorStyle.Render("Could not update Like: " + m.likeErr.Error()))
		body.WriteString("\n\n")
	}
	if m.urlErr != nil {
		body.WriteString(errorStyle.Render("Could not use Post URL: " + m.urlErr.Error()))
		body.WriteString("\n\n")
	}

	if m.mode == modeDetail {
		body.WriteString(m.detailView())
	} else {
		start, end := m.visibleRange()
		for index := start; index < end; index++ {
			body.WriteString(m.postView(m.posts[index], index == m.focus))
			if index < end-1 {
				body.WriteString("\n\n")
			}
		}
	}

	body.WriteString("\n\n" + footerStyle.Render(m.footerText()))

	if m.help {
		body.WriteString("\n\n")
		body.WriteString(helpStyle.Render(m.helpText()))
	}

	return body.String() + "\n"
}

func (m Model) footerText() string {
	if m.mode == modeDetail {
		media := "0/0"
		if len(m.posts) > 0 {
			n := len(m.posts[m.focus].MediaURLs)
			if n > 0 {
				media = fmt.Sprintf("%d/%d", m.mediaIndex+1, n)
			}
		}
		return fmt.Sprintf("%s  ·  n/p media  ·  l like  ·  o open  ·  y copy  ·  esc back  ·  ? help  ·  q quit", media)
	}
	if len(m.posts) > 0 {
		return fmt.Sprintf("%d/%d  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit", m.focus+1, len(m.posts))
	}
	return "0/0  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit"
}

func (m Model) helpText() string {
	if m.mode == modeDetail {
		return "detail keys\n\nn / p  next/previous Media\nl      like/unlike Post\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
	}
	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
}

func (m Model) detailView() string {
	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
		return metaStyle.Render("No Post")
	}
	return m.postView(m.posts[m.focus], true)
}

// visibleRange returns the inclusive-exclusive Post slice for the current page.
// Keeps Focus on-screen while limiting how many Posts Bubble Tea redraws.
func (m Model) visibleRange() (start, end int) {
	n := len(m.posts)
	if n == 0 {
		return 0, 0
	}
	page := m.pageSize()
	if page >= n {
		return 0, n
	}
	start = m.focus - page/2
	if start < 0 {
		start = 0
	}
	end = start + page
	if end > n {
		end = n
		start = max(0, end-page)
	}
	return start, end
}

func (m Model) pageSize() int {
	const chromeLines = 6
	linesPerPost := 7
	if m.active.ready || m.active.loading {
		_, rows := m.mediaCells()
		linesPerPost = 7 + rows
	}
	if m.height > chromeLines+linesPerPost {
		size := (m.height - chromeLines) / linesPerPost
		return min(8, max(1, size))
	}
	return 1
}

type timelineLoadedMsg struct {
	posts []domain.Post
	err   error
}

type likeToggledMsg struct {
	postID string
	liked  bool
	err    error
}

type urlActionedMsg struct {
	err error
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

func (m Model) toggleLike(postID string, liked bool) tea.Cmd {
	return func() tea.Msg {
		err := m.likeToggler.ToggleLike(context.Background(), postID, liked)
		return likeToggledMsg{postID: postID, liked: liked, err: err}
	}
}

func (m Model) runURLAction(action func(string) error) (tea.Model, tea.Cmd) {
	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
		m.urlErr = errors.New("Focused Post has no valid Post URL")
		return m, nil
	}

	postURL, err := validPostURL(m.posts[m.focus].URL)
	if err != nil {
		m.urlErr = err
		return m, nil
	}
	if action == nil {
		m.urlErr = errors.New("Post URL action is unavailable")
		return m, nil
	}

	m.urlErr = nil
	return m, func() tea.Msg {
		return urlActionedMsg{err: action(postURL)}
	}
}

func (m Model) expireSession() Model {
	m.posts = nil
	m.focus = 0
	m.mode = modeTimeline
	m.mediaIndex = 0
	m.active = activeMedia{}
	m.loadErr = nil
	m.likeErr = nil
	m.urlErr = nil
	m.likePending = false
	m.expired = true
	return m
}

// SessionExpired reports whether the Reader stopped because X rejected its
// Session. The application uses it to return to the Session import flow.
func (m Model) SessionExpired() bool {
	return m.expired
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
	likeLabel := "Like"
	if post.Liked {
		likeLabel = "Liked"
	}
	engagement := meta.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))

	view := header + "\n" + textStyle.Render("  "+post.Text) + "\n" + "  " + engagement
	if line := m.mediaLine(post.ID, focused); line != "" {
		view += "\n" + indentLines("  ", line)
	}
	return view
}

func indentLines(prefix, block string) string {
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}
