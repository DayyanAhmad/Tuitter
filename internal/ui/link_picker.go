package ui

import (
	"errors"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/domain"
)

// pickableBodyLinks returns non-MediaTail body links for the u picker.
func pickableBodyLinks(post domain.Post) []domain.BodyLink {
	out := make([]domain.BodyLink, 0, len(post.Links))
	for _, link := range post.Links {
		if link.MediaTail {
			continue
		}
		out = append(out, link)
	}
	return out
}

func (m Model) linkPickerText() string {
	var b strings.Builder
	b.WriteString("body links\n\n")
	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
		b.WriteString("No body links\n")
		return b.String()
	}
	links := pickableBodyLinks(m.posts[m.focus])
	if len(links) == 0 {
		b.WriteString("No body links\n")
		return b.String()
	}
	for i, link := range links {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, linkLabel(link)))
	}
	return b.String()
}

func (m Model) runOpenBodyLink(raw string) (tea.Model, tea.Cmd) {
	target := strings.TrimSpace(raw)
	if target == "" {
		m.urlErr = errors.New("no target URL")
		m.urlErrBody = true
		m.linkPicker = false
		return m, nil
	}
	if m.urlActions.open == nil {
		m.urlErr = errors.New("URL action is unavailable")
		m.urlErrBody = true
		m.linkPicker = false
		return m, nil
	}
	m.urlErr = nil
	m.urlErrBody = false
	m.linkPicker = false
	return m, func() tea.Msg {
		return urlActionedMsg{err: m.urlActions.open(target), body: true}
	}
}
