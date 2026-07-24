# PROTOTYPE — Twitter video media model

**Throwaway.** Answers one question; do not ship the TUI.

## Question

Does **extract `video_info.variants` → pick highest-bitrate `video/mp4` → play in the terminal with `mpv --vo=kitty`** feel right (Ghostty / Kitty graphics)?

## Run (Ghostty)

```bash
go run ./cmd/xeeting-videospike --play    # fixture 5 in this TTY
go run ./cmd/xeeting-videospike           # interactive; 5 then m
```

`m` suspends Bubble Tea and hands the TTY to mpv (`--vo=kitty,tct`).

## Capture

When settled, fold `SelectBestMP4` / `ParseMediaItem` into `internal/xclient`; keep this tree on a throwaway branch.
