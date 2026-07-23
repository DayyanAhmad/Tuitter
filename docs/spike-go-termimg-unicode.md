# Spike: Kitty unicode placeholders (ADR 0014)

Throwaway + production path for crisp Ghostty images via Kitty **unicode placeholders** (`U=1`).

## Run (must be Ghostty)

```bash
cd "/home/tk-lpt-1339/Data/goofy things/xeeting"
go run ./cmd/xeeting-imgspike --plain
go run ./cmd/xeeting-imgspike
```

## Pass / fail

Expect a **sharp blue/orange checkerboard** in a ~40×20 cell box.

## Production

`internal/kittyimg` builds `a=t` transmit + `a=p,U=1,c,r` placement + flow placeholders. The Reader seeds APC once via a Bubble Tea command; `View()` only emits placeholders for Focus/Detail Media.
