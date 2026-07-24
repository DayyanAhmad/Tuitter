# Spike: Timeline inline video (Kitty frames in the card)

**Branch:** `research/twitter-video-in-tui`  
**Question:** Idle = poster + ▶ VIDEO in the Timeline thumb; active = silent frame loop **in that same thumb** — no fullscreen, no `ExecProcess`/`mpv` TTY takeover.

Research: [`research-twitter-video-in-tui.md`](research-twitter-video-in-tui.md)

## Run (Ghostty)

```bash
cd "/home/tk-lpt-1339/Data/goofy things/xeeting"

# frames (once)
mkdir -p .scratch/prototype-frames
ffmpeg -y -i .scratch/prototype-sample.mp4 -vf "fps=4,scale=640:360" -frames:v 12 \
  .scratch/prototype-frames/frame-%02d.png

go run ./cmd/xeeting-timeline-videospike
go run ./cmd/xeeting-timeline-videospike --variant=B
```

## Variants (← →)

| | Idle | Inline preview when |
| --- | --- | --- |
| **A Focus-inline** | poster + ▶ | Focus a video Post (`j`/`k`) |
| **B Hover-inline** | poster + ▶ | mouse over a video Post |
| **C Space-inline** | poster + ▶ | Focus + `Space` (toggle) |

`enter` toggles inline play on the Focused video in any variant. Leaving the Post restores the poster.

## How it works

1. Seed each thumb once with `kittyimg.Build` (U=1 placeholders stay in `View()`).
2. On activate: `tea.Tick` + `TransmitPNG` (`a=t`, same image id) swaps frames into that slot.
3. Bubble Tea keeps running — Timeline chrome stays visible.
