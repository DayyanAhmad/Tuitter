package ui

import (
	"testing"

	"github.com/local/xeeting/internal/domain"
)

func TestMediaLoadRangePrefetchesAroundVisible(t *testing.T) {
	posts := make([]domain.Post, 30)
	for i := range posts {
		posts[i] = domain.Post{
			ID:        string(rune('a'+i%26)) + string(rune('0'+i/26)),
			Text:      "short",
			MediaURLs: []string{"https://example.com/" + string(rune('a'+i%26)) + ".jpg"},
		}
	}
	model := NewModel(posts)
	model.focus = 15
	model.height = 24
	model.width = 80

	visStart, visEnd := model.visibleRange()
	loadStart, loadEnd := model.mediaLoadRange()

	if loadStart > visStart {
		t.Fatalf("loadStart %d should be <= visible start %d", loadStart, visStart)
	}
	if loadEnd < visEnd {
		t.Fatalf("loadEnd %d should be >= visible end %d", loadEnd, visEnd)
	}
	if visStart-loadStart < mediaPrefetch && loadStart != 0 {
		t.Fatalf("want ~%d posts prefetch above visible; load=%d:%d vis=%d:%d", mediaPrefetch, loadStart, loadEnd, visStart, visEnd)
	}
	if loadEnd-visEnd < mediaPrefetch && loadEnd != len(posts) {
		t.Fatalf("want ~%d posts prefetch below visible; load=%d:%d vis=%d:%d", mediaPrefetch, loadStart, loadEnd, visStart, visEnd)
	}
}

func TestReloadMediaKeepsReadyPrefetchedEntries(t *testing.T) {
	model := NewModel([]domain.Post{
		{ID: "1", Text: "a", MediaURLs: []string{"https://example.com/1.jpg"}},
		{ID: "2", Text: "b", MediaURLs: []string{"https://example.com/2.jpg"}},
		{ID: "3", Text: "c", MediaURLs: []string{"https://example.com/3.jpg"}},
		{ID: "4", Text: "d", MediaURLs: []string{"https://example.com/4.jpg"}},
		{ID: "5", Text: "e", MediaURLs: []string{"https://example.com/5.jpg"}},
	})
	model.height = 40
	model.width = 80
	model.focus = 0
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", url: "https://example.com/1.jpg", index: 0, ready: true, placeholders: "KEEP-1"},
		"2": {postID: "2", url: "https://example.com/2.jpg", index: 0, ready: true, placeholders: "KEEP-2"},
	}

	updated, cmd := model.reloadMedia()
	if updated.media["1"].placeholders != "KEEP-1" || updated.media["2"].placeholders != "KEEP-2" {
		t.Fatalf("ready Media was dropped on reload: %#v", updated.media)
	}
	// Prefetch should request more posts without clearing kept ones.
	if cmd == nil && len(updated.media) < 3 {
		// With height 40, all 5 may already be in range and if all were ready we'd have no cmd —
		// seed more posts as ready only for 1,2 so fetches for others should start.
		t.Fatalf("expected fetch cmds for not-yet-ready targets, media=%#v", updated.media)
	}
}
