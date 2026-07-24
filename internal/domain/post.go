package domain

// BodyLink is an entity-backed URL span inside Post.Text.
type BodyLink struct {
	URL       string // t.co (or other short) URL as it appears in Text
	Display   string // short label (display_url)
	Target    string // expanded destination URL
	Start     int    // UTF-16 start index into Text
	End       int    // UTF-16 end index into Text
	MediaTail bool   // trailing Media card URL; omit when Media is shown
}

// Post is a single item in a Timeline.
type Post struct {
	ID           string
	DisplayName  string
	Handle       string
	RelativeTime string
	Text         string
	LikeCount    int
	ReplyCount   int
	Liked        bool
	MediaURLs    []string  // photo URLs in source order; empty if none
	URL          string    // Post URL on x.com
	Links        []BodyLink // ordered URL entities from X
}
