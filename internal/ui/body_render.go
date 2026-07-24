package ui

import (
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/domain"
)

// osc8 wraps visible text in an OSC 8 hyperlink (ST-terminated) to target URL.
// Isolated so wrap/layout tests can assert sequences without Kitty APC confusion.
func osc8(target, visible string) string {
	if target == "" {
		return visible
	}
	return "\x1b]8;;" + target + "\x1b\\" + visible + "\x1b]8;;\x1b\\"
}

// applyBodyLinks substitutes display labels for entity URL spans, styles them as
// links, wraps them in OSC 8 to the expanded target, and omits media-tail URLs
// when Media is shown. Plain segments use bodyStyle.
func applyBodyLinks(post domain.Post, bodyStyle, link lipgloss.Style) string {
	if len(post.Links) == 0 {
		return bodyStyle.Render(post.Text)
	}

	links := append([]domain.BodyLink(nil), post.Links...)
	sort.Slice(links, func(i, j int) bool {
		return links[i].Start < links[j].Start
	})

	units := utf16.Encode([]rune(post.Text))
	mediaShown := len(post.MediaURLs) > 0
	var b strings.Builder
	pos := 0
	for _, linkEnt := range links {
		if linkEnt.Start < pos || linkEnt.End > len(units) || linkEnt.Start > linkEnt.End {
			continue
		}
		plainEnd := linkEnt.Start
		omit := linkEnt.MediaTail && mediaShown
		if omit && plainEnd > pos && units[plainEnd-1] == ' ' {
			plainEnd--
		}
		if plainEnd > pos {
			b.WriteString(bodyStyle.Render(string(utf16.Decode(units[pos:plainEnd]))))
		}
		if !omit {
			b.WriteString(osc8(linkEnt.Target, link.Render(linkLabel(linkEnt))))
		}
		pos = linkEnt.End
	}
	if pos < len(units) {
		b.WriteString(bodyStyle.Render(string(utf16.Decode(units[pos:]))))
	}
	return b.String()
}

func linkLabel(link domain.BodyLink) string {
	if link.Display != "" {
		return link.Display
	}
	if link.Target != "" {
		return link.Target
	}
	return link.URL
}

func styledPostBody(post domain.Post) string {
	return applyBodyLinks(post, textStyle, linkStyle)
}
