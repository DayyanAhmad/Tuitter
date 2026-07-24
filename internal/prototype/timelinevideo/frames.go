package timelinevideo

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	chunkSize = 4096
)

// TransmitPNG builds a Kitty a=t sequence that replaces image data for imageID.
// U=1 placeholders already on screen keep showing the new frame (no re-place).
func TransmitPNG(png []byte, imageID uint32) (string, error) {
	if len(png) == 0 {
		return "", fmt.Errorf("empty png")
	}
	if imageID == 0 {
		return "", fmt.Errorf("image id must be non-zero")
	}
	encoded := base64.StdEncoding.EncodeToString(png)
	var tx strings.Builder
	first := true
	for len(encoded) > 0 {
		chunk := encoded
		more := 0
		if len(encoded) > chunkSize {
			chunk = encoded[:chunkSize]
			encoded = encoded[chunkSize:]
			more = 1
		} else {
			encoded = ""
		}
		if first {
			fmt.Fprintf(&tx, "\x1b_Gf=100,t=d,i=%d,q=2,m=%d;%s\x1b\\", imageID, more, chunk)
			first = false
		} else {
			fmt.Fprintf(&tx, "\x1b_Gm=%d;%s\x1b\\", more, chunk)
		}
	}
	return tx.String(), nil
}

// LoadFramePNGs reads PNGs from a directory (sorted by name).
func LoadFramePNGs(dir string) ([][]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out [][]byte
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no png frames in %s", dir)
	}
	return out, nil
}
