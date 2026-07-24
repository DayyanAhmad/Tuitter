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
	linkStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5AA9FF")).
			Underline(true)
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

// RepliesLoader loads a page of replies for a Post under Detail.
// Pass an empty cursor for the first page; a non-empty cursor requests the next page.
type RepliesLoader interface {
	LoadReplies(ctx context.Context, postID, cursor string) (posts []domain.Post, nextCursor string, err error)
}

type viewMode int

const (
	modeTimeline viewMode = iota
	modeDetail
)

// Model is the Reader state and its Focus.
type Model struct {
	posts          []domain.Post
	focus          int
	mode           viewMode
	mediaIndex     int // Detail carousel index for the Focused Post
	help           bool
	linkPicker     bool // u overlay listing Focused/Detail Post body links
	loader         TimelineLoader
	likeToggler    LikeToggler
	repliesLoader  RepliesLoader
	fetcher        mediaFetcher
	seedKitty      func(transmit, placement string) tea.Cmd
	urlActions     urlActions
	loadErr        error
	likeErr        error
	urlErr         error
	urlErrBody     bool // true when urlErr is from body link open (u picker)
	likePending    bool
	expired        bool
	width          int
	height         int
	mediaGen       uint64
	nextImageID    uint32
	media          map[string]activeMedia
	replies        []domain.Post
	repliesLoading bool
	repliesReady   bool
	repliesErr     error
	repliesCursor  string // opaque next-page token; empty means end of list
	repliesGen     uint64
	detailScroll   int // line offset into Detail content (Post + replies)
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

// WithRepliesLoader attaches a replies fetcher used when opening Detail.
func (m Model) WithRepliesLoader(loader RepliesLoader) Model {
	m.repliesLoader = loader
	return m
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
		m.focus = 0
		m.mediaIndex = 0
		m.mode = modeTimeline
		m.media = nil
		m.detailScroll = 0
		m.replies = nil
		m.repliesLoading = false
		m.repliesReady = false
		m.repliesErr = nil
		m.repliesCursor = ""
		m.repliesGen++
		m.loadErr = nil
		return m.reloadMediaFresh()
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
		m.urlErrBody = actioned.body
		return m, nil
	}

	if loaded, ok := msg.(repliesLoadedMsg); ok {
		// Auth expiry hard-stops even if the user left Detail (gen bumped via Esc /
		// re-Enter) before the fetch returned — same as Timeline/Like.
		if errors.Is(loaded.err, xclient.ErrSessionExpired) {
			return m.expireSession(), tea.Quit
		}
		if loaded.gen != m.repliesGen {
			return m, nil
		}
		m.repliesLoading = false
		if loaded.err != nil {
			if !loaded.append {
				m.replies = nil
			}
			m.repliesErr = loaded.err
			m.repliesReady = true
			return m, nil
		}
		m.repliesErr = nil
		if loaded.append {
			m.replies = append(m.replies, loaded.posts...)
		} else {
			m.replies = loaded.posts
		}
		m.repliesCursor = loaded.nextCursor
		m.repliesReady = true
		return m, nil
	}

	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = size.Width
		m.height = size.Height
		m.media = nil
		return m.reloadMediaFresh()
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

	if m.linkPicker {
		switch key.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc", "u":
			m.linkPicker = false
			return m, nil
		case "?":
			m.linkPicker = false
			m.help = true
			return m, nil
		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			n := int(key.String()[0] - '0')
			if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
				m.linkPicker = false
				return m, nil
			}
			links := pickableBodyLinks(m.posts[m.focus])
			if n < 1 || n > len(links) {
				return m, nil
			}
			return m.runOpenBodyLink(links[n-1].Target)
		default:
			return m, nil
		}
	}

	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "?":
		m.help = !m.help
	case "u":
		if len(m.posts) > 0 {
			m.help = false
			m.linkPicker = true
		}
	case "enter":
		if m.mode == modeTimeline && len(m.posts) > 0 {
			m.mode = modeDetail
			m.mediaIndex = 0
			m.media = nil
			m.detailScroll = 0
			m.linkPicker = false
			m.replies = nil
			m.repliesLoading = m.repliesLoader != nil
			m.repliesReady = false
			m.repliesErr = nil
			m.repliesCursor = ""
			m.repliesGen++
			gen := m.repliesGen
			postID := m.posts[m.focus].ID
			var mediaCmd tea.Cmd
			m, mediaCmd = m.reloadMediaFresh()
			return m, tea.Batch(mediaCmd, m.loadReplies(postID, "", gen, false))
		}
	case "esc":
		if m.mode == modeDetail {
			m.mode = modeTimeline
			m.mediaIndex = 0
			m.media = nil
			m.detailScroll = 0
			m.linkPicker = false
			m.replies = nil
			m.repliesLoading = false
			m.repliesReady = false
			m.repliesErr = nil
			m.repliesCursor = ""
			m.repliesGen++
			return m.reloadMediaFresh()
		}
	case "m":
		if m.mode == modeDetail && m.repliesCursor != "" && !m.repliesLoading && m.repliesLoader != nil {
			m.repliesLoading = true
			m.repliesErr = nil
			gen := m.repliesGen
			postID := m.posts[m.focus].ID
			cursor := m.repliesCursor
			return m, m.loadReplies(postID, cursor, gen, true)
		}
	case "n":
		if m.mode == modeDetail {
			m.cycleMedia(1)
			m.media = nil
			return m.reloadMediaFresh()
		}
	case "p":
		if m.mode == modeDetail {
			m.cycleMedia(-1)
			m.media = nil
			return m.reloadMediaFresh()
		}
	case "j", "down":
		if m.mode == modeDetail {
			m.detailScroll++
			m.clampDetailScroll()
			return m, nil
		}
		if m.mode == modeTimeline && m.focus < len(m.posts)-1 {
			m.focus++
			return m.reloadMedia()
		}
	case "k", "up":
		if m.mode == modeDetail {
			m.detailScroll--
			m.clampDetailScroll()
			return m, nil
		}
		if m.mode == modeTimeline && m.focus > 0 {
			m.focus--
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
	top := m.chromeTop()
	if m.expired {
		top += errorStyle.Render("Session expired; Session cookies must be re-imported.")
		return m.pinFooter(top, "")
	}

	footer := m.footerBlock()
	var body strings.Builder
	body.WriteString(top)
	if m.mode == modeDetail {
		body.WriteString(m.windowedDetailView(m.detailContentAvail()))
	} else {
		start, end := m.visibleRange()
		for index := start; index < end; index++ {
			body.WriteString(m.postView(m.posts[index], index == m.focus))
			if index < end-1 {
				body.WriteString("\n\n")
			}
		}
	}
	return m.pinFooter(body.String(), footer)
}

// chromeTop is brand + view label + load/like/url error banners above page content.
func (m Model) chromeTop() string {
	var top strings.Builder
	top.WriteString(brandStyle.Render("tuitter"))
	top.WriteString("\n")
	if m.mode == modeDetail {
		top.WriteString(viewStyle.Render("detail"))
	} else {
		top.WriteString(viewStyle.Render("home"))
	}
	top.WriteString("\n\n")
	if m.expired {
		return top.String()
	}
	if m.loadErr != nil {
		top.WriteString(errorStyle.Render("Could not refresh Timeline: " + m.loadErr.Error()))
		top.WriteString("\n\n")
	}
	if m.likeErr != nil {
		top.WriteString(errorStyle.Render("Could not update Like: " + m.likeErr.Error()))
		top.WriteString("\n\n")
	}
	if m.urlErr != nil {
		prefix := "Could not use Post URL: "
		if m.urlErrBody {
			prefix = "Could not open body link: "
		}
		top.WriteString(errorStyle.Render(prefix + m.urlErr.Error()))
		top.WriteString("\n\n")
	}
	return top.String()
}

// footerBlock is the help / link-picker overlay (if open) plus the status footer.
func (m Model) footerBlock() string {
	footer := footerStyle.Render(m.footerText())
	if m.linkPicker {
		footer = helpStyle.Render(m.linkPickerText()) + "\n" + footer
	} else if m.help {
		footer = helpStyle.Render(m.helpText()) + "\n" + footer
	}
	return footer
}

// detailContentAvail is how many terminal lines Detail content may occupy.
// Matches View's chrome/footer math (including error banners). height <= 0 → 0 (no budget).
func (m Model) detailContentAvail() int {
	if m.height <= 0 {
		return 0
	}
	avail := m.height - lipgloss.Height(m.chromeTop()) - lipgloss.Height(m.footerBlock()) + 1
	if avail < 1 {
		return 1
	}
	return avail
}

// pinFooter pads the main content so the footer sits on the last terminal row(s).
func (m Model) pinFooter(top, footer string) string {
	if footer == "" {
		return top + "\n"
	}
	if m.height <= 0 {
		return top + "\n\n" + footer + "\n"
	}
	topLines := lipgloss.Height(top)
	footerLines := lipgloss.Height(footer)
	// top + "\n"*pad + footer yields topLines + footerLines + pad - 1 lines.
	pad := m.height - topLines - footerLines + 1
	if pad < 1 {
		pad = 1
	}
	return top + strings.Repeat("\n", pad) + footer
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
		more := ""
		if m.repliesCursor != "" {
			more = "  ·  m more"
		}
		return fmt.Sprintf("%s  ·  j/k scroll%s  ·  n/p media  ·  l like  ·  o open  ·  y copy  ·  esc back  ·  ? help  ·  q quit", media, more)
	}
	if len(m.posts) > 0 {
		return fmt.Sprintf("%d/%d  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit", m.focus+1, len(m.posts))
	}
	return "0/0  ·  enter detail  ·  l like  ·  o open  ·  y copy  ·  r refresh  ·  ? help  ·  q quit"
}

func (m Model) helpText() string {
	if m.mode == modeDetail {
		return "detail keys\n\nj / ↓  scroll down\nk / ↑  scroll up\nm      load more replies\nn / p  next/previous Media\nl      like/unlike Post\nu      list body links\no      open Post URL\ny      copy Post URL\nesc    back to Timeline\n?      close help\nq      quit"
	}
	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\nu      list body links\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
}

func (m Model) detailView() string {
	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
		return metaStyle.Render("No Post")
	}
	view := m.postView(m.posts[m.focus], true)
	view += "\n\n" + m.repliesSection()
	return view
}

// windowedDetailView returns Detail content clipped to avail terminal lines.
// Line slicing preserves per-row Kitty placeholder FG SGR (no re-styling).
// avail <= 0 means no height budget yet — return the full page.
func (m Model) windowedDetailView(avail int) string {
	content := m.detailView()
	if avail <= 0 {
		return content
	}
	lines := strings.Split(content, "\n")
	maxScroll := len(lines) - avail
	if maxScroll < 0 {
		maxScroll = 0
	}
	scroll := m.detailScroll
	if scroll > maxScroll {
		scroll = maxScroll
	}
	if scroll < 0 {
		scroll = 0
	}
	end := scroll + avail
	if end > len(lines) {
		end = len(lines)
	}
	if scroll >= len(lines) {
		return ""
	}
	return strings.Join(lines[scroll:end], "\n")
}

func (m *Model) clampDetailScroll() {
	if m.detailScroll < 0 {
		m.detailScroll = 0
	}
	if m.mode != modeDetail || m.height <= 0 {
		return
	}
	lines := strings.Split(m.detailView(), "\n")
	avail := m.detailContentAvail()
	maxScroll := len(lines) - avail
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.detailScroll > maxScroll {
		m.detailScroll = maxScroll
	}
}

// replyThreadIndent marks reply rows as under the original Detail Post.
const replyThreadIndent = "  │ "

func (m Model) repliesSection() string {
	if m.repliesLoading && len(m.replies) == 0 {
		return indentLines(replyThreadIndent, metaStyle.Render("Loading replies…"))
	}
	if m.repliesErr != nil && len(m.replies) == 0 {
		return indentLines(replyThreadIndent, errorStyle.Render("Could not load replies: "+m.repliesErr.Error()))
	}
	if !m.repliesReady && len(m.replies) == 0 {
		return ""
	}
	if len(m.replies) == 0 {
		return indentLines(replyThreadIndent, metaStyle.Render("No replies"))
	}
	var b strings.Builder
	for i, reply := range m.replies {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(m.replyRowView(reply))
	}
	if m.repliesLoading {
		b.WriteString("\n\n")
		b.WriteString(indentLines(replyThreadIndent, metaStyle.Render("Loading more replies…")))
	} else if m.repliesCursor != "" {
		b.WriteString("\n\n")
		b.WriteString(indentLines(replyThreadIndent, metaStyle.Render("More replies · press m")))
	}
	if m.repliesErr != nil {
		b.WriteString("\n\n")
		b.WriteString(indentLines(replyThreadIndent, errorStyle.Render("Could not load replies: "+m.repliesErr.Error())))
	}
	return b.String()
}

func (m Model) replyRowView(post domain.Post) string {
	header := fmt.Sprintf("%s  %s  %s",
		nameStyle.Render(post.DisplayName),
		handleStyle.Render(post.Handle),
		metaStyle.Render(post.RelativeTime),
	)
	likeLabel := "Like"
	if post.Liked {
		likeLabel = "Liked"
	}
	engagement := metaStyle.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
	width := m.width
	if width <= 0 {
		width = 80
	}
	bodyWidth := width - lipgloss.Width(replyThreadIndent)
	if bodyWidth < 1 {
		bodyWidth = 1
	}
	body := lipgloss.NewStyle().Width(bodyWidth).Render(styledPostBody(post))
	view := header + "\n" + body
	if marker := replyPhotoMarker(post.MediaURLs); marker != "" {
		view += "\n" + metaStyle.Render(marker)
	}
	view += "\n" + engagement
	return indentLines(replyThreadIndent, view)
}

// replyPhotoMarker is a compact text-only hint when a reply has Media.
// Detail never renders Kitty placeholders for reply rows.
func replyPhotoMarker(urls []string) string {
	n := len(urls)
	if n == 0 {
		return ""
	}
	if n == 1 {
		return "1 photo"
	}
	return fmt.Sprintf("%d photos", n)
}

// visibleRange returns the inclusive-exclusive Post slice for the current page.
// Packs Posts around Focus until the terminal height is filled.
func (m Model) visibleRange() (start, end int) {
	n := len(m.posts)
	if n == 0 {
		return 0, 0
	}
	if m.focus < 0 {
		m.focus = 0
	}
	if m.focus >= n {
		m.focus = n - 1
	}

	budget := m.height - 6 // brand, view, gaps, footer
	if budget < 12 {
		budget = 12
	}

	start, end = m.focus, m.focus+1
	used := m.estimatePostLines(m.focus)
	growUp, growDown := true, true
	for used < budget && (growUp || growDown) {
		progress := false
		if growUp && start > 0 {
			need := m.estimatePostLines(start - 1)
			if used+need <= budget {
				start--
				used += need
				progress = true
			} else {
				growUp = false
			}
		}
		if growDown && end < n {
			need := m.estimatePostLines(end)
			if used+need <= budget {
				end++
				used += need
				progress = true
			} else {
				growDown = false
			}
		}
		if !progress {
			break
		}
	}
	return start, end
}

func (m Model) estimatePostLines(index int) int {
	if index < 0 || index >= len(m.posts) {
		return 0
	}
	post := m.posts[index]

	if m.mode == modeTimeline && m.timelineWide() && len(post.MediaURLs) > 0 {
		thumbCols, thumbRows := m.timelineThumbCells()
		cardLines := m.timelineMediaCardLineCount(styledPostBody(post), thumbCols, thumbRows)
		return 1 + cardLines + 1 + 1
	}

	// header + wrapped body + engagement + blank gap
	lines := 1 + lipgloss.Height(m.postBody(post)) + 1 + 1
	if len(post.MediaURLs) > 0 {
		_, rows := m.mediaCells()
		lines += rows
	}
	return lines
}

type timelineLoadedMsg struct {
	posts []domain.Post
	err   error
}

type repliesLoadedMsg struct {
	posts      []domain.Post
	nextCursor string
	err        error
	gen        uint64
	append     bool
}

type likeToggledMsg struct {
	postID string
	liked  bool
	err    error
}

type urlActionedMsg struct {
	err  error
	body bool // true when the action opened a body link Target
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

func (m Model) loadReplies(postID, cursor string, gen uint64, appendPage bool) tea.Cmd {
	if m.repliesLoader == nil {
		return nil
	}
	loader := m.repliesLoader
	return func() tea.Msg {
		posts, nextCursor, err := loader.LoadReplies(context.Background(), postID, cursor)
		return repliesLoadedMsg{posts: posts, nextCursor: nextCursor, err: err, gen: gen, append: appendPage}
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
		m.urlErrBody = false
		return m, nil
	}

	postURL, err := validPostURL(m.posts[m.focus].URL)
	if err != nil {
		m.urlErr = err
		m.urlErrBody = false
		return m, nil
	}
	if action == nil {
		m.urlErr = errors.New("Post URL action is unavailable")
		m.urlErrBody = false
		return m, nil
	}

	m.urlErr = nil
	m.urlErrBody = false
	return m, func() tea.Msg {
		return urlActionedMsg{err: action(postURL)}
	}
}

func (m Model) expireSession() Model {
	m.posts = nil
	m.focus = 0
	m.mode = modeTimeline
	m.mediaIndex = 0
	m.media = nil
	m.detailScroll = 0
	m.linkPicker = false
	m.replies = nil
	m.repliesLoading = false
	m.repliesReady = false
	m.repliesErr = nil
	m.repliesCursor = ""
	m.repliesGen++
	m.loadErr = nil
	m.likeErr = nil
	m.urlErr = nil
	m.urlErrBody = false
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

	hasMedia := len(post.MediaURLs) > 0
	if m.mode == modeTimeline && m.timelineWide() && hasMedia {
		thumbCols, thumbRows := m.timelineThumbCells()
		thumb := m.mediaThumbBlock(post.ID, thumbCols, thumbRows)
		if hint := mediaExtraHint(post.MediaURLs); hint != "" {
			thumb = overlayThumbHint(thumb, hint, thumbCols)
		}
		card := m.timelineMediaCard(thumb, styledPostBody(post), thumbCols, thumbRows)
		return header + "\n" + indentLines("  ", card) + "\n  " + engagement
	}

	view := header + "\n" + m.postBody(post)
	if hasMedia {
		var block string
		if m.mode == modeTimeline && !m.timelineWide() {
			thumbCols, thumbRows := m.timelineThumbCells()
			block = m.stackedTimelineMediaBlock(post.ID, thumbCols, thumbRows)
		} else if line := m.mediaLine(post.ID, focused); line != "" {
			block = line
		}
		if block != "" {
			if m.mode == modeTimeline {
				if hint := mediaExtraHint(post.MediaURLs); hint != "" {
					cols, _ := m.mediaCells()
					block = overlayThumbHint(block, hint, cols)
				}
			}
			view += "\n" + indentLines("  ", block)
		}
	}
	view += "\n  " + engagement
	return view
}

func (m Model) postBody(post domain.Post) string {
	width := m.width
	if width <= 0 {
		width = 80
	}
	// Indent inside the width so wrapped lines stay within the terminal.
	// Color is already applied in styledPostBody; Width/Padding only here.
	return lipgloss.NewStyle().Width(width).PaddingLeft(2).Render(styledPostBody(post))
}

func indentLines(prefix, block string) string {
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}
