package ui

import (
	"context"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/kittyimg"
)

type activeMedia struct {
	postID       string
	index        int
	url          string
	placeholders string
	transmit     string
	placement    string
	ready        bool
	loading      bool
	err          error
}

type mediaReadyMsg struct {
	gen     uint64
	postID  string
	index   int
	url     string
	payload kittyimg.Payload
	err     error
}

type kittySeededMsg struct{}

func defaultSeedKitty(transmit, placement string) tea.Cmd {
	return func() tea.Msg {
		fmt.Fprint(os.Stdout, kittyimg.ClearAll())
		fmt.Fprint(os.Stdout, transmit)
		fmt.Fprint(os.Stdout, placement)
		return kittySeededMsg{}
	}
}

func (m Model) currentMediaURL() (postID, url string, index int, ok bool) {
	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
		return "", "", 0, false
	}
	post := m.posts[m.focus]
	if len(post.MediaURLs) == 0 {
		return post.ID, "", 0, false
	}
	index = 0
	if m.mode == modeDetail {
		index = m.mediaIndex
		if index < 0 || index >= len(post.MediaURLs) {
			index = 0
		}
	}
	return post.ID, post.MediaURLs[index], index, true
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
	cols = min(40, max(24, w-8))
	rows = min(12, max(8, cols/3))
	return cols, rows
}

// reloadMedia starts an async fetch for the Focus/Detail media target.
func (m Model) reloadMedia() (Model, tea.Cmd) {
	if m.fetcher == nil {
		m.active = activeMedia{}
		return m, nil
	}
	postID, url, index, ok := m.currentMediaURL()
	if !ok || url == "" {
		m.active = activeMedia{}
		m.mediaGen++
		return m, m.clearKitty()
	}
	if m.active.loading && m.active.postID == postID && m.active.index == index && m.active.url == url {
		return m, nil
	}
	if m.active.ready && m.active.postID == postID && m.active.index == index && m.active.url == url {
		return m, nil
	}

	m.mediaGen++
	gen := m.mediaGen
	cols, rows := m.mediaCells()
	m.nextImageID++
	imageID := m.nextImageID
	m.active = activeMedia{
		postID:  postID,
		index:   index,
		url:     url,
		loading: true,
	}

	fetcher := m.fetcher
	return m, func() tea.Msg {
		png, err := fetcher.FetchPNG(context.Background(), url)
		if err != nil {
			return mediaReadyMsg{gen: gen, postID: postID, index: index, url: url, err: err}
		}
		payload, err := kittyimg.Build(png, imageID, cols, rows)
		return mediaReadyMsg{gen: gen, postID: postID, index: index, url: url, payload: payload, err: err}
	}
}

func (m Model) clearKitty() tea.Cmd {
	return func() tea.Msg {
		fmt.Fprint(os.Stdout, kittyimg.ClearAll())
		return kittySeededMsg{}
	}
}

func (m Model) applyMediaReady(msg mediaReadyMsg) (Model, tea.Cmd) {
	if msg.gen != m.mediaGen {
		return m, nil
	}
	m.active.loading = false
	if msg.err != nil {
		m.active.err = msg.err
		m.active.ready = false
		m.active.placeholders = ""
		return m, m.clearKitty()
	}
	m.active.err = nil
	m.active.ready = true
	m.active.placeholders = msg.payload.Placeholders
	m.active.transmit = msg.payload.Transmit
	m.active.placement = msg.payload.Placement
	seed := m.seedKitty
	if seed == nil {
		seed = defaultSeedKitty
	}
	return m, seed(msg.payload.Transmit, msg.payload.Placement)
}

func (m Model) mediaLine(postID string, focused bool) string {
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
	if focused && m.active.postID == postID && m.active.ready && m.active.placeholders != "" {
		return m.active.placeholders
	}
	if focused && m.active.postID == postID && m.active.loading {
		return metaStyle.Render("[loading image…]")
	}
	return metaStyle.Render(mediaMarker)
}
