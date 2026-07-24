// Package timelinevideo is a PROTOTYPE Timeline UI for inline video previews.
//
// Chrome mirrors the real Reader (postView / timelineMediaCard). Preview swaps
// Kitty frames in the same U=1 thumb — no fullscreen.
package timelinevideo

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Match production Timeline thumb budget (internal/ui media_render.go).
const (
	ThumbCols          = 24
	ThumbRows          = 8
	timelineWideMinWidth = 60
)

var (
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
)

// CardState is per-Post render inputs.
type CardState struct {
	Focused bool
	Hovered bool
	Playing bool
}

// RenderCard draws one Timeline Post using Reader-like chrome.
// placeholders is the Kitty U=1 grid (may be empty → reserved blank thumb).
func RenderCard(p Post, st CardState, placeholders string, width int) string {
	if width < 40 {
		width = 40
	}
	caret := " "
	name := nameStyle.Render(p.Author)
	meta := metaStyle
	if st.Focused {
		caret = caretStyle.Render(">")
		name = focusedNameStyle.Render(p.Author)
		meta = focusedMetaStyle
	}
	timeLabel := p.RelativeTime
	if timeLabel == "" {
		timeLabel = "now"
	}
	header := fmt.Sprintf("%s %s  %s  %s", caret, name, handleStyle.Render(p.Handle), meta.Render(timeLabel))

	likes := p.LikeCount
	if likes == 0 {
		likes = 3
	}
	replies := p.ReplyCount
	if replies == 0 {
		replies = 1
	}
	engagement := meta.Render(fmt.Sprintf("Like %d · Reply %d", likes, replies))

	body := textStyle.Render(p.Text)
	hasMedia := p.Kind == "photo" || p.Kind == "video"
	if !hasMedia {
		return header + "\n" + padBody(body, width) + "\n  " + engagement
	}

	thumb := placeholders
	if thumb == "" {
		thumb = blankThumb()
	}
	if p.Kind == "video" && !st.Playing {
		thumb = overlayThumbHint(thumb, "▶", ThumbCols)
	}

	var card string
	if width >= timelineWideMinWidth {
		card = timelineMediaCard(thumb, body, width)
	} else {
		card = thumb + "\n" + lipgloss.NewStyle().Width(width-2).Render(body)
	}
	return header + "\n" + indentLines("  ", card) + "\n  " + engagement
}

func blankThumb() string {
	lines := make([]string, ThumbRows)
	for i := range lines {
		lines[i] = strings.Repeat(" ", ThumbCols)
	}
	return strings.Join(lines, "\n")
}

func padBody(text string, width int) string {
	return lipgloss.NewStyle().Width(width).PaddingLeft(2).Render(text)
}

func indentLines(prefix, block string) string {
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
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
		lines[last] = strings.Repeat(" ", cols-hintW) + styled
	}
	return strings.Join(lines, "\n")
}

func timelineMediaCard(thumbBlock, text string, width int) string {
	thumbCols, thumbRows := ThumbCols, ThumbRows
	narrowW := width - 2 - thumbCols - 1
	if narrowW < 1 {
		narrowW = 1
	}
	narrowRendered := lipgloss.NewStyle().Width(narrowW).Render(text)
	narrowLines := strings.Split(narrowRendered, "\n")

	var besideLines []string
	var underLines []string
	if len(narrowLines) <= thumbRows {
		besideLines = narrowLines
	} else {
		besideLines = narrowLines[:thumbRows]
		overflow := strings.Join(narrowLines[thumbRows:], " ")
		underW := width - 2
		if underW < 1 {
			underW = 1
		}
		underRendered := lipgloss.NewStyle().Width(underW).Render(overflow)
		underLines = strings.Split(underRendered, "\n")
	}

	card := joinSideBySide(thumbBlock, strings.Join(besideLines, "\n"), thumbCols)
	if len(underLines) > 0 {
		card += "\n" + strings.Join(underLines, "\n")
	}
	return card
}

func joinSideBySide(thumbBlock, bodyBlock string, thumbCols int) string {
	thumbLines := strings.Split(thumbBlock, "\n")
	bodyLines := strings.Split(bodyBlock, "\n")
	rows := len(thumbLines)
	if len(bodyLines) > rows {
		rows = len(bodyLines)
	}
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
		out[i] = padCellWidth(thumbLine, thumbCols) + "\x1b[39m " + bodyLine
	}
	return strings.Join(out, "\n")
}

func padCellWidth(s string, width int) string {
	w := lipgloss.Width(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}
