package ui

import (
	"context"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/domain"
	"github.com/local/xeeting/internal/kittyimg"
)

const (
	timelineWideMinWidth = 60
	timelineThumbMaxCols = 24
	timelineThumbMaxRows = 8
)

// mediaPrefetch is how many Posts above/below the visible page to start
// loading Media for, so scrolling feels seamless.
const mediaPrefetch = 4

type activeMedia struct {
	postID       string
	index        int
	url          string
	imageID      uint32
	placeholders string
	transmit     string
	placement    string
	ready        bool
	loading      bool
	err          error
}

type mediaTarget struct {
	postID string
	url    string
	index  int
}

type mediaReadyMsg struct {
	generation uint64
	postID     string
	index      int
	url        string
	imageID    uint32
	payload    kittyimg.Payload
	err        error
}

type kittySeededMsg struct{}

func defaultSeedKitty(transmit, placement string) tea.Cmd {
	// Do not ClearAll here — Timeline may show several images at once.
	return func() tea.Msg {
		fmt.Fprint(os.Stdout, transmit)
		fmt.Fprint(os.Stdout, placement)
		return kittySeededMsg{}
	}
}

func (m Model) mediaCells() (cols, rows int) {
	w := m.width
	if w <= 0 {
		w = 80
	}
	if m.mode == modeDetail {
		cols = min(56, max(28, w-4))
		rows = min(22, max(12, cols*2/5))
		return cols, rows
	}
	return m.timelineThumbCells()
}

func (m Model) timelineWide() bool {
	w := m.width
	if w <= 0 {
		w = 80
	}
	return w >= timelineWideMinWidth
}

func (m Model) timelineThumbCells() (cols, rows int) {
	return timelineThumbMaxCols, timelineThumbMaxRows
}

func (m Model) timelineBodyWidth(thumbCols int) int {
	w := m.width
	if w <= 0 {
		w = 80
	}
	body := w - 2 - thumbCols - 1
	if body < 1 {
		body = 1
	}
	return body
}

// mediaLoadRange is the visible page expanded by mediaPrefetch Posts.
func (m Model) mediaLoadRange() (start, end int) {
	if len(m.posts) == 0 {
		return 0, 0
	}
	start, end = m.visibleRange()
	start = max(0, start-mediaPrefetch)
	end = min(len(m.posts), end+mediaPrefetch)
	return start, end
}

func (m Model) mediaTargets() []mediaTarget {
	if len(m.posts) == 0 {
		return nil
	}
	if m.mode == modeDetail {
		if m.focus < 0 || m.focus >= len(m.posts) {
			return nil
		}
		post := m.posts[m.focus]
		if len(post.MediaURLs) == 0 {
			return nil
		}
		index := m.mediaIndex
		if index < 0 || index >= len(post.MediaURLs) {
			index = 0
		}
		return []mediaTarget{{postID: post.ID, url: post.MediaURLs[index], index: index}}
	}

	start, end := m.mediaLoadRange()
	var targets []mediaTarget
	for i := start; i < end; i++ {
		post := m.posts[i]
		if len(post.MediaURLs) == 0 {
			continue
		}
		targets = append(targets, mediaTarget{postID: post.ID, url: post.MediaURLs[0], index: 0})
	}
	return targets
}

// reloadMedia loads Media for the visible page plus a prefetch window.
// Ready/in-flight entries still in-range are kept so scrolling stays smooth.
func (m Model) reloadMedia() (Model, tea.Cmd) {
	return m.reloadMediaWithClear(false)
}

// reloadMediaFresh clears Kitty placements and rebuilds (resize / Detail).
func (m Model) reloadMediaFresh() (Model, tea.Cmd) {
	m = m.stopVideoPreview()
	return m.reloadMediaWithClear(true)
}

func (m Model) reloadMediaWithClear(forceClear bool) (Model, tea.Cmd) {
	if m.fetcher == nil {
		m.media = nil
		return m, nil
	}

	targets := m.mediaTargets()
	cols, rows := m.mediaCells()
	fetcher := m.fetcher

	if forceClear {
		m.mediaGen++
		fmt.Fprint(os.Stdout, kittyimg.ClearAll())
	}
	generation := m.mediaGen
	next := make(map[string]activeMedia, len(targets))
	var cmds []tea.Cmd

	for _, t := range targets {
		if !forceClear {
			if am, ok := m.media[t.postID]; ok && am.url == t.url && am.index == t.index && (am.ready || am.loading) {
				next[t.postID] = am
				continue
			}
		}
		m.nextImageID++
		imageID := m.nextImageID
		next[t.postID] = activeMedia{
			postID:  t.postID,
			index:   t.index,
			url:     t.url,
			imageID: imageID,
			loading: true,
		}
		postID, url, index := t.postID, t.url, t.index
		id := imageID
		gen := generation
		c, r := cols, rows
		cmds = append(cmds, func() tea.Msg {
			png, err := fetcher.FetchPNG(context.Background(), url)
			if err != nil {
				return mediaReadyMsg{generation: gen, postID: postID, index: index, url: url, imageID: id, err: err}
			}
			payload, err := kittyimg.Build(png, id, c, r)
			return mediaReadyMsg{generation: gen, postID: postID, index: index, url: url, imageID: id, payload: payload, err: err}
		})
	}

	if !forceClear && len(cmds) == 0 && len(next) == len(m.media) {
		unchanged := true
		for id, am := range next {
			old, ok := m.media[id]
			if !ok || old.url != am.url || old.index != am.index || old.ready != am.ready || old.loading != am.loading {
				unchanged = false
				break
			}
		}
		if unchanged {
			return m, nil
		}
	}

	m.media = next
	if len(cmds) == 0 {
		return m, nil
	}
	return m, tea.Batch(cmds...)
}

func (m Model) applyMediaReady(msg mediaReadyMsg) (Model, tea.Cmd) {
	if msg.generation != m.mediaGen {
		return m, nil
	}
	am, ok := m.media[msg.postID]
	if !ok || am.url != msg.url || am.index != msg.index {
		return m, nil
	}
	am.loading = false
	if msg.err != nil {
		am.err = msg.err
		am.ready = false
		am.placeholders = ""
		am.transmit = ""
		am.placement = ""
		m.media[msg.postID] = am
		return m, nil
	}
	am.err = nil
	am.ready = true
	am.imageID = msg.imageID
	am.placeholders = msg.payload.Placeholders
	am.transmit = msg.payload.Transmit
	am.placement = msg.payload.Placement
	m.media[msg.postID] = am
	seed := m.seedKitty
	if seed == nil {
		seed = defaultSeedKitty
	}
	cmd := seed(msg.payload.Transmit, msg.payload.Placement)
	var preview tea.Cmd
	m, preview = m.maybeStartVideoPreview(msg.postID)
	return m, tea.Batch(cmd, preview)
}

func (m Model) mediaLine(postID string, _ bool) string {
	hasMedia := false
	for _, p := range m.posts {
		if p.ID == postID {
			hasMedia = len(p.MediaURLs) > 0
			break
		}
	}
	if !hasMedia {
		return ""
	}
	am, ok := m.media[postID]
	if ok && am.ready && am.placeholders != "" {
		return am.placeholders
	}
	if ok && am.err != nil {
		return ""
	}
	if m.fetcher == nil {
		return ""
	}
	if m.visibleMediaLoading(postID) {
		return metaStyle.Render(loadingImageLabel)
	}
	return ""
}

func (m Model) visibleMediaLoading(postID string) bool {
	if m.fetcher == nil {
		return false
	}
	am, ok := m.media[postID]
	if ok && (am.ready || am.err != nil) {
		return false
	}
	start, end := m.visibleRange()
	for i := start; i < end; i++ {
		if m.posts[i].ID == postID {
			return true
		}
	}
	return false
}

func (m Model) mediaThumbBlock(postID string, cols, rows int) string {
	am, ok := m.media[postID]
	if ok && am.ready && am.placeholders != "" {
		return am.placeholders
	}
	var label string
	if ok && am.err != nil {
		label = metaStyle.Render("[image failed]")
	} else if m.visibleMediaLoading(postID) {
		label = metaStyle.Render(loadingImageLabel)
	}
	return reserveThumbBox(label, cols, rows)
}

func reserveThumbBox(label string, cols, rows int) string {
	lines := make([]string, rows)
	for i := range lines {
		if i == 0 && label != "" {
			lines[i] = padCellWidth(label, cols)
		} else {
			lines[i] = strings.Repeat(" ", cols)
		}
	}
	return strings.Join(lines, "\n")
}

func padCellWidth(s string, width int) string {
	w := lipgloss.Width(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func mediaExtraHint(urls []string) string {
	n := len(urls)
	if n <= 1 {
		return ""
	}
	return fmt.Sprintf("+%d", n-1)
}

func mediaThumbHint(post domain.Post, index int) string {
	var parts []string
	if post.HasVideoPreview(index) {
		parts = append(parts, "▶")
	}
	if extra := mediaExtraHint(post.MediaURLs); extra != "" {
		parts = append(parts, extra)
	}
	return strings.Join(parts, " ")
}

func overlayThumbHint(thumbBlock, hint string, cols int) string {
	if hint == "" {
		return thumbBlock
	}
	styled := metaStyle.Render(hint)
	lines := strings.Split(thumbBlock, "\n")
	if len(lines) == 0 {
		return thumbBlock
	}
	last := len(lines) - 1
	hintW := lipgloss.Width(styled)
	if hintW >= cols {
		lines[last] = styled
		return strings.Join(lines, "\n")
	}
	existing := lines[last]
	existingW := lipgloss.Width(existing)
	if existingW+hintW <= cols {
		lines[last] = existing + strings.Repeat(" ", cols-existingW-hintW) + styled
	} else {
		plain := lipgloss.NewStyle().Render(existing)
		if lipgloss.Width(plain)+hintW <= cols {
			lines[last] = padCellWidth(plain, cols-hintW) + styled
		} else {
			lines[last] = padCellWidth("", cols-hintW) + styled
		}
	}
	return strings.Join(lines, "\n")
}

func joinSideBySide(thumbBlock, bodyBlock string, thumbCols int) string {
	thumbLines := strings.Split(thumbBlock, "\n")
	bodyLines := strings.Split(bodyBlock, "\n")
	rows := max(len(thumbLines), len(bodyLines))
	out := make([]string, rows)
	for i := 0; i < rows; i++ {
		thumbLine := ""
		if i < len(thumbLines) {
			thumbLine = thumbLines[i]
		}
		bodyLine := ""
		if i < len(bodyLines) {
			bodyLine = bodyLines[i]
		}
		// Reset SGR after the thumb so body styles cannot affect later rows'
		// Kitty image-id FG (placeholders are per-row colored, but be explicit).
		out[i] = padCellWidth(thumbLine, thumbCols) + "\x1b[39m " + bodyLine
	}
	return strings.Join(out, "\n")
}

func (m Model) timelineMediaCard(thumbBlock, text string, thumbCols, thumbRows int) string {
	narrowW := m.timelineBodyWidth(thumbCols)
	narrowRendered := textStyle.Width(narrowW).Render(text)
	narrowLines := strings.Split(narrowRendered, "\n")

	var besideLines []string
	var underLines []string
	if len(narrowLines) <= thumbRows {
		besideLines = narrowLines
	} else {
		besideLines = narrowLines[:thumbRows]
		overflow := strings.Join(narrowLines[thumbRows:], " ")
		fullW := m.width
		if fullW <= 0 {
			fullW = 80
		}
		underW := fullW - 2
		if underW < 1 {
			underW = 1
		}
		underRendered := textStyle.Width(underW).Render(overflow)
		underLines = strings.Split(underRendered, "\n")
	}

	card := joinSideBySide(thumbBlock, strings.Join(besideLines, "\n"), thumbCols)
	if len(underLines) > 0 {
		card += "\n" + strings.Join(underLines, "\n")
	}
	return card
}

func (m Model) timelineMediaCardLineCount(text string, thumbCols, thumbRows int) int {
	narrowW := m.timelineBodyWidth(thumbCols)
	narrowRendered := textStyle.Width(narrowW).Render(text)
	narrowLines := strings.Split(narrowRendered, "\n")
	if len(narrowLines) <= thumbRows {
		return max(thumbRows, len(narrowLines))
	}
	overflow := strings.Join(narrowLines[thumbRows:], " ")
	fullW := m.width
	if fullW <= 0 {
		fullW = 80
	}
	underW := fullW - 2
	if underW < 1 {
		underW = 1
	}
	underRendered := textStyle.Width(underW).Render(overflow)
	return thumbRows + lipgloss.Height(underRendered)
}

// stackedTimelineMediaBlock is the narrow Timeline fallback: body above, thumb below.
// Loading and failed states reserve the same ~24×8 box as the wide side-by-side path.
func (m Model) stackedTimelineMediaBlock(postID string, cols, rows int) string {
	am, ok := m.media[postID]
	if ok && am.ready && am.placeholders != "" {
		return am.placeholders
	}
	if ok && am.err != nil {
		return m.mediaThumbBlock(postID, cols, rows)
	}
	if m.visibleMediaLoading(postID) {
		return m.mediaThumbBlock(postID, cols, rows)
	}
	return ""
}
