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

func TestRefreshFailurePreservesPostsAndShowsError(t *testing.T) {
	original := []domain.Post{{ID: "one"}, {ID: "two"}}
	model := NewLiveModel(original, fakeTimelineLoader{err: errors.New("network unavailable")})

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
	model := NewLiveModel(nil, fakeTimelineLoader{err: xclient.ErrSessionExpired})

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
	model := NewLiveModel(nil, fakeTimelineLoader{err: xclient.ErrSessionExpired})

	message := model.Init()()
	updated, _ := model.Update(message)
	model = updated.(Model)

	_, load := model.Update(key("r"))
	if load != nil {
		t.Fatal("refresh command must be disabled after Session expiry")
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
