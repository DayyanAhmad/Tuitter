# Spike: Twitter video extract → in-terminal play (prototype)

Throwaway TUI. Answers: does **extract `video_info` → max-bitrate MP4 → play in the terminal with `mpv --vo=kitty`** feel right?

Research: [`research-twitter-video-in-tui.md`](research-twitter-video-in-tui.md)

## Run (must be Ghostty — Kitty graphics)

```bash
cd "/home/tk-lpt-1339/Data/goofy things/xeeting"
go run ./cmd/xeeting-videospike --check   # fixture assertions
go run ./cmd/xeeting-videospike --play    # fixture 5 straight into this TTY
go run ./cmd/xeeting-videospike           # interactive TUI; press 5 then m
```

## Keys (interactive)

| Key | Action |
| --- | --- |
| `1`–`5` | Load fixture scenarios |
| `j` / `k` | Focus next / previous attachment |
| `o` | Plan in-terminal kitty play (dry) |
| `m` | **Play in this terminal** via `mpv --vo=kitty,tct` (`ExecProcess`) |
| `w` | Plan external window play (dry) |
| `q` | Quit |

Fixture `5` uses `.scratch/prototype-sample.mp4`.

## Pass feel

- `m` / `--play` draws video **inside the terminal** (Kitty graphics on Ghostty), not a separate OS window.
- Fixture `2`: play URL is still `https://video-high.mp4` (HLS ignored).
- Fixture `1` / `4`: not openable.
