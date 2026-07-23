package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/local/xeeting/internal/domain"
)

func TestViewRendersOnlyFocusedPostMedia(t *testing.T) {
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "A", Handle: "@a", Text: "one", MediaURL: "https://example.com/1.jpg"},
		{ID: "2", DisplayName: "B", Handle: "@b", Text: "two", MediaURL: "https://example.com/2.jpg"},
		{ID: "3", DisplayName: "C", Handle: "@c", Text: "three", MediaURL: "https://example.com/3.jpg"},
	})
	model.focus = 1
	model.media = &mediaRenderer{
		supported: true,
		cache: map[string]string{
			"1": "MEDIA-ONE",
			"2": "MEDIA-TWO",
			"3": "MEDIA-THREE",
		},
	}

	view := model.View()
	if strings.Contains(view, "MEDIA-ONE") || strings.Contains(view, "MEDIA-THREE") {
		t.Fatalf("View rendered off-Focus Media:\n%s", view)
	}
	if !strings.Contains(view, "MEDIA-TWO") {
		t.Fatalf("View missing Focused Media:\n%s", view)
	}
}

func TestViewDoesNotFetchMediaSynchronously(t *testing.T) {
	fetches := 0
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "A", Handle: "@a", Text: "one", MediaURL: "https://example.com/1.jpg"},
	})
	model.media = &mediaRenderer{
		supported: true,
		cache:     map[string]string{},
		loading:   map[string]bool{},
		fetch: func(context.Context, string) ([]byte, error) {
			fetches++
			return nil, context.Canceled
		},
	}

	_ = model.View()
	if fetches != 0 {
		t.Fatalf("View triggered %d media fetches; Media must load asynchronously", fetches)
	}
}

func TestViewShowsOnlyFocusedPost(t *testing.T) {
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "Alice", Handle: "@a", Text: "first body"},
		{ID: "2", DisplayName: "Bob", Handle: "@b", Text: "second body"},
	})
	model.focus = 1

	view := model.View()
	if strings.Contains(view, "Alice") || strings.Contains(view, "first body") {
		t.Fatalf("View showed non-Focused Post:\n%s", view)
	}
	if !strings.Contains(view, "Bob") || !strings.Contains(view, "second body") {
		t.Fatalf("View missing Focused Post:\n%s", view)
	}
}

func TestFocusChangeSchedulesMediaLoad(t *testing.T) {
	fetches := 0
	model := NewModel([]domain.Post{
		{ID: "1", DisplayName: "A", Handle: "@a", Text: "one"},
		{ID: "2", DisplayName: "B", Handle: "@b", Text: "two", MediaURL: "https://example.com/2.jpg"},
	})
	model.media = &mediaRenderer{
		supported: true,
		cache:     map[string]string{},
		loading:   map[string]bool{},
		fetch: func(context.Context, string) ([]byte, error) {
			fetches++
			return nil, context.Canceled
		},
	}

	updated, cmd := model.Update(key("j"))
	if cmd == nil {
		t.Fatal("focus move with MediaURL returned no load command")
	}
	msg := cmd()
	loaded, ok := msg.(mediaLoadedMsg)
	if !ok || loaded.postID != "2" {
		t.Fatalf("media load msg = %#v, want post 2", msg)
	}
	if fetches != 1 {
		t.Fatalf("fetches = %d, want 1 async download", fetches)
	}
	_, _ = updated.Update(msg)
}

