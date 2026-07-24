package kittyimg

import (
	"encoding/base64"
	"fmt"
	"strings"
)

const (
	chunkSize       = 4096
	placeholderChar = "\U0010EEEE"
)

// Payload is a Kitty unicode-placeholder render: transmit image data, create a
// virtual placement, then draw grid-bound placeholders (no a=T cursor place).
type Payload struct {
	Transmit     string
	Placement    string
	Placeholders string
}

// Build creates a Kitty U=1 payload from PNG bytes for the given image id and
// cell size. Transmit uses default action a=t (no cursor placement).
func Build(png []byte, imageID uint32, cols, rows int) (Payload, error) {
	if len(png) == 0 {
		return Payload{}, fmt.Errorf("empty png")
	}
	if cols <= 0 || rows <= 0 {
		return Payload{}, fmt.Errorf("cols and rows must be positive")
	}
	if imageID == 0 {
		return Payload{}, fmt.Errorf("image id must be non-zero")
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

	return Payload{
		Transmit:     tx.String(),
		Placement:    fmt.Sprintf("\x1b_Ga=p,U=1,i=%d,c=%d,r=%d,q=2\x1b\\", imageID, cols, rows),
		Placeholders: flowPlaceholders(imageID, rows, cols),
	}, nil
}

// TransmitPNG builds a Kitty a=t sequence that replaces image data for imageID.
// Existing U=1 placeholders keep showing the new frame (no re-place).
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

// ClearAll returns the Kitty delete-all-images sequence.
func ClearAll() string {
	return "\x1b_Ga=d\x1b\\"
}

func flowPlaceholders(imageID uint32, rows, cols int) string {
	colorCode := imageID & 0xFFFFFF
	red := (colorCode >> 16) & 0xFF
	green := (colorCode >> 8) & 0xFF
	blue := colorCode & 0xFF
	idExtra := byte(imageID >> 24)
	// FG image-id on every row so side-by-side body text (lipgloss SGR) on the
	// same line cannot wipe the color for later placeholder rows.
	fg := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", red, green, blue)

	var b strings.Builder
	for r := 0; r < rows; r++ {
		if r > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(fg)
		for c := 0; c < cols; c++ {
			b.WriteString(placeholder(uint16(r), uint16(c), idExtra))
		}
		b.WriteString("\x1b[39m")
	}
	return b.String()
}

func placeholder(row, column uint16, idExtra byte) string {
	return placeholderChar + string(diacritic(row)) + string(diacritic(column)) + string(diacritic(uint16(idExtra)))
}

func diacritic(pos uint16) rune {
	if int(pos) >= len(diacritics) {
		return diacritics[0]
	}
	return diacritics[pos]
}
