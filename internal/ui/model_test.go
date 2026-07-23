package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/domain"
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

func key(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}
