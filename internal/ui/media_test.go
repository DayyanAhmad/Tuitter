package ui

import "testing"

func TestMediaMarkerIsPlainText(t *testing.T) {
	if mediaMarker == "" {
		t.Fatal("media marker must be non-empty")
	}
	for _, bad := range []string{"\x1b_G", "\x1b[", "▄"} {
		if contains := false; len(mediaMarker) > 0 {
			for i := 0; i+len(bad) <= len(mediaMarker); i++ {
				if mediaMarker[i:i+len(bad)] == bad {
					contains = true
				}
			}
			if contains {
				t.Fatalf("media marker must not contain %q", bad)
			}
		}
	}
}
