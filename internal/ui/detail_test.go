package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/domain"
	"github.com/local/xeeting/internal/xclient"
)

func TestEnterOpensDetailEscReturnsToTimeline(t *testing.T) {
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "A", Handle: "@a", Text: "hello", MediaURLs: []string{"https://example.com/1.jpg"}},
	})

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.mode != modeDetail {
		t.Fatalf("mode after Enter = %v, want detail", model.mode)
	}
	if !strings.Contains(model.View(), "detail") {
		t.Fatalf("after Enter, want detail view:\n%s", model.View())
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(Model)
	if model.mode != modeTimeline {
		t.Fatalf("mode after Esc = %v, want timeline", model.mode)
	}
	if !strings.Contains(model.View(), "home") {
		t.Fatalf("after Esc, want home Timeline:\n%s", model.View())
	}
	if model.mediaIndex != 0 {
		t.Fatalf("mediaIndex after Esc = %d, want 0", model.mediaIndex)
	}
}

func TestDetailNPCyclesMediaWrapping(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID: "1", Text: "multi",
		MediaURLs: []string{"https://a/1.jpg", "https://a/2.jpg", "https://a/3.jpg"},
	}})
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	updated, _ = model.Update(key("n"))
	model = updated.(Model)
	if model.mediaIndex != 1 {
		t.Fatalf("after n = %d, want 1", model.mediaIndex)
	}
	if !strings.Contains(model.View(), "2/3") {
		t.Fatalf("View missing 2/3:\n%s", model.View())
	}

	updated, _ = model.Update(key("n"))
	model = updated.(Model)
	updated, _ = model.Update(key("n"))
	model = updated.(Model)
	if model.mediaIndex != 0 {
		t.Fatalf("n wrap = %d, want 0", model.mediaIndex)
	}

	updated, _ = model.Update(key("p"))
	model = updated.(Model)
	if model.mediaIndex != 2 {
		t.Fatalf("p wrap = %d, want 2", model.mediaIndex)
	}
	if !strings.Contains(model.View(), "3/3") {
		t.Fatalf("View missing 3/3:\n%s", model.View())
	}
}

func TestDetailIgnoresJKFocusMove(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "1", Text: "a"}, {ID: "2", Text: "b"}})
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(key("j"))
	model = updated.(Model)
	if model.focus != 0 {
		t.Fatalf("focus moved in Detail: %d", model.focus)
	}
}

func TestDetailJKAndArrowsScrollWholePage(t *testing.T) {
	replies := make([]domain.Post, 12)
	for i := range replies {
		replies[i] = domain.Post{
			ID:   string(rune('a' + i)),
			Text: "reply-marker-" + string(rune('A'+i)),
		}
	}
	loader := &fakeRepliesLoader{posts: replies}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original-post-body", URL: "https://x.com/focal/status/1",
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
	model.fetcher = nil
	model.height = 16
	model.width = 80

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)

	view := model.View()
	if !strings.Contains(view, "original-post-body") {
		t.Fatalf("short Detail should show original Post:\n%s", view)
	}
	if !strings.Contains(view, "reply-marker-A") {
		t.Fatalf("short Detail should show early reply:\n%s", view)
	}
	if strings.Contains(view, "reply-marker-L") {
		t.Fatalf("short Detail must not show last reply before scroll:\n%s", view)
	}

	for i := 0; i < 40; i++ {
		updated, _ = model.Update(key("j"))
		model = updated.(Model)
	}
	view = model.View()
	if model.focus != 0 {
		t.Fatalf("j scroll must not move Focus: %d", model.focus)
	}
	if !strings.Contains(view, "reply-marker-L") {
		t.Fatalf("after j scroll, want last reply visible:\n%s", view)
	}
	if strings.Contains(view, "original-post-body") {
		t.Fatalf("after scrolling down, original Post should leave viewport:\n%s", view)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(Model)
	for i := 0; i < 40; i++ {
		updated, _ = model.Update(key("k"))
		model = updated.(Model)
	}
	view = model.View()
	if !strings.Contains(view, "original-post-body") {
		t.Fatalf("after k scroll, want original Post again:\n%s", view)
	}
	if model.focus != 0 {
		t.Fatalf("k scroll must not move Focus: %d", model.focus)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(Model)
	if model.focus != 0 {
		t.Fatalf("arrow scroll must not move Focus: %d", model.focus)
	}
}

func TestDetailScrollWithErrorBannerReachesLastReply(t *testing.T) {
	replies := make([]domain.Post, 12)
	for i := range replies {
		replies[i] = domain.Post{
			ID:   string(rune('a' + i)),
			Text: "reply-marker-" + string(rune('A'+i)),
		}
	}
	loader := &fakeRepliesLoader{posts: replies}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original-post-body", URL: "https://x.com/focal/status/1",
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
	model.fetcher = nil
	model.height = 16
	model.width = 80

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)

	// Banner shrinks View avail; clamp must use the same math or last reply is unreachable.
	model.likeErr = errors.New("like failed")

	for i := 0; i < 80; i++ {
		updated, _ = model.Update(key("j"))
		model = updated.(Model)
	}
	view := model.View()
	if !strings.Contains(view, "Could not update Like") {
		t.Fatalf("want like error banner:\n%s", view)
	}
	if !strings.Contains(view, "reply-marker-L") {
		t.Fatalf("with banner up, j scroll must still reach last reply:\n%s", view)
	}
}

func TestDetailScrollKeepsActionsOnOriginalPost(t *testing.T) {
	replies := make([]domain.Post, 10)
	for i := range replies {
		replies[i] = domain.Post{ID: "r" + string(rune('a'+i)), Text: "long-reply-" + strings.Repeat("x", 40)}
	}
	loader := &fakeRepliesLoader{posts: replies}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original", Liked: false, LikeCount: 1,
		URL: "https://x.com/focal/status/9",
		MediaURLs: []string{"https://a/1.jpg", "https://a/2.jpg"},
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
	model.fetcher = nil
	model.height = 14
	model.width = 80
	var opened, copied string
	model.urlActions = urlActions{
		open: func(u string) error { opened = u; return nil },
		copy: func(u string) error { copied = u; return nil },
	}

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)
	for i := 0; i < 30; i++ {
		updated, _ = model.Update(key("j"))
		model = updated.(Model)
	}

	updated, likeCmd := model.Update(key("l"))
	model = updated.(Model)
	if !model.posts[0].Liked || model.posts[0].LikeCount != 2 {
		t.Fatalf("Like after scroll must target original Post: %+v", model.posts[0])
	}
	if likeCmd == nil {
		t.Fatal("expected like cmd")
	}

	updated, openCmd := model.Update(key("o"))
	model = updated.(Model)
	if openCmd == nil {
		t.Fatal("expected open cmd")
	}
	updated, _ = model.Update(openCmd())
	model = updated.(Model)
	if opened != "https://x.com/focal/status/9" {
		t.Fatalf("open after scroll = %q, want original Post URL", opened)
	}

	updated, copyCmd := model.Update(key("y"))
	model = updated.(Model)
	if copyCmd == nil {
		t.Fatal("expected copy cmd")
	}
	updated, _ = model.Update(copyCmd())
	model = updated.(Model)
	if copied != "https://x.com/focal/status/9" {
		t.Fatalf("copy after scroll = %q, want original Post URL", copied)
	}

	updated, _ = model.Update(key("n"))
	model = updated.(Model)
	if model.mediaIndex != 1 {
		t.Fatalf("n after scroll = %d, want 1", model.mediaIndex)
	}
	updated, _ = model.Update(key("p"))
	model = updated.(Model)
	if model.mediaIndex != 0 {
		t.Fatalf("p after scroll = %d, want 0", model.mediaIndex)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(Model)
	if model.mode != modeTimeline {
		t.Fatalf("Esc after scroll = %v, want timeline", model.mode)
	}
	if model.detailScroll != 0 {
		t.Fatalf("Esc should reset detailScroll, got %d", model.detailScroll)
	}
}

func TestDetailHelpAndFooterReflectScroll(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "1", Text: "x", MediaURLs: []string{"https://a/1.jpg"}}})
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	footer := model.footerText()
	if !strings.Contains(footer, "j/k scroll") && !strings.Contains(footer, "scroll") {
		t.Fatalf("Detail footer should mention scroll:\n%s", footer)
	}

	updated, _ = model.Update(key("?"))
	model = updated.(Model)
	help := model.helpText()
	if !strings.Contains(help, "scroll") {
		t.Fatalf("Detail help should mention scroll:\n%s", help)
	}
	if !strings.Contains(strings.ToLower(help), "j") || !strings.Contains(strings.ToLower(help), "k") {
		t.Fatalf("Detail help should list j/k scroll:\n%s", help)
	}
}

func TestDetailScrollPreservesKittyPlaceholderFG(t *testing.T) {
	fg := "\x1b[38;2;0;0;7m"
	var ph strings.Builder
	for i := 0; i < 4; i++ {
		if i > 0 {
			ph.WriteByte('\n')
		}
		ph.WriteString(fg)
		ph.WriteString("\U0010EEEE-ROW")
		ph.WriteString(string(rune('0' + i)))
		ph.WriteString("\x1b[39m")
	}
	replies := make([]domain.Post, 8)
	for i := range replies {
		replies[i] = domain.Post{ID: "r" + string(rune('a'+i)), Text: "tail-reply-" + string(rune('A'+i))}
	}
	loader := &fakeRepliesLoader{posts: replies}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "with-media",
		MediaURLs: []string{"https://example.com/1.jpg"},
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(loader)
	model.fetcher = nil
	model.height = 18
	model.width = 80

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)
	model.media = map[string]activeMedia{
		"focal": {postID: "focal", ready: true, placeholders: ph.String()},
	}

	// Scroll a little so content windows, but Media rows may still be partially visible.
	updated, _ = model.Update(key("j"))
	model = updated.(Model)
	updated, _ = model.Update(key("j"))
	model = updated.(Model)

	view := model.View()
	for _, line := range strings.Split(view, "\n") {
		if !strings.Contains(line, "\U0010EEEE") {
			continue
		}
		if !strings.Contains(line, fg) {
			t.Fatalf("scrolled Detail placeholder row missing per-line FG:\n%s", line)
		}
		if !strings.Contains(line, "\x1b[39m") {
			t.Fatalf("scrolled Detail placeholder row missing FG reset:\n%s", line)
		}
	}
}

func TestDetailLStillLikes(t *testing.T) {
	model := NewLiveModel([]domain.Post{{
		ID: "post-1", Text: "x", Liked: false, LikeCount: 1,
		MediaURLs: []string{"https://a/1.jpg"},
	}}, nil, fakeLikeToggler{})

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, cmd := model.Update(key("l"))
	model = updated.(Model)
	if !model.posts[0].Liked || model.posts[0].LikeCount != 2 {
		t.Fatalf("optimistic like in Detail = %+v", model.posts[0])
	}
	if cmd == nil {
		t.Fatal("expected like cmd")
	}
	updated, _ = model.Update(cmd())
	model = updated.(Model)
	if !model.posts[0].Liked {
		t.Fatal("like should remain after successful toggle")
	}
}

func TestEnterShowsPostThenLoadingThenReplies(t *testing.T) {
	replies := &fakeRepliesLoader{posts: []domain.Post{
		{
			ID: "r1", DisplayName: "Reply Author", Handle: "@reply",
			RelativeTime: "2m", Text: "first reply body", LikeCount: 3, ReplyCount: 1,
		},
		{
			ID: "r2", DisplayName: "Other", Handle: "@other",
			RelativeTime: "1m", Text: "second reply body", LikeCount: 0, ReplyCount: 0,
			MediaURLs: []string{"https://example.com/photo.jpg"},
		},
	}}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", DisplayName: "Focal", Handle: "@focal",
		RelativeTime: "1h", Text: "original post body", LikeCount: 10, ReplyCount: 2,
		MediaURLs: []string{"https://example.com/1.jpg"},
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	// Avoid real media HTTP and Kitty clear in this replies-focused test.
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.mode != modeDetail {
		t.Fatalf("mode = %v, want detail", model.mode)
	}
	// Seed ready Media placeholders: Enter clears media when fetcher is nil,
	// but Post + Media must still be assertable before replies arrive.
	model.media = map[string]activeMedia{
		"focal": {postID: "focal", ready: true, placeholders: "MEDIA"},
	}
	view := model.View()
	if !strings.Contains(view, "original post body") {
		t.Fatalf("Detail should show original Post immediately:\n%s", view)
	}
	if !strings.Contains(view, "MEDIA") {
		t.Fatalf("Detail should show ready Media placeholders immediately:\n%s", view)
	}
	bodyPos := strings.Index(view, "original post body")
	mediaPos := strings.Index(view, "MEDIA")
	engagementPos := strings.Index(view, "Like 10")
	if bodyPos < 0 || mediaPos < 0 || engagementPos < 0 {
		t.Fatalf("missing Post layout pieces before replies:\n%s", view)
	}
	if !(bodyPos < mediaPos && mediaPos < engagementPos) {
		t.Fatalf("want body → Media → engagement before replies arrive:\n%s", view)
	}
	if !strings.Contains(view, "Loading replies") {
		t.Fatalf("Detail should show replies loading state:\n%s", view)
	}
	if strings.Contains(view, "first reply body") || strings.Contains(view, "second reply body") {
		t.Fatalf("replies must not appear before async load finishes:\n%s", view)
	}
	if cmd == nil {
		t.Fatal("expected replies load command on Enter")
	}

	msg := execCmd(cmd)
	if replies.calledWith != "focal" {
		t.Fatalf("LoadReplies called with %q, want focal", replies.calledWith)
	}

	updated, _ = model.Update(msg)
	model = updated.(Model)
	view = model.View()
	if strings.Contains(view, "Loading replies") {
		t.Fatalf("loading should clear after replies arrive:\n%s", view)
	}
	if !strings.Contains(view, "original post body") {
		t.Fatalf("original Post must remain:\n%s", view)
	}
	focalPos := strings.Index(view, "original post body")
	mediaPos = strings.Index(view, "MEDIA")
	engagementPos = strings.Index(view, "Like 10")
	replyAPos := strings.Index(view, "first reply body")
	replyBPos := strings.Index(view, "second reply body")
	if focalPos < 0 || mediaPos < 0 || engagementPos < 0 || replyAPos < 0 || replyBPos < 0 {
		t.Fatalf("missing layout pieces:\n%s", view)
	}
	if !(focalPos < mediaPos && mediaPos < engagementPos && engagementPos < replyAPos) {
		t.Fatalf("want body → Media → engagement → replies order:\n%s", view)
	}
	if !(replyAPos < replyBPos) {
		t.Fatalf("want reply A before reply B:\n%s", view)
	}
	if !strings.Contains(view, "Reply Author") || !strings.Contains(view, "@reply") {
		t.Fatalf("reply chrome missing author:\n%s", view)
	}
	if !strings.Contains(view, "2m") {
		t.Fatalf("reply RelativeTime missing:\n%s", view)
	}
	if !strings.Contains(view, "Like 3") || !strings.Contains(view, "Reply 1") {
		t.Fatalf("reply engagement missing:\n%s", view)
	}
	// Reply Media must stay text-only (no Kitty placeholder path for replies).
	if strings.Contains(view, "U+") || strings.Contains(view, "\x1b_G") {
		t.Fatalf("reply rows must not render Kitty Media:\n%s", view)
	}
	if !replyLinesIndented(view, "first reply body") {
		t.Fatalf("reply body must be indented under the original Post:\n%s", view)
	}
	if !replyLinesIndented(view, "Reply Author") {
		t.Fatalf("reply header must be indented under the original Post:\n%s", view)
	}
}

func replyLinesIndented(view, needle string) bool {
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, needle) {
			return strings.HasPrefix(line, replyThreadIndent)
		}
	}
	return false
}

func TestDetailEmptyRepliesShowsEmptyState(t *testing.T) {
	replies := &fakeRepliesLoader{posts: nil}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original", ReplyCount: 0,
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if !strings.Contains(model.View(), "Loading replies") {
		t.Fatalf("want loading before empty result:\n%s", model.View())
	}

	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)
	view := model.View()
	if strings.Contains(view, "Loading replies") {
		t.Fatalf("empty must not leave endless spinner:\n%s", view)
	}
	if !strings.Contains(view, "No replies") {
		t.Fatalf("want empty replies state:\n%s", view)
	}
	if !strings.Contains(view, "original") {
		t.Fatalf("original Post must remain:\n%s", view)
	}
}

func TestDetailRepliesFetchErrorShowsErrorState(t *testing.T) {
	replies := &fakeRepliesLoader{err: errors.New("network unavailable")}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original", ReplyCount: 2,
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)

	view := model.View()
	if strings.Contains(view, "Loading replies") {
		t.Fatalf("error must clear loading:\n%s", view)
	}
	if !strings.Contains(view, "Could not load replies") || !strings.Contains(view, "network unavailable") {
		t.Fatalf("want replies error state:\n%s", view)
	}
	if !strings.Contains(view, "original") {
		t.Fatalf("original Post must remain on replies error:\n%s", view)
	}
}

func TestDetailRepliesSessionExpiryHardStopsReader(t *testing.T) {
	replies := &fakeRepliesLoader{err: xclient.ErrSessionExpired}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original",
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, quit := model.Update(execCmd(cmd))
	model = updated.(Model)

	if !model.SessionExpired() {
		t.Fatal("SessionExpired() = false, want true after replies auth failure")
	}
	if len(model.posts) != 0 {
		t.Fatalf("posts after Session expiry = %#v, want none", model.posts)
	}
	if !strings.Contains(model.View(), "re-import") {
		t.Fatalf("View() = %q, want re-import guidance", model.View())
	}
	if quit == nil {
		t.Fatal("Session expiry must quit the Reader")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatalf("quit command message = %T, want tea.QuitMsg", quit())
	}
	_, retry := model.Update(key("r"))
	if retry != nil {
		t.Fatal("refresh must be disabled after Session expiry")
	}
}

func TestDetailStaleSessionExpiryAfterEscHardStopsReader(t *testing.T) {
	replies := &fakeRepliesLoader{err: xclient.ErrSessionExpired}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original",
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	staleExpiry := execCmd(cmd)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(Model)
	if model.SessionExpired() {
		t.Fatal("Esc alone must not expire Session")
	}

	updated, quit := model.Update(staleExpiry)
	model = updated.(Model)

	if !model.SessionExpired() {
		t.Fatal("SessionExpired() = false, want true after stale replies auth failure")
	}
	if len(model.posts) != 0 {
		t.Fatalf("posts after Session expiry = %#v, want none", model.posts)
	}
	if !strings.Contains(model.View(), "re-import") {
		t.Fatalf("View() = %q, want re-import guidance", model.View())
	}
	if quit == nil {
		t.Fatal("stale Session expiry must quit the Reader")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatalf("quit command message = %T, want tea.QuitMsg", quit())
	}
}

func TestDetailIgnoresStaleRepliesAfterEscAndReEnter(t *testing.T) {
	replies := &fakeRepliesLoader{posts: []domain.Post{
		{ID: "a1", Text: "reply for post A"},
	}}
	model := NewLiveModel([]domain.Post{
		{ID: "post-a", Text: "post A body"},
		{ID: "post-b", Text: "post B body"},
	}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmdA := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	staleMsg := execCmd(cmdA)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(Model)

	replies.posts = []domain.Post{{ID: "b1", Text: "reply for post B"}}
	updated, _ = model.Update(key("j"))
	model = updated.(Model)
	updated, cmdB := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if !strings.Contains(model.View(), "Loading replies") {
		t.Fatalf("re-Enter should show loading for post B:\n%s", model.View())
	}

	updated, _ = model.Update(staleMsg)
	model = updated.(Model)
	view := model.View()
	if strings.Contains(view, "reply for post A") {
		t.Fatalf("stale replies for post A must be ignored:\n%s", view)
	}
	if !strings.Contains(view, "Loading replies") {
		t.Fatalf("stale apply must leave post B loading:\n%s", view)
	}

	updated, _ = model.Update(execCmd(cmdB))
	model = updated.(Model)
	view = model.View()
	if !strings.Contains(view, "reply for post B") {
		t.Fatalf("want post B replies after fresh load:\n%s", view)
	}
	if strings.Contains(view, "reply for post A") {
		t.Fatalf("post A replies must never appear:\n%s", view)
	}
}

func TestDetailShowsLoadMoreHintWhenCursorExists(t *testing.T) {
	replies := &fakeRepliesLoader{
		posts:      []domain.Post{{ID: "r1", Text: "page-one reply"}},
		nextCursor: "cursor-2",
	}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original",
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)

	view := model.View()
	if !strings.Contains(view, "page-one reply") {
		t.Fatalf("want first-page reply:\n%s", view)
	}
	if !strings.Contains(view, "More replies · press m") {
		t.Fatalf("want load-more hint when cursor exists:\n%s", view)
	}
	footer := model.footerText()
	if !strings.Contains(footer, "m more") {
		t.Fatalf("Detail footer should mention m more when more replies exist:\n%s", footer)
	}
}

func TestDetailMAppendsNextRepliesPage(t *testing.T) {
	replies := &fakeRepliesLoader{
		pages: map[string]fakeRepliesPage{
			"": {
				posts:      []domain.Post{{ID: "r1", Text: "reply-page-1"}},
				nextCursor: "cursor-2",
			},
			"cursor-2": {
				posts:      []domain.Post{{ID: "r2", Text: "reply-page-2"}},
				nextCursor: "",
			},
		},
	}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original",
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)
	if replies.calledCursor != "" {
		t.Fatalf("first page cursor = %q, want empty", replies.calledCursor)
	}
	view := model.View()
	if !strings.Contains(view, "reply-page-1") {
		t.Fatalf("want page 1:\n%s", view)
	}
	if strings.Contains(view, "reply-page-2") {
		t.Fatalf("page 2 must not appear before m:\n%s", view)
	}

	updated, moreCmd := model.Update(key("m"))
	model = updated.(Model)
	if moreCmd == nil {
		t.Fatal("expected load-more command on m")
	}
	// Existing replies stay visible while more load (no full-section wipe).
	if !strings.Contains(model.View(), "reply-page-1") {
		t.Fatalf("page 1 must remain while loading more:\n%s", model.View())
	}

	updated, _ = model.Update(execCmd(moreCmd))
	model = updated.(Model)
	if replies.calledCursor != "cursor-2" {
		t.Fatalf("LoadReplies cursor = %q, want cursor-2", replies.calledCursor)
	}
	view = model.View()
	pos1 := strings.Index(view, "reply-page-1")
	pos2 := strings.Index(view, "reply-page-2")
	if pos1 < 0 || pos2 < 0 {
		t.Fatalf("want both pages appended:\n%s", view)
	}
	if !(pos1 < pos2) {
		t.Fatalf("want API order page1 then page2:\n%s", view)
	}
	if strings.Contains(strings.ToLower(view), "more replies") ||
		(strings.Contains(view, "press m") && strings.Contains(strings.ToLower(view), "more")) {
		t.Fatalf("end-of-list must clear load-more hint:\n%s", view)
	}
}

func TestDetailMWithNoCursorDoesNotFetch(t *testing.T) {
	replies := &fakeRepliesLoader{
		posts:      []domain.Post{{ID: "r1", Text: "only reply"}},
		nextCursor: "",
	}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", Text: "original",
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)
	callsAfterFirst := replies.calls

	updated, moreCmd := model.Update(key("m"))
	model = updated.(Model)
	if moreCmd != nil {
		t.Fatal("m with no cursor must not start a fetch")
	}
	if replies.calls != callsAfterFirst {
		t.Fatalf("LoadReplies calls = %d, want %d (no extra fetch)", replies.calls, callsAfterFirst)
	}
	view := model.View()
	if strings.Contains(view, "Loading replies") {
		t.Fatalf("m with no cursor must not spin loading:\n%s", view)
	}
	if !strings.Contains(view, "only reply") {
		t.Fatalf("replies must remain:\n%s", view)
	}
}

func TestDetailHelpListsLoadMore(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "1", Text: "x"}})
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)

	updated, _ = model.Update(key("?"))
	model = updated.(Model)
	help := model.helpText()
	if !strings.Contains(help, "m      load more replies") {
		t.Fatalf("Detail help should list m for load more:\n%s", help)
	}
}

func TestDetailReplyPhotoMarkerNoKitty(t *testing.T) {
	replies := &fakeRepliesLoader{posts: []domain.Post{
		{
			ID: "r1", DisplayName: "TextOnly", Handle: "@text",
			RelativeTime: "3m", Text: "no media reply",
		},
		{
			ID: "r2", DisplayName: "OneShot", Handle: "@one",
			RelativeTime: "2m", Text: "single photo reply",
			MediaURLs: []string{"https://example.com/a.jpg"},
		},
		{
			ID: "r3", DisplayName: "Album", Handle: "@album",
			RelativeTime: "1m", Text: "multi photo reply",
			MediaURLs: []string{
				"https://example.com/1.jpg",
				"https://example.com/2.jpg",
				"https://example.com/3.jpg",
			},
		},
	}}
	model := NewLiveModel([]domain.Post{{
		ID: "focal", DisplayName: "Focal", Handle: "@focal",
		Text: "original", MediaURLs: []string{"https://example.com/focal.jpg"},
	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
	model.fetcher = nil

	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if cmd == nil {
		t.Fatal("expected replies load command on Enter")
	}
	updated, _ = model.Update(execCmd(cmd))
	model = updated.(Model)
	view := model.View()

	if !strings.Contains(view, "1 photo") {
		t.Fatalf("reply with one MediaURL should show photo marker:\n%s", view)
	}
	if !strings.Contains(view, "3 photos") {
		t.Fatalf("reply with three MediaURLs should show count marker:\n%s", view)
	}
	textOnlyPos := strings.Index(view, "no media reply")
	onePos := strings.Index(view, "single photo reply")
	multiPos := strings.Index(view, "multi photo reply")
	marker1 := strings.Index(view, "1 photo")
	marker3 := strings.Index(view, "3 photos")
	if textOnlyPos < 0 || onePos < 0 || multiPos < 0 || marker1 < 0 || marker3 < 0 {
		t.Fatalf("missing reply layout pieces:\n%s", view)
	}
	if !(textOnlyPos < onePos && onePos < marker1 && marker1 < multiPos && multiPos < marker3) {
		t.Fatalf("want text-only reply before single marker before multi marker:\n%s", view)
	}
	// Text-only reply must not get a photo marker between its body and the next reply.
	between := view[textOnlyPos:onePos]
	if strings.Contains(between, "photo") {
		t.Fatalf("text-only reply must not show photo marker:\n%s", between)
	}
	if strings.Contains(view, "U+") || strings.Contains(view, "\x1b_G") {
		t.Fatalf("reply rows must not render Kitty Media:\n%s", view)
	}
}

// execCmd runs a Cmd, expanding BatchMsg until a concrete Msg is returned.
func execCmd(cmd tea.Cmd) tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	for {
		batch, ok := msg.(tea.BatchMsg)
		if !ok {
			return msg
		}
		var next tea.Msg
		for _, c := range batch {
			if c == nil {
				continue
			}
			got := c()
			if _, isBatch := got.(tea.BatchMsg); isBatch {
				next = got
				break
			}
			if got != nil {
				// Prefer repliesLoadedMsg when batched with media cmds.
				if _, isReplies := got.(repliesLoadedMsg); isReplies {
					return got
				}
				if next == nil {
					next = got
				}
			}
		}
		msg = next
		if msg == nil {
			return nil
		}
	}
}

type fakeRepliesPage struct {
	posts      []domain.Post
	nextCursor string
	err        error
}

type fakeRepliesLoader struct {
	posts        []domain.Post
	nextCursor   string
	err          error
	pages        map[string]fakeRepliesPage
	calledWith   string
	calledCursor string
	calls        int
}

func (l *fakeRepliesLoader) LoadReplies(_ context.Context, postID, cursor string) ([]domain.Post, string, error) {
	l.calledWith = postID
	l.calledCursor = cursor
	l.calls++
	if l.pages != nil {
		page, ok := l.pages[cursor]
		if !ok {
			return nil, "", nil
		}
		return page.posts, page.nextCursor, page.err
	}
	return l.posts, l.nextCursor, l.err
}
