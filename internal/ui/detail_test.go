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

type fakeRepliesLoader struct {
	posts      []domain.Post
	err        error
	calledWith string
}

func (l *fakeRepliesLoader) LoadReplies(_ context.Context, postID string) ([]domain.Post, error) {
	l.calledWith = postID
	return l.posts, l.err
}
