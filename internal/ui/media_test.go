package ui

import (
	"context"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestRenderMediaSkipsEmptyURL(t *testing.T) {
	called := false

	rendered := renderMedia(context.Background(), "", true, func(context.Context, string) ([]byte, error) {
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

func TestRenderMediaOmitsDownloadFailure(t *testing.T) {
	rendered := renderMedia(context.Background(), "https://example.test/image.jpg", true, func(context.Context, string) ([]byte, error) {
		return nil, errors.New("image unavailable")
	})

	if rendered != "" {
		t.Fatalf("rendered failed download = %q, want no media", rendered)
	}
}

func TestRenderMediaSkipsWhenDisabled(t *testing.T) {
	called := false

	rendered := renderMedia(context.Background(), "https://example.test/image.jpg", false, func(context.Context, string) ([]byte, error) {
		called = true
		return nil, nil
	})

	if rendered != "" {
		t.Fatalf("rendered disabled media = %q, want no media", rendered)
	}
	if called {
		t.Fatal("disabled media must not download")
	}
}

func TestHalfBlockArtUsesCellGridNotKitty(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}
	art := halfBlockArt(img)
	if art == "" {
		t.Fatal("expected half-block art")
	}
	if strings.Contains(art, "\x1b_G") {
		t.Fatalf("half-block art must not emit Kitty APC:\n%q", art)
	}
	if !strings.Contains(art, "▄") {
		t.Fatalf("expected half-block characters, got %q", art)
	}
}
