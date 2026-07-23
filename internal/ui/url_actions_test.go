package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/local/xeeting/internal/domain"
)

func TestOpenFocusedPostURL(t *testing.T) {
	var opened string
	model := NewModel([]domain.Post{
		{ID: "first", URL: "https://x.com/first/status/1"},
		{ID: "focused", URL: "https://x.com/focused/status/2"},
	})
	model.focus = 1
	model.urlActions.open = func(url string) error {
		opened = url
		return nil
	}

	updated, action := model.Update(key("o"))
	if action == nil {
		t.Fatal("open key returned no action")
	}
	updated, _ = updated.Update(action())
	model = updated.(Model)

	if opened != "https://x.com/focused/status/2" {
		t.Fatalf("opened URL = %q, want Focused Post URL", opened)
	}
	if model.urlErr != nil {
		t.Fatalf("URL action error = %v, want nil", model.urlErr)
	}
}

func TestCopyFocusedPostURL(t *testing.T) {
	var copied string
	model := NewModel([]domain.Post{
		{ID: "first", URL: "https://x.com/first/status/1"},
		{ID: "focused", URL: "https://x.com/focused/status/2"},
	})
	model.focus = 1
	model.urlActions.copy = func(url string) error {
		copied = url
		return nil
	}

	updated, action := model.Update(key("y"))
	if action == nil {
		t.Fatal("copy key returned no action")
	}
	updated, _ = updated.Update(action())
	model = updated.(Model)

	if copied != "https://x.com/focused/status/2" {
		t.Fatalf("copied URL = %q, want Focused Post URL", copied)
	}
	if model.urlErr != nil {
		t.Fatalf("URL action error = %v, want nil", model.urlErr)
	}
}

func TestURLActionMissingPostURLShowsError(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "focused"}})

	updated, action := model.Update(key("o"))
	model = updated.(Model)

	if action != nil {
		t.Fatal("open key with missing URL returned an action")
	}
	if model.urlErr == nil || !strings.Contains(model.View(), "Post URL") {
		t.Fatalf("View() = %q, want visible Post URL error", model.View())
	}
}

func TestURLActionInvalidPostURLShowsError(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "focused", URL: "http://example.com/not-a-post"}})

	updated, action := model.Update(key("y"))
	model = updated.(Model)

	if action != nil {
		t.Fatal("copy key with invalid URL returned an action")
	}
	if model.urlErr == nil || !strings.Contains(model.View(), "Post URL") {
		t.Fatalf("View() = %q, want visible Post URL error", model.View())
	}
}

func TestURLActionRejectsNonStatusXURL(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "focused", URL: "https://x.com/alice"}})

	updated, action := model.Update(key("o"))
	model = updated.(Model)

	if action != nil {
		t.Fatal("open key with profile URL returned an action")
	}
	if model.urlErr == nil || !strings.Contains(model.View(), "Post URL") {
		t.Fatalf("View() = %q, want visible Post URL error", model.View())
	}
}

func TestURLActionFailureShowsError(t *testing.T) {
	model := NewModel([]domain.Post{{ID: "focused", URL: "https://x.com/focused/status/2"}})
	model.urlActions.copy = func(string) error {
		return errors.New("clipboard unavailable")
	}

	updated, action := model.Update(key("y"))
	updated, _ = updated.Update(action())
	model = updated.(Model)

	if !strings.Contains(model.View(), "clipboard unavailable") {
		t.Fatalf("View() = %q, want visible clipboard error", model.View())
	}
}

func TestHelpListsPostURLActions(t *testing.T) {
	model := NewModel(nil)

	updated, _ := model.Update(key("?"))
	model = updated.(Model)

	for _, text := range []string{"open Focused Post URL", "copy Focused Post URL"} {
		if !strings.Contains(model.View(), text) {
			t.Fatalf("View() = %q, want help text %q", model.View(), text)
		}
	}
}
