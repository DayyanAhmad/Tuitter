package ui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	mediaDownloadTimeout = 5 * time.Second
	maxMediaBytes        = 12 << 20
	mediaWidthCells      = 36
	mediaHalfRows        = 12 // cell rows; each covers 2 source pixels via ▄
)

type mediaFetcher func(context.Context, string) ([]byte, error)

// mediaRenderer caches in-grid half-block Media for Posts. Kitty APC escapes are
// intentionally avoided — they fight Bubble Tea's cursor and ghost on Ghostty.
// Downloads never happen inside View; callers schedule loadFocusedMedia.
type mediaRenderer struct {
	supported bool
	fetch     mediaFetcher
	cache     map[string]string
	loading   map[string]bool
}

func newMediaRenderer() *mediaRenderer {
	return &mediaRenderer{
		supported: true,
		fetch:     downloadMedia,
		cache:     make(map[string]string),
		loading:   make(map[string]bool),
	}
}

func (r *mediaRenderer) cached(postID string) string {
	if r == nil || !r.supported {
		return ""
	}
	return r.cache[postID]
}

func (r *mediaRenderer) needsLoad(postID, mediaURL string) bool {
	if r == nil || !r.supported || mediaURL == "" || postID == "" {
		return false
	}
	if _, ok := r.cache[postID]; ok {
		return false
	}
	return !r.loading[postID]
}

func (r *mediaRenderer) markLoading(postID string) {
	if r == nil {
		return
	}
	r.loading[postID] = true
}

func (r *mediaRenderer) store(postID, rendered string) {
	if r == nil {
		return
	}
	r.cache[postID] = rendered
	delete(r.loading, postID)
}

func downloadMedia(ctx context.Context, mediaURL string) ([]byte, error) {
	client := &http.Client{Timeout: mediaDownloadTimeout}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, mediaURL, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("download media: %s", response.Status)
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, maxMediaBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxMediaBytes {
		return nil, fmt.Errorf("download media: image exceeds %d bytes", maxMediaBytes)
	}
	return data, nil
}

// renderMedia downloads Media and converts it to truecolor half-block cells so
// it participates in Bubble Tea layout. Failures yield empty string.
func renderMedia(ctx context.Context, mediaURL string, supported bool, fetch mediaFetcher) string {
	if mediaURL == "" || !supported {
		return ""
	}

	data, err := fetch(ctx, mediaURL)
	if err != nil {
		return ""
	}
	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	return halfBlockArt(picture)
}

func halfBlockArt(picture image.Image) string {
	bounds := picture.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return ""
	}

	dstW := mediaWidthCells
	dstH := mediaHalfRows * 2 // pixel rows before pairing into ▄ cells
	aspect := float64(srcH) / float64(srcW)
	if int(float64(dstW)*aspect) < dstH {
		dstH = max(2, int(float64(dstW)*aspect))
		if dstH%2 == 1 {
			dstH++
		}
	}

	var b strings.Builder
	for y := 0; y < dstH; y += 2 {
		for x := 0; x < dstW; x++ {
			top := sample(picture, bounds, x, y, dstW, dstH)
			bottom := sample(picture, bounds, x, y+1, dstW, dstH)
			tr, tg, tb, _ := top.RGBA()
			br, bg, bb, _ := bottom.RGBA()
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▄",
				br>>8, bg>>8, bb>>8,
				tr>>8, tg>>8, tb>>8,
			)
		}
		b.WriteString("\x1b[0m\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func sample(picture image.Image, bounds image.Rectangle, x, y, dstW, dstH int) color.Color {
	if y >= dstH {
		y = dstH - 1
	}
	srcX := bounds.Min.X + x*bounds.Dx()/dstW
	srcY := bounds.Min.Y + y*bounds.Dy()/dstH
	return picture.At(srcX, srcY)
}
