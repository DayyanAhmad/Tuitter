package domain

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
	MediaURL     string // first image only; empty if none
	URL          string // Post URL on x.com
}
