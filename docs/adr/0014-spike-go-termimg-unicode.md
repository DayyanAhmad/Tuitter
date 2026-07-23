# Spike Kitty unicode placeholders before full UI

Crisp Media path: first prove one Focus image in Ghostty using Kitty unicode placeholders (`a=t` + `a=p,U=1`). Spike validated hand-rolled sequences (go-termimg v0.1.20 `Virtual(true)` omitted `c`/`r` and was insufficient). Production uses `internal/kittyimg`.

**Status:** accepted

**Considered Options:** adopt go-termimg immediately · hand-roll U=1 · spike then integrate

**Spike binary:** `cmd/xeeting-imgspike` — see [`docs/spike-go-termimg-unicode.md`](../spike-go-termimg-unicode.md).
