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
	MediaURLs    []string // photo URLs in source order; empty if none
	URL          string   // Post URL on x.com
}
