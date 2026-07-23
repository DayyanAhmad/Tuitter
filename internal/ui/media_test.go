package ui

import (
	"context"
	"errors"
	"testing"
)

func TestRenderKittyMediaSkipsEmptyURL(t *testing.T) {
	called := false

	rendered := renderKittyMedia(context.Background(), "", true, func(context.Context, string) ([]byte, error) {
		called = true
		return nil, nil
	})

	if rendered != "" {
		t.Fatalf("rendered empty URL = %q, want no media", rendered)
	}
	if called {
		t.Fatal("empty media URL must not be downloaded")
	}
}

func TestRenderKittyMediaOmitsDownloadFailure(t *testing.T) {
	rendered := renderKittyMedia(context.Background(), "https://example.test/image.jpg", true, func(context.Context, string) ([]byte, error) {
		return nil, errors.New("image unavailable")
	})

	if rendered != "" {
		t.Fatalf("rendered failed download = %q, want no media", rendered)
	}
}

func TestRenderKittyMediaSkipsUnsupportedTerminal(t *testing.T) {
	called := false

	rendered := renderKittyMedia(context.Background(), "https://example.test/image.jpg", false, func(context.Context, string) ([]byte, error) {
		called = true
		return nil, nil
	})

	if rendered != "" {
		t.Fatalf("rendered unsupported terminal = %q, want no media", rendered)
	}
	if called {
		t.Fatal("unsupported terminal must not download media")
	}
}
