# Body links use entities, display_url, OSC 8, and `u`

In-body URLs come from GraphQL URL entities mapped onto the Post (`display_url` + expanded target). Timeline, Detail, and reply bodies substitute the short display label, style it as a link, and wrap OSC 8 so Ghostty can open the target. Entities only — no bare-domain guesses. Trailing media-card `t.co` is omitted when that URL is already shown as Media. `u` lists non-MediaTail body links on Focus / Detail original for keyboard open-by-number. `o` / `y` stay Post URL open/copy (ADR 0008).

**Status:** accepted

**Considered Options:** `o`/`y` open first body link · entities + OSC 8 + `u` picker · bare-domain autodetection
