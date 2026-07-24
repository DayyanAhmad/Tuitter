package domain

// Post is a single item in a Timeline.
type Post struct {
	ID            string
	DisplayName   string
	Handle        string
	RelativeTime  string
	Text          string
	LikeCount     int
	ReplyCount    int
	Liked         bool
	MediaURLs     []string // display stills (photos + video posters) in source order
	MediaPlayURLs []string // parallel to MediaURLs: progressive MP4 for video/GIF, else ""
	URL           string   // Post URL on x.com
}

// HasVideoPreview reports whether Media index i has a progressive MP4 for silent preview.
func (p Post) HasVideoPreview(i int) bool {
	return i >= 0 && i < len(p.MediaPlayURLs) && p.MediaPlayURLs[i] != ""
}
