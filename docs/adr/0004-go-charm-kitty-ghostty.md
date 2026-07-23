# v1 TUI stack is Go Charm; images via Kitty protocol under Ghostty

Nicest-UI goal favors Bubble Tea + Lip Gloss for layout and styling. Inline Post media uses the Kitty graphics protocol with Ghostty as the host terminal (not libghostty, not the Kitty app). Rust/ratatui remains viable but was rejected for Charm’s polish path.

**Status:** accepted

**Considered Options:** Go Charm + Kitty-under-Ghostty · Rust ratatui + ratatui-image · language-agnostic “whatever’s fastest”
**Consequences:** Image quality depends on running inside a Kitty-protocol terminal (Ghostty). Degraded fallback (e.g. half-blocks) may be needed elsewhere.
