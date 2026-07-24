// Package timelinevideo is a PROTOTYPE Timeline UI for inline video previews.
//
// Question: idle = poster + ▶ VIDEO in the card; on Focus/hover, cycle Kitty
// frames INSIDE that same thumb — no fullscreen, no ExecProcess/mpv takeover.
package timelinevideo

import (
	"path/filepath"
)

// Post is a minimal Timeline row for the prototype.
type Post struct {
	ID           string
	Author       string
	Handle       string
	Text         string
	RelativeTime string
	LikeCount    int
	ReplyCount   int
	Kind         string // "photo" | "video" | "text"
	PosterPNG    string
	PlayPath     string
	FramesDir    string
	Duration     string
	ImageID      uint32
}

// SampleTimeline returns in-memory Posts using .scratch sample media.
func SampleTimeline(repoRoot string) []Post {
	poster := filepath.Join(repoRoot, ".scratch", "prototype-sample-poster.png")
	photo := filepath.Join(repoRoot, ".scratch", "prototype-photo.png")
	video := filepath.Join(repoRoot, ".scratch", "prototype-sample.mp4")
	frames := filepath.Join(repoRoot, ".scratch", "prototype-frames")
	return []Post{
		{
			ID: "1", Author: "Ada", Handle: "@ada", RelativeTime: "2m",
			Text: "text-only Post — no Media",
			Kind: "text", LikeCount: 1, ReplyCount: 0, ImageID: 101,
		},
		{
			ID: "2", Author: "Bea", Handle: "@bea", RelativeTime: "5m",
			Text: "photo Post (control)",
			Kind: "photo", PosterPNG: photo, LikeCount: 12, ReplyCount: 2, ImageID: 102,
		},
		{
			ID: "3", Author: "Cara", Handle: "@cara", RelativeTime: "12m",
			Text: "video Post — Focus plays silent preview in the thumb",
			Kind: "video", PosterPNG: poster, PlayPath: video,
			FramesDir: frames, Duration: "0:06", LikeCount: 40, ReplyCount: 6, ImageID: 103,
		},
		{
			ID: "4", Author: "Dee", Handle: "@dee", RelativeTime: "1h",
			Text: "another video further down the Timeline",
			Kind: "video", PosterPNG: poster, PlayPath: video,
			FramesDir: frames, Duration: "0:06", LikeCount: 8, ReplyCount: 1, ImageID: 104,
		},
		{
			ID: "5", Author: "Eve", Handle: "@eve", RelativeTime: "3h",
			Text: "more text so you can scroll past video",
			Kind: "text", LikeCount: 0, ReplyCount: 0, ImageID: 105,
		},
	}
}

// VariantID is A / B / C.
type VariantID string

const (
	VariantA VariantID = "A" // Focus starts inline preview
	VariantB VariantID = "B" // Mouse hover starts inline preview
	VariantC VariantID = "C" // Focus + Space starts inline preview
)

func (v VariantID) Name() string {
	switch v {
	case VariantA:
		return "Focus-inline"
	case VariantB:
		return "Hover-inline"
	case VariantC:
		return "Space-inline"
	default:
		return string(v)
	}
}

func (v VariantID) Blurb() string {
	switch v {
	case VariantA:
		return "Idle: poster+▶ in card  ·  Play: Focus a video (j/k) — frames swap in-thumb"
	case VariantB:
		return "Idle: poster+▶ in card  ·  Play: mouse over a video — frames swap in-thumb"
	case VariantC:
		return "Idle: poster+▶ in card  ·  Play: Focus video + Space — frames swap in-thumb"
	default:
		return ""
	}
}

func Cycle(v VariantID, delta int) VariantID {
	order := []VariantID{VariantA, VariantB, VariantC}
	i := 0
	for j, x := range order {
		if x == v {
			i = j
			break
		}
	}
	i = (i + delta + len(order)) % len(order)
	return order[i]
}
