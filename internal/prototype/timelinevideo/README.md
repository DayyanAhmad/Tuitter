# PROTOTYPE — Timeline inline video (Kitty frames in the card)

**Throwaway.** Not production Reader code.

## Question

On the Timeline, can video feel right as:

- **Idle:** poster picture + ▶ VIDEO **inside the card thumb**
- **Active (Focus / hover):** silent frame loop **in that same thumb** — Timeline stays interactive, no fullscreen, no `mpv`/`ExecProcess` TTY takeover

## Variants (← →)

| Key | Name | Starts inline preview |
| --- | --- | --- |
| A | Focus-inline | keyboard Focus on a video Post |
| B | Hover-inline | mouse over a video Post |
| C | Space-inline | Focus + `Space` |

Leaving the Post (or Space again on C) restores the poster.

## Run (Ghostty)

```bash
# once: extract frames if missing
ffmpeg -y -i .scratch/prototype-sample.mp4 -vf "fps=4,scale=640:360" -frames:v 12 .scratch/prototype-frames/frame-%02d.png

go run ./cmd/xeeting-timeline-videospike
```

Playback = retransmit PNGs to the same Kitty image id (`a=t`); U=1 placeholders in `View()` stay put.
