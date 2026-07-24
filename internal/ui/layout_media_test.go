package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/local/xeeting/internal/domain"
)

func TestVisibleRangeFillsTerminalHeight(t *testing.T) {
	posts := make([]domain.Post, 20)
	for i := range posts {
		posts[i] = domain.Post{
			ID:   string(rune('a' + i%26)),
			Text: "short",
		}
	}
	model := NewModel(posts)
	model.focus = 10
	model.height = 40
	model.width = 80

	start, end := model.visibleRange()
	visible := end - start
	if visible < 5 {
		t.Fatalf("visible posts = %d (range %d:%d), want enough to fill a tall terminal", visible, start, end)
	}
	if model.focus < start || model.focus >= end {
		t.Fatalf("Focus %d outside visible range %d:%d", model.focus, start, end)
	}
}

func TestTimelinePageKeepsNeighborsWhenFocusHasMedia(t *testing.T) {
	posts := make([]domain.Post, 10)
	for i := range posts {
		posts[i] = domain.Post{
			ID:   string(rune('a' + i)),
			Text: "body-" + string(rune('a'+i)),
		}
	}
	posts[5].MediaURLs = []string{"https://example.com/1.jpg"}

	model := NewModel(posts)
	model.focus = 5
	model.height = 40
	model.width = 80
	model.media = map[string]activeMedia{
		"f": {postID: "f", ready: true, placeholders: "IMG"},
	}

	start, end := model.visibleRange()
	if end-start < 3 {
		t.Fatalf("visible range %d:%d too small with Focus Media", start, end)
	}

	view := model.View()
	if !strings.Contains(view, "body-e") || !strings.Contains(view, "body-g") {
		t.Fatalf("want neighbors around Focus Media Post:\n%s", view)
	}
}

func TestWideTimelineMediaPostStackedLayout(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
		MediaURLs: []string{"https://example.com/1.jpg"},
		LikeCount: 3, ReplyCount: 1,
	}})
	model.width = 80
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	lines := strings.Split(view, "\n")
	if len(lines) < 3 {
		t.Fatalf("view too short:\n%s", view)
	}
	if !strings.Contains(lines[0], "A") || !strings.Contains(lines[0], "@a") {
		t.Fatalf("header should be first full-width line:\n%s", view)
	}

	textAt := strings.Index(view, "hello")
	mediaAt := strings.Index(view, "MEDIA")
	likeAt := strings.Index(view, "Like 3")
	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
		t.Fatalf("missing pieces:\n%s", view)
	}
	if !(textAt < mediaAt && mediaAt < likeAt) {
		t.Fatalf("wide Timeline should stack text → media → engagement:\n%s", view)
	}
	for _, line := range lines {
		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
			t.Fatalf("wide Timeline must not side-by-side body and thumb:\n%s", view)
		}
	}
}

func TestWideTimelineTextOnlyPostStaysStacked(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "plain text",
		LikeCount: 1, ReplyCount: 0,
	}})
	model.width = 80
	view := model.postView(model.posts[0], false)
	lines := strings.Split(view, "\n")
	if len(lines) < 3 {
		t.Fatalf("view too short:\n%s", view)
	}
	if !strings.Contains(lines[1], "plain text") {
		t.Fatalf("body should follow header directly:\n%s", view)
	}
	// Side-by-side rows would pair a wide left gutter with body; text-only has no MEDIA marker.
	for _, line := range lines[1 : len(lines)-1] {
		if strings.Contains(line, "MEDIA") {
			t.Fatalf("text-only Post must not show media column:\n%s", view)
		}
	}
}

func TestTimelineThumbCellsCappedAt24x8(t *testing.T) {
	model := NewModel(nil)
	model.width = 120
	model.mode = modeTimeline
	cols, rows := model.mediaCells()
	if cols != 24 || rows != 8 {
		t.Fatalf("timeline thumb = %dx%d, want 24x8", cols, rows)
	}
}

func TestLoadingMediaReservesThumbBoxHeight(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hi",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 80
	model.height = 40
	model.focus = 0
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", loading: true},
	}
	view := model.postView(model.posts[0], true)
	if !strings.Contains(view, loadingImageLabel) {
		t.Fatalf("missing loading label:\n%s", view)
	}
	textAt := strings.Index(view, "hi")
	loadAt := strings.Index(view, loadingImageLabel)
	if textAt < 0 || loadAt < 0 || textAt >= loadAt {
		t.Fatalf("wide stacked loading should show body before media reserve:\n%s", view)
	}
	lines := strings.Split(view, "\n")
	engIdx := -1
	loadIdx := -1
	for i, line := range lines {
		if strings.Contains(line, loadingImageLabel) {
			loadIdx = i
		}
		if strings.Contains(line, "Like") {
			engIdx = i
		}
	}
	if loadIdx < 0 || engIdx < 0 {
		t.Fatalf("missing loading or engagement:\n%s", view)
	}
	mediaRows := engIdx - loadIdx
	if mediaRows < 8 {
		t.Fatalf("wide loading should reserve thumb box (>=8 rows), got %d:\n%s", mediaRows, view)
	}
}

func TestWideTimelineLongBodyStaysAboveThumb(t *testing.T) {
	long := strings.Repeat("wrapword ", 120)
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: long,
		MediaURLs: []string{"https://example.com/1.jpg"},
		LikeCount: 2, ReplyCount: 1,
	}})
	model.width = 80
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	lines := strings.Split(view, "\n")

	mediaIdx := -1
	engIdx := -1
	for i, line := range lines {
		if mediaIdx < 0 && strings.Contains(line, "MEDIA") {
			mediaIdx = i
		}
		if strings.Contains(line, "Like 2") {
			engIdx = i
			break
		}
	}
	if mediaIdx < 0 || engIdx < 0 {
		t.Fatalf("missing media or engagement:\n%s", view)
	}
	if mediaIdx >= engIdx {
		t.Fatalf("thumb should sit above engagement:\n%s", view)
	}

	bodyRows := 0
	gutter := 2 + timelineThumbMaxCols + 1
	for _, line := range lines[1:mediaIdx] {
		idx := strings.Index(line, "wrapword")
		if idx < 0 {
			continue
		}
		bodyRows++
		if idx >= gutter {
			t.Fatalf("wide stacked body must not use side-by-side gutter:\n%s", view)
		}
	}
	if bodyRows < 2 {
		t.Fatalf("long body should wrap full-width above thumb, got %d body rows:\n%s", bodyRows, view)
	}
	for _, line := range lines[mediaIdx:engIdx] {
		if strings.Contains(line, "wrapword") {
			t.Fatalf("body must not continue under/beside thumb on stacked Timeline:\n%s", view)
		}
	}
}

func TestVisibleRangeBudgetsStackedMediaLines(t *testing.T) {
	long := strings.Repeat("packword ", 120)
	posts := make([]domain.Post, 10)
	for i := range posts {
		posts[i] = domain.Post{
			ID:   string(rune('a' + i)),
			Text: "short-" + string(rune('a'+i)),
		}
	}
	posts[5].Text = long
	posts[5].MediaURLs = []string{"https://example.com/1.jpg"}

	model := NewModel(posts)
	model.focus = 5
	model.height = 40
	model.width = 80
	model.media = map[string]activeMedia{
		"f": {postID: "f", ready: true, placeholders: "IMG"},
	}

	start, end := model.visibleRange()
	if end-start < 3 {
		t.Fatalf("visible range %d:%d too small; stacked media height not budgeted", start, end)
	}

	view := model.View()
	if !strings.Contains(view, "short-e") || !strings.Contains(view, "short-g") {
		t.Fatalf("want neighbors around long Focus Media Post:\n%s", view)
	}
}

func TestWideTimelineSingleImageNoExtraHint(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "solo",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 80
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	if strings.Contains(view, "+") {
		t.Fatalf("single-image Post must not show +N hint:\n%s", view)
	}
}

func TestWideTimelineMultiImageShowsExtraHint(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "album",
		MediaURLs: []string{
			"https://example.com/1.jpg",
			"https://example.com/2.jpg",
			"https://example.com/3.jpg",
		},
	}})
	model.width = 80
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	if !strings.Contains(view, "+2") {
		t.Fatalf("3-image Post should show +2 hint:\n%s", view)
	}
}

func TestWideTimelineLoadingMultiImageShowsExtraHint(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "album",
		MediaURLs: []string{
			"https://example.com/1.jpg",
			"https://example.com/2.jpg",
			"https://example.com/3.jpg",
			"https://example.com/4.jpg",
		},
	}})
	model.width = 80
	model.height = 40
	model.focus = 0
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", loading: true},
	}
	view := model.postView(model.posts[0], true)
	if !strings.Contains(view, loadingImageLabel) {
		t.Fatalf("missing loading label:\n%s", view)
	}
	if !strings.Contains(view, "+3") {
		t.Fatalf("loading multi-image Post should still show +3 hint:\n%s", view)
	}
	lines := strings.Split(view, "\n")
	loadIdx, engIdx := -1, -1
	for i, line := range lines {
		if strings.Contains(line, loadingImageLabel) {
			loadIdx = i
		}
		if strings.Contains(line, "Like") {
			engIdx = i
		}
	}
	if loadIdx < 0 || engIdx < 0 {
		t.Fatalf("missing loading or engagement:\n%s", view)
	}
	if engIdx-loadIdx < 8 {
		t.Fatalf("wide loading multi-image should reserve thumb box (>=8 rows), got %d:\n%s", engIdx-loadIdx, view)
	}
}

func TestWideTimelineFailedMediaReservesThumbBox(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hi",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 80
	model.height = 40
	model.focus = 0
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", err: errors.New("fetch failed")},
	}
	view := model.postView(model.posts[0], true)
	if !strings.Contains(view, "[image failed]") {
		t.Fatalf("wide failed should show failure label:\n%s", view)
	}
	textAt := strings.Index(view, "hi")
	failAt := strings.Index(view, "[image failed]")
	if textAt < 0 || failAt < 0 || textAt >= failAt {
		t.Fatalf("wide stacked failed should show body before media reserve:\n%s", view)
	}
	lines := strings.Split(view, "\n")
	failIdx, engIdx := -1, -1
	for i, line := range lines {
		if strings.Contains(line, "[image failed]") {
			failIdx = i
		}
		if strings.Contains(line, "Like") {
			engIdx = i
		}
	}
	if failIdx < 0 || engIdx < 0 {
		t.Fatalf("missing failure label or engagement:\n%s", view)
	}
	mediaRows := engIdx - failIdx
	if mediaRows < 8 {
		t.Fatalf("wide failed should reserve thumb box (>=8 rows), got %d:\n%s", mediaRows, view)
	}
}

func TestWideTimelineRendersOnlyFirstImage(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "album",
		MediaURLs: []string{
			"https://example.com/1.jpg",
			"https://example.com/2.jpg",
			"https://example.com/3.jpg",
		},
	}})
	model.width = 80
	model.height = 40
	model.focus = 0
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "FIRST-ONLY", index: 0, url: "https://example.com/1.jpg"},
	}
	view := model.postView(model.posts[0], true)
	if strings.Count(view, "FIRST-ONLY") != 1 {
		t.Fatalf("Timeline should render one thumb block for multi-image Post:\n%s", view)
	}
	if !strings.Contains(view, "+2") {
		t.Fatalf("multi-image Timeline should still show +2:\n%s", view)
	}
	targets := model.mediaTargets()
	if len(targets) != 1 {
		t.Fatalf("Timeline mediaTargets = %d, want 1 (first image only)", len(targets))
	}
	if targets[0].url != "https://example.com/1.jpg" || targets[0].index != 0 {
		t.Fatalf("Timeline should target first image only, got %+v", targets[0])
	}
}

func TestDetailMultiImageNoExtraHint(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "album",
		MediaURLs: []string{
			"https://a/1.jpg", "https://a/2.jpg", "https://a/3.jpg",
		},
	}})
	model.width = 80
	model.mode = modeDetail
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	if strings.Contains(view, "+2") {
		t.Fatalf("Detail should not show Timeline +N hint:\n%s", view)
	}
}

func TestNarrowTimelineMediaPostStackedLayout(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
		MediaURLs: []string{"https://example.com/1.jpg"},
		LikeCount: 3, ReplyCount: 1,
	}})
	model.width = 59
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	textAt := strings.Index(view, "hello")
	mediaAt := strings.Index(view, "MEDIA")
	likeAt := strings.Index(view, "Like 3")
	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
		t.Fatalf("missing pieces:\n%s", view)
	}
	if !(textAt < mediaAt && mediaAt < likeAt) {
		t.Fatalf("narrow Timeline should stay stacked text → media → engagement:\n%s", view)
	}
	lines := strings.Split(view, "\n")
	for _, line := range lines {
		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
			t.Fatalf("narrow Timeline must not side-by-side body and thumb:\n%s", view)
		}
	}
}

func TestTimelineMediaPostStackedAtFormerWideThreshold(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
		MediaURLs: []string{"https://example.com/1.jpg"},
		LikeCount: 3, ReplyCount: 1,
	}})
	model.width = 60
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	textAt := strings.Index(view, "hello")
	mediaAt := strings.Index(view, "MEDIA")
	likeAt := strings.Index(view, "Like 3")
	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
		t.Fatalf("missing pieces:\n%s", view)
	}
	if !(textAt < mediaAt && mediaAt < likeAt) {
		t.Fatalf("at 60 cols want stacked Timeline media card:\n%s", view)
	}
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
			t.Fatalf("at 60 cols must not side-by-side body and thumb:\n%s", view)
		}
	}
}

func TestTimelineMediaStaysStackedOnResize(t *testing.T) {
	post := domain.Post{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
		MediaURLs: []string{"https://example.com/1.jpg"},
		LikeCount: 1, ReplyCount: 0,
	}
	model := NewModel([]domain.Post{post})
	model.height = 40
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}

	assertStacked := func(t *testing.T, view, label string) {
		t.Helper()
		textAt := strings.Index(view, "hello")
		mediaAt := strings.Index(view, "MEDIA")
		if textAt < 0 || mediaAt < 0 || textAt >= mediaAt {
			t.Fatalf("%s should stack text above thumb:\n%s", label, view)
		}
		for _, line := range strings.Split(view, "\n") {
			if strings.Contains(line, "MEDIA") && strings.Contains(line, "hello") {
				t.Fatalf("%s must not side-by-side body and thumb:\n%s", label, view)
			}
		}
	}

	model.width = 59
	assertStacked(t, model.postView(post, true), "narrow view")

	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	model = updated.(Model)
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	assertStacked(t, model.postView(post, true), "wide view after resize")
}

func TestNarrowTimelineLongBodyFullWidth(t *testing.T) {
	long := strings.Repeat("narrowword ", 80)
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: long,
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 59
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	lines := strings.Split(view, "\n")
	mediaIdx := -1
	for i, line := range lines {
		if strings.Contains(line, "MEDIA") {
			mediaIdx = i
			break
		}
	}
	if mediaIdx < 0 {
		t.Fatalf("missing media:\n%s", view)
	}
	gutter := 2 + timelineThumbMaxCols + 1
	for _, line := range lines[1:mediaIdx] {
		if idx := strings.Index(line, "narrowword"); idx >= 0 && idx >= gutter {
			t.Fatalf("narrow body should not use wide side-by-side gutter:\n%s", view)
		}
	}
}

func TestNarrowTimelineLoadingMediaReservesHeight(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hi",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 59
	model.height = 40
	model.focus = 0
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", loading: true},
	}
	view := model.postView(model.posts[0], true)
	if !strings.Contains(view, loadingImageLabel) {
		t.Fatalf("missing loading label:\n%s", view)
	}
	textAt := strings.Index(view, "hi")
	loadAt := strings.Index(view, loadingImageLabel)
	if textAt < 0 || loadAt < 0 || textAt >= loadAt {
		t.Fatalf("stacked loading should show body before media reserve:\n%s", view)
	}
	lines := strings.Split(view, "\n")
	engIdx := -1
	loadIdx := -1
	for i, line := range lines {
		if strings.Contains(line, loadingImageLabel) {
			loadIdx = i
		}
		if strings.Contains(line, "Like") {
			engIdx = i
		}
	}
	if loadIdx < 0 || engIdx < 0 {
		t.Fatalf("missing loading or engagement:\n%s", view)
	}
	mediaRows := engIdx - loadIdx
	if mediaRows < 8 {
		t.Fatalf("narrow loading should reserve thumb box (>=8 rows), got %d:\n%s", mediaRows, view)
	}
}

func TestNarrowTimelineFailedMediaReservesThumbBox(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hi",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 59
	model.height = 40
	model.focus = 0
	model.fetcher = stubFetcher{png: mustSpikePNG(t)}
	model.media = map[string]activeMedia{
		"1": {postID: "1", err: errors.New("fetch failed")},
	}
	view := model.postView(model.posts[0], true)
	if !strings.Contains(view, "[image failed]") {
		t.Fatalf("narrow failed should show failure label:\n%s", view)
	}
	lines := strings.Split(view, "\n")
	failIdx := -1
	engIdx := -1
	for i, line := range lines {
		if strings.Contains(line, "[image failed]") {
			failIdx = i
		}
		if strings.Contains(line, "Like") {
			engIdx = i
		}
	}
	if failIdx < 0 || engIdx < 0 {
		t.Fatalf("missing failure label or engagement:\n%s", view)
	}
	mediaRows := engIdx - failIdx
	if mediaRows < 8 {
		t.Fatalf("narrow failed should reserve thumb box (>=8 rows), got %d:\n%s", mediaRows, view)
	}
}

func TestWideTimelineStackedBodyRespectsWidth(t *testing.T) {
	long := strings.Repeat("underwrap ", 120)
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: long,
		MediaURLs: []string{"https://example.com/1.jpg"},
		LikeCount: 2, ReplyCount: 1,
	}})
	model.width = 80
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	lines := strings.Split(view, "\n")

	mediaIdx := -1
	engIdx := -1
	for i, line := range lines {
		if mediaIdx < 0 && strings.Contains(line, "MEDIA") {
			mediaIdx = i
		}
		if strings.Contains(line, "Like 2") {
			engIdx = i
			break
		}
	}
	if mediaIdx < 0 || engIdx < 0 {
		t.Fatalf("missing media or engagement:\n%s", view)
	}
	for _, line := range lines[1:mediaIdx] {
		if strings.Contains(line, "underwrap") && lipgloss.Width(line) > model.width {
			t.Fatalf("stacked body line exceeds terminal width (%d): %q (width %d)", model.width, line, lipgloss.Width(line))
		}
	}
}

func TestDetailMediaPostStaysStacked(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", DisplayName: "A", Handle: "@a", Text: "hello",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}})
	model.width = 80
	model.mode = modeDetail
	model.media = map[string]activeMedia{
		"1": {postID: "1", ready: true, placeholders: "MEDIA"},
	}
	view := model.postView(model.posts[0], true)
	textAt := strings.Index(view, "hello")
	mediaAt := strings.Index(view, "MEDIA")
	likeAt := strings.Index(view, "Like")
	if textAt < 0 || mediaAt < 0 || likeAt < 0 {
		t.Fatalf("missing pieces:\n%s", view)
	}
	if !(textAt < mediaAt && mediaAt < likeAt) {
		t.Fatalf("Detail should stay stacked text → media → engagement:\n%s", view)
	}
}
