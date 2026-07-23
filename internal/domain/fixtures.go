package domain

// FixturePosts returns the static Timeline used before a Session-backed
// Timeline is available.
func FixturePosts() []Post {
	return []Post{
		{
			ID:           "1",
			DisplayName:  "Mina Kwon",
			Handle:       "@minakwon",
			RelativeTime: "12m",
			Text:         "A quiet morning train, a notebook, and one problem worth staying with. The best work often begins before the world asks for it.",
			LikeCount:    184,
			ReplyCount:   16,
			URL:          "https://x.com/minakwon/status/1",
		},
		{
			ID:           "2",
			DisplayName:  "Fletcher",
			Handle:       "@fletcher",
			RelativeTime: "28m",
			Text:         "The interface is not the decoration around the product. It is the product, experienced one decision at a time.",
			LikeCount:    932,
			ReplyCount:   47,
			URL:          "https://x.com/fletcher/status/2",
		},
		{
			ID:           "3",
			DisplayName:  "Omar El-Amin",
			Handle:       "@omarelamin",
			RelativeTime: "41m",
			Text:         "Small tools that respect your attention are a form of hospitality.",
			LikeCount:    71,
			ReplyCount:   8,
			URL:          "https://x.com/omarelamin/status/3",
		},
		{
			ID:           "4",
			DisplayName:  "Iris Chen",
			Handle:       "@irisbuilds",
			RelativeTime: "1h",
			Text:         "A useful rule for product work: make the common path feel inevitable, then make the edge cases feel considered.",
			LikeCount:    246,
			ReplyCount:   23,
			URL:          "https://x.com/irisbuilds/status/4",
		},
		{
			ID:           "5",
			DisplayName:  "Noah Williams",
			Handle:       "@noahw",
			RelativeTime: "2h",
			Text:         "I keep a list of things that took less time than I expected. It is the most reliable antidote to avoiding the next hard thing.",
			LikeCount:    58,
			ReplyCount:   4,
			URL:          "https://x.com/noahw/status/5",
		},
	}
}
