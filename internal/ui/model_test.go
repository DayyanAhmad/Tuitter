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

func TestModelFocusMovesWithJAndK(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "one"}, {ID: "two"}, {ID: "three"}})

	updated, _ := model.Update(key("j"))
	model = updated.(Model)
	if model.focus != 1 {
		t.Fatalf("focus after j = %d, want 1", model.focus)
	}

	updated, _ = model.Update(key("k"))
	model = updated.(Model)
	if model.focus != 0 {
		t.Fatalf("focus after k = %d, want 0", model.focus)
	}
}

func TestModelFocusMovesWithArrowsAndStaysBounded(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "one"}, {ID: "two"}})

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(Model)
	if model.focus != 1 {
		t.Fatalf("focus after down at end = %d, want 1", model.focus)
	}

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	model = updated.(Model)
	if model.focus != 0 {
		t.Fatalf("focus after up at start = %d, want 0", model.focus)
	}
}

func TestRefreshResetsFocusToFirstPost(t *testing.T) {
	model := NewLiveModel(
		[]domain.Post{{ID: "old-1"}, {ID: "old-2"}, {ID: "old-3"}},
		fakeTimelineLoader{posts: []domain.Post{{ID: "new-1"}, {ID: "new-2"}}},
		nil,
	)
	model.focus = 2

	updated, load := model.Update(key("r"))
	if load == nil {
		t.Fatal("expected refresh command")
	}
	updated, _ = updated.Update(load())
	model = updated.(Model)

	if model.focus != 0 {
		t.Fatalf("focus after refresh = %d, want 0", model.focus)
	}
	if len(model.posts) != 2 || model.posts[0].ID != "new-1" {
		t.Fatalf("posts after refresh = %#v", model.posts)
	}
}

func TestRefreshFailurePreservesPostsAndShowsError(t *testing.T) {
	original := []domain.Post{{ID: "one"}, {ID: "two"}}
	model := NewLiveModel(original, fakeTimelineLoader{err: errors.New("network unavailable")}, nil)

	updated, load := model.Update(key("r"))
	message := load()
	updated, _ = updated.Update(message)
	model = updated.(Model)

	if len(model.posts) != len(original) || model.posts[0].ID != "one" {
		t.Fatalf("posts after failed refresh = %#v, want original posts", model.posts)
	}
	if !strings.Contains(model.View(), "network unavailable") {
		t.Fatalf("View() = %q, want refresh error", model.View())
	}
}

func TestSessionExpiryShowsReimportMessageWithoutPosts(t *testing.T) {
	model := NewLiveModel(nil, fakeTimelineLoader{err: xclient.ErrSessionExpired}, nil)

	message := model.Init()()
	updated, _ := model.Update(message)
	model = updated.(Model)

	if strings.Contains(model.View(), "0/0") {
		t.Fatalf("View() = %q, must not render a Timeline after Session expiry", model.View())
	}
	if !strings.Contains(model.View(), "re-import") {
		t.Fatalf("View() = %q, want re-import guidance", model.View())
	}
}

func TestSessionExpiryDisablesRefresh(t *testing.T) {
	model := NewLiveModel(nil, fakeTimelineLoader{err: xclient.ErrSessionExpired}, nil)

	message := model.Init()()
	updated, _ := model.Update(message)
	model = updated.(Model)

	_, load := model.Update(key("r"))
	if load != nil {
		t.Fatal("refresh command must be disabled after Session expiry")
	}
}

func TestSessionExpiryQuitsReaderForReimport(t *testing.T) {
	model := NewLiveModel(nil, fakeTimelineLoader{err: xclient.ErrSessionExpired}, nil)

	message := model.Init()()
	_, quit := model.Update(message)
	if quit == nil {
		t.Fatal("Session expiry must quit the Reader so the user can re-import cookies")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatalf("quit command message = %T, want tea.QuitMsg", quit())
	}
}

func TestLikeOptimisticallyTogglesFocusedPost(t *testing.T) {
	model := NewLiveModel([]domain.Post{{ID: "one", LikeCount: 2}}, nil, fakeLikeToggler{})

	updated, toggle := model.Update(key("l"))
	model = updated.(Model)
	if !model.posts[0].Liked || model.posts[0].LikeCount != 3 {
		t.Fatalf("post after optimistic like = %#v", model.posts[0])
	}

	updated, _ = model.Update(toggle())
	model = updated.(Model)
	if !model.posts[0].Liked || model.posts[0].LikeCount != 3 {
		t.Fatalf("post after successful like = %#v", model.posts[0])
	}
}

func TestLikeFailureRevertsFocusedPostAndShowsError(t *testing.T) {
	model := NewLiveModel([]domain.Post{{ID: "one", Liked: true, LikeCount: 2}}, nil, fakeLikeToggler{err: errors.New("network unavailable")})

	updated, toggle := model.Update(key("l"))
	model = updated.(Model)
	if model.posts[0].Liked || model.posts[0].LikeCount != 1 {
		t.Fatalf("post after optimistic unlike = %#v", model.posts[0])
	}

	updated, _ = model.Update(toggle())
	model = updated.(Model)
	if !model.posts[0].Liked || model.posts[0].LikeCount != 2 {
		t.Fatalf("post after reverted unlike = %#v", model.posts[0])
	}
	if !strings.Contains(model.View(), "network unavailable") {
		t.Fatalf("View() = %q, want Like error", model.View())
	}
}

func TestLikeSessionExpiryClearsPostsAndDisablesReader(t *testing.T) {
	model := NewLiveModel([]domain.Post{{ID: "one", LikeCount: 2}}, nil, fakeLikeToggler{err: xclient.ErrSessionExpired})

	updated, toggle := model.Update(key("l"))
	updated, _ = updated.Update(toggle())
	model = updated.(Model)

	if len(model.posts) != 0 {
		t.Fatalf("posts after Session expiry = %#v, want none", model.posts)
	}
	if !strings.Contains(model.View(), "re-import") {
		t.Fatalf("View() = %q, want re-import guidance", model.View())
	}
	_, retry := model.Update(key("l"))
	if retry != nil {
		t.Fatal("Like command must be disabled after Session expiry")
	}
}

func key(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}

type fakeTimelineLoader struct {
	posts []domain.Post
	err   error
}

func (l fakeTimelineLoader) LoadHomeTimeline(context.Context) ([]domain.Post, error) {
	return l.posts, l.err
}

type fakeLikeToggler struct {
	err error
}

func (t fakeLikeToggler) ToggleLike(context.Context, string, bool) error {
	return t.err
}
