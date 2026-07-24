package kittyimg

import (
	"os"
	"strings"
	"testing"
)

func TestBuildUnicodePayloadUsesTransmitThenVirtualPlacement(t *testing.T) {
	png, err := os.ReadFile("../../testdata/spike.png")
	if err != nil {
		t.Fatal(err)
	}

	payload, err := Build(png, 42, 40, 20)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(payload.Transmit, "a=T") {
		t.Fatal("transmit must not use a=T (cursor placement)")
	}
	if !strings.Contains(payload.Transmit, "i=42") {
		t.Fatalf("transmit missing image id:\n%q", truncate(payload.Transmit, 120))
	}
	if !strings.Contains(payload.Transmit, "f=100") {
		t.Fatal("transmit should send PNG (f=100)")
	}
	wantPlace := "\x1b_Ga=p,U=1,i=42,c=40,r=20,q=2\x1b\\"
	if payload.Placement != wantPlace {
		t.Fatalf("placement = %q, want %q", payload.Placement, wantPlace)
	}
	if !strings.Contains(payload.Placeholders, "\U0010EEEE") {
		t.Fatal("placeholders missing U+10EEEE")
	}
	if strings.Contains(payload.Placeholders, "\x1b_G") {
		t.Fatal("placeholders must not include APC")
	}
	if strings.Contains(payload.Placeholders, "\x1b[s") || strings.Contains(payload.Placeholders, "\x1b[u") {
		t.Fatal("placeholders must not save/restore cursor")
	}
	// Image id 42 → RGB(0,0,42). Every placeholder row carries FG so side-by-side
	// body SGR cannot wipe later rows.
	fg := "\x1b[38;2;0;0;42m"
	lines := strings.Split(payload.Placeholders, "\n")
	if len(lines) != 20 {
		t.Fatalf("placeholder rows = %d, want 20", len(lines))
	}
	for i, line := range lines {
		if !strings.Contains(line, fg) {
			t.Fatalf("placeholder row %d missing FG id encoding:\n%q", i, truncate(line, 80))
		}
		if !strings.Contains(line, "\x1b[39m") {
			t.Fatalf("placeholder row %d missing FG reset", i)
		}
	}
}

func TestTransmitPNGReplacesSameImageID(t *testing.T) {
	png, err := os.ReadFile("../../testdata/spike.png")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := TransmitPNG(png, 42)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(tx, "a=T") || strings.Contains(tx, "a=p") {
		t.Fatal("TransmitPNG must only retransmit (a=t), not place")
	}
	if !strings.Contains(tx, "i=42") || !strings.Contains(tx, "f=100") {
		t.Fatalf("transmit missing id/format:\n%q", truncate(tx, 120))
	}
}

func TestClearAllSequence(t *testing.T) {
	if ClearAll() != "\x1b_Ga=d\x1b\\" {
		t.Fatalf("ClearAll = %q", ClearAll())
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
