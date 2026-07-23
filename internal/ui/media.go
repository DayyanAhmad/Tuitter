package ui

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	mediaDownloadTimeout = 5 * time.Second
	maxMediaBytes        = 12 << 20
	mediaWidthCells      = 40
	maxMediaPixels       = 480
	kittyDeleteAll       = "\x1b_Ga=d\x1b\\"
)

type mediaFetcher func(context.Context, string) ([]byte, error)

// mediaRenderer caches Kitty placements for Post Media. Downloads never happen
// inside View; callers schedule loadFocusedMedia commands instead.
type mediaRenderer struct {
	supported bool
	fetch     mediaFetcher
	cache     map[string]string
	loading   map[string]bool
}

func newMediaRenderer() *mediaRenderer {
	return &mediaRenderer{
		supported: supportsKittyMedia(),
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

func supportsKittyMedia() bool {
	return os.Getenv("TERM_PROGRAM") == "ghostty" || os.Getenv("GHOSTTY_RESOURCES_DIR") != ""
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

// renderKittyMedia emits a Kitty graphics placement for a downloaded image.
// An unsupported terminal, failed download, or invalid image intentionally
// yields no output so the Post text remains readable.
func renderKittyMedia(ctx context.Context, mediaURL string, supported bool, fetch mediaFetcher) string {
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
	return kittyPlacement(mediaURL, picture)
}

func kittyPlacement(mediaURL string, picture image.Image) string {
	bounds := picture.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return ""
	}
	width, height = scaledMediaSize(width, height)

	rgb := make([]byte, 0, width*height*3)
	for y := 0; y < height; y++ {
		sourceY := bounds.Min.Y + y*bounds.Dy()/height
		for x := 0; x < width; x++ {
			sourceX := bounds.Min.X + x*bounds.Dx()/width
			red, green, blue, _ := picture.At(sourceX, sourceY).RGBA()
			rgb = append(rgb, byte(red>>8), byte(green>>8), byte(blue>>8))
		}
	}

	encoded := base64.StdEncoding.EncodeToString(rgb)
	imageID := kittyImageID(mediaURL)
	var output strings.Builder
	for len(encoded) > 0 {
		chunkSize := min(len(encoded), 4096)
		more := 0
		if chunkSize < len(encoded) {
			more = 1
		}
		if output.Len() == 0 {
			fmt.Fprintf(&output, "\x1b_Ga=T,f=24,s=%d,v=%d,i=%d,m=%d;%s\x1b\\", width, height, imageID, more, encoded[:chunkSize])
		} else {
			fmt.Fprintf(&output, "\x1b_Gm=%d;%s\x1b\\", more, encoded[:chunkSize])
		}
		encoded = encoded[chunkSize:]
	}

	rows := min(20, max(1, height*mediaWidthCells/(width*2)))
	fmt.Fprintf(&output, "\x1b_Ga=p,i=%d,c=%d,r=%d;\x1b\\", imageID, mediaWidthCells, rows)
	output.WriteString(strings.Repeat("\n", rows))
	return output.String()
}

func scaledMediaSize(width, height int) (int, int) {
	if width <= maxMediaPixels && height <= maxMediaPixels {
		return width, height
	}
	if width >= height {
		return maxMediaPixels, max(1, height*maxMediaPixels/width)
	}
	return max(1, width*maxMediaPixels/height), maxMediaPixels
}

func kittyImageID(mediaURL string) uint32 {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(mediaURL))
	return hash.Sum32()
}
