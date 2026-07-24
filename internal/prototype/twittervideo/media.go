// Package twittervideo is a PROTOTYPE media model for X video/GIF attachments.
//
// Question: does extract → max-bitrate MP4 → poster separate → external open
// feel right for mixed photo/video Posts?
package twittervideo

import (
	"encoding/json"
	"fmt"
	"sort"
)

// Kind is the GraphQL extended_entities.media[].type value we care about.
type Kind string

const (
	KindPhoto       Kind = "photo"
	KindVideo       Kind = "video"
	KindAnimatedGIF Kind = "animated_gif"
	KindUnknown     Kind = "unknown"
)

// Variant is one video_info.variants[] entry.
type Variant struct {
	ContentType string `json:"content_type"`
	Bitrate     int    `json:"bitrate"`
	URL         string `json:"url"`
}

// Attachment is one media item after parse + MP4 selection.
type Attachment struct {
	Kind         Kind
	PosterURL    string
	PlayURL      string // best progressive MP4, or empty
	Variants     []Variant
	Embeddable   bool
	DurationMS   int
	Width        int
	Height       int
	SkipReason   string // why PlayURL is empty when Kind is video/gif
	OpenExternal bool   // true when PlayURL is safe to hand to mpv/xdg-open
}

// MediaItem is the raw GraphQL-shaped media object (subset).
type MediaItem struct {
	Type            string `json:"type"`
	MediaURLHTTPS   string `json:"media_url_https"`
	OriginalInfo    *struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"original_info"`
	VideoInfo *struct {
		DurationMillis int       `json:"duration_millis"`
		Variants       []Variant `json:"variants"`
	} `json:"video_info"`
	AdditionalMediaInfo *struct {
		Embeddable bool `json:"embeddable"`
	} `json:"additional_media_info"`
}

// SelectBestMP4 returns the highest-bitrate video/mp4 URL.
// HLS (application/x-mpegURL) and empty URLs are ignored — matches twitter-cli.
func SelectBestMP4(variants []Variant) (url string, bitrate int, ok bool) {
	var mp4 []Variant
	for _, v := range variants {
		if v.ContentType == "video/mp4" && v.URL != "" {
			mp4 = append(mp4, v)
		}
	}
	if len(mp4) == 0 {
		return "", 0, false
	}
	sort.SliceStable(mp4, func(i, j int) bool {
		return mp4[i].Bitrate > mp4[j].Bitrate
	})
	return mp4[0].URL, mp4[0].Bitrate, true
}

// ParseMediaItem maps one extended_entities media object into an Attachment.
func ParseMediaItem(raw MediaItem) Attachment {
	a := Attachment{
		Kind:       Kind(raw.Type),
		PosterURL:  raw.MediaURLHTTPS,
		Embeddable: true,
	}
	if raw.Type != "photo" && raw.Type != "video" && raw.Type != "animated_gif" {
		a.Kind = KindUnknown
	}
	if raw.OriginalInfo != nil {
		a.Width = raw.OriginalInfo.Width
		a.Height = raw.OriginalInfo.Height
	}
	if raw.AdditionalMediaInfo != nil {
		a.Embeddable = raw.AdditionalMediaInfo.Embeddable
	}
	if a.Kind == KindPhoto {
		return a
	}
	if a.Kind != KindVideo && a.Kind != KindAnimatedGIF {
		a.SkipReason = "unsupported media type"
		return a
	}
	if !a.Embeddable {
		a.SkipReason = "additional_media_info.embeddable=false"
		return a
	}
	if raw.VideoInfo == nil {
		a.SkipReason = "missing video_info (poster only)"
		return a
	}
	a.DurationMS = raw.VideoInfo.DurationMillis
	a.Variants = append([]Variant(nil), raw.VideoInfo.Variants...)
	url, _, ok := SelectBestMP4(raw.VideoInfo.Variants)
	if !ok {
		a.SkipReason = "no video/mp4 variant"
		return a
	}
	a.PlayURL = url
	a.OpenExternal = true
	return a
}

// ParseMediaJSON parses a JSON array of MediaItem (extended_entities.media).
func ParseMediaJSON(data []byte) ([]Attachment, error) {
	var items []MediaItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse media json: %w", err)
	}
	out := make([]Attachment, 0, len(items))
	for _, item := range items {
		out = append(out, ParseMediaItem(item))
	}
	return out, nil
}

// OpenPlan describes what the Reader would do for an attachment.
type OpenPlan struct {
	Action string // "mpv-kitty" | "mpv-window" | "xdg-open" | "none"
	URL    string
	Reason string
	Args   []string // full argv after "mpv" / "xdg-open" when Action is a player
}

// PlanOpen chooses how to play a focused attachment.
// player: "mpv-kitty" (in-terminal Kitty graphics), "mpv-window", or "xdg-open".
func PlanOpen(a Attachment, player string) OpenPlan {
	if a.Kind == KindPhoto {
		return OpenPlan{Action: "none", Reason: "photo — use Kitty path, not video player"}
	}
	if !a.OpenExternal || a.PlayURL == "" {
		reason := a.SkipReason
		if reason == "" {
			reason = "no playable MP4"
		}
		return OpenPlan{Action: "none", Reason: reason}
	}
	switch player {
	case "mpv-kitty", "mpv":
		// Ghostty implements Kitty graphics; tct is half-block fallback.
		// Bubble Tea must suspend via ExecProcess so mpv owns the TTY.
		return OpenPlan{
			Action: "mpv-kitty",
			URL:    a.PlayURL,
			Reason: "in-terminal: mpv --vo=kitty,tct (ExecProcess gives up the TTY)",
			Args:   []string{"--vo=kitty,tct", "--really-quiet", a.PlayURL},
		}
	case "mpv-window":
		return OpenPlan{
			Action: "mpv-window",
			URL:    a.PlayURL,
			Reason: "external window: mpv --force-window",
			Args:   []string{"--force-window=yes", "--really-quiet", a.PlayURL},
		}
	case "xdg-open":
		return OpenPlan{Action: "xdg-open", URL: a.PlayURL, Reason: "xdg-open on MP4 URL", Args: []string{a.PlayURL}}
	default:
		return OpenPlan{Action: "none", Reason: "unknown player " + player}
	}
}
