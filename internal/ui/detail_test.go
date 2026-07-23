package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/domain"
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
