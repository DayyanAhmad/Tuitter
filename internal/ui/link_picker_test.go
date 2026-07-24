package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/domain"
)

func TestUPickerListsBodyLinks(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID:   "1",
		Text: "See https://t.co/a and https://t.co/b",
		URL:  "https://x.com/a/status/1",
		Links: []domain.BodyLink{
			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
			{URL: "https://t.co/b", Display: "example.com", Target: "https://example.com/x", Start: 24, End: 39},
		},
	}})

	updated, _ := model.Update(key("u"))
	model = updated.(Model)
	view := model.View()

	for _, want := range []string{"1. kero.sh", "2. example.com"} {
		if !strings.Contains(view, want) {
			t.Fatalf("picker View missing %q:\n%s", want, view)
		}
	}
}

func TestUPickerEmptyWhenNoBodyLinks(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID:   "1",
		Text: "plain text only",
		URL:  "https://x.com/a/status/1",
	}})

	updated, _ := model.Update(key("u"))
	model = updated.(Model)
	view := model.View()

	if !strings.Contains(view, "No body links") {
		t.Fatalf("empty picker should show No body links:\n%s", view)
	}
}

func TestUPickerUnavailableOpenShowsBodyLinkError(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID:   "1",
		Text: "See https://t.co/a",
		URL:  "https://x.com/a/status/1",
		Links: []domain.BodyLink{
			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
		},
	}})
	model.urlActions.open = nil

	updated, _ := model.Update(key("u"))
	model = updated.(Model)

	updated, action := model.Update(key("1"))
	model = updated.(Model)
	if action != nil {
		t.Fatal("unavailable open returned an action")
	}
	view := model.View()
	if !strings.Contains(view, "Could not open body link:") {
		t.Fatalf("View missing body-link chrome:\n%s", view)
	}
	if strings.Contains(view, "Post URL") {
		t.Fatalf("View must not blame Post URL for body link failure:\n%s", view)
	}
	if !strings.Contains(view, "URL action is unavailable") {
		t.Fatalf("View missing unavailable wording:\n%s", view)
	}
}

func TestUPickerNumberOpensTarget(t *testing.T) {
	var opened string
	model := NewModel([]domain.Post{{
		ID:   "1",
		Text: "See https://t.co/a",
		URL:  "https://x.com/a/status/1",
		Links: []domain.BodyLink{
			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
		},
	}})
	model.urlActions.open = func(url string) error {
		opened = url
		return nil
	}

	updated, _ := model.Update(key("u"))
	model = updated.(Model)

	updated, action := model.Update(key("1"))
	if action == nil {
		t.Fatal("digit 1 returned no open action")
	}
	updated, _ = updated.Update(action())
	model = updated.(Model)

	if opened != "https://kero.sh/docs" {
		t.Fatalf("opened = %q, want body link Target", opened)
	}
	if model.urlErr != nil {
		t.Fatalf("urlErr = %v, want nil", model.urlErr)
	}
}

func TestUPickerOmitsMediaTail(t *testing.T) {
	model := NewModel([]domain.Post{{
		ID:        "1",
		Text:      "Photo https://t.co/body https://t.co/media",
		URL:       "https://x.com/a/status/1",
		MediaURLs: []string{"https://pbs.twimg.com/media/x.jpg"},
		Links: []domain.BodyLink{
			{URL: "https://t.co/body", Display: "kero.sh", Target: "https://kero.sh/", Start: 6, End: 23},
			{URL: "https://t.co/media", Display: "pic.twitter.com/x", Target: "https://pic.twitter.com/x", Start: 24, End: 42, MediaTail: true},
		},
	}})

	updated, _ := model.Update(key("u"))
	model = updated.(Model)
	view := model.View()

	if !strings.Contains(view, "1. kero.sh") {
		t.Fatalf("picker should list non-MediaTail link:\n%s", view)
	}
	if strings.Contains(view, "1. pic.twitter.com") || strings.Contains(view, "2. pic.twitter.com") {
		t.Fatalf("picker should omit MediaTail:\n%s", view)
	}
}

func TestUPickerWorksOnDetailOriginal(t *testing.T) {
	var opened string
	model := NewModel([]domain.Post{{
		ID:   "1",
		Text: "See https://t.co/a",
		URL:  "https://x.com/a/status/1",
		Links: []domain.BodyLink{
			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
		},
	}})
	model.urlActions.open = func(url string) error {
		opened = url
		return nil
	}

	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.mode != modeDetail {
		t.Fatal("expected Detail mode")
	}

	updated, _ = model.Update(key("u"))
	model = updated.(Model)
	if !strings.Contains(model.View(), "1. kero.sh") {
		t.Fatalf("Detail picker missing link:\n%s", model.View())
	}

	updated, action := model.Update(key("1"))
	if action == nil {
		t.Fatal("digit 1 returned no open action")
	}
	updated, _ = updated.Update(action())
	model = updated.(Model)

	if opened != "https://kero.sh/docs" {
		t.Fatalf("opened = %q, want body link Target", opened)
	}
}

func TestHelpMentionsULinkPicker(t *testing.T) {
	model := NewModel(nil)

	updated, _ := model.Update(key("?"))
	model = updated.(Model)
	help := model.helpText()
	if !strings.Contains(help, "u") || !strings.Contains(strings.ToLower(help), "body link") {
		t.Fatalf("Timeline help should mention u / body links:\n%s", help)
	}

	model = NewModel([]domain.Post{{ID: "1", Text: "x", URL: "https://x.com/a/status/1"}})
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	updated, _ = model.Update(key("?"))
	model = updated.(Model)
	help = model.helpText()
	if !strings.Contains(help, "u") || !strings.Contains(strings.ToLower(help), "body link") {
		t.Fatalf("Detail help should mention u / body links:\n%s", help)
	}
}

func TestOYStayPostPermalinkWithBodyLinks(t *testing.T) {
	var opened, copied string
	model := NewModel([]domain.Post{{
		ID:   "1",
		Text: "See https://t.co/a",
		URL:  "https://x.com/focused/status/2",
		Links: []domain.BodyLink{
			{URL: "https://t.co/a", Display: "kero.sh", Target: "https://kero.sh/docs", Start: 4, End: 19},
		},
	}})
	model.urlActions.open = func(url string) error {
		opened = url
		return nil
	}
	model.urlActions.copy = func(url string) error {
		copied = url
		return nil
	}

	updated, action := model.Update(key("o"))
	updated, _ = updated.Update(action())
	model = updated.(Model)
	if opened != "https://x.com/focused/status/2" {
		t.Fatalf("o opened = %q, want Post permalink", opened)
	}

	updated, action = model.Update(key("y"))
	updated, _ = updated.Update(action())
	model = updated.(Model)
	if copied != "https://x.com/focused/status/2" {
		t.Fatalf("y copied = %q, want Post permalink", copied)
	}
}
