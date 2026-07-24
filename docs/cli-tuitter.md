# CLI entrypoints

Day-to-day command: **`tuitter`**.

| Binary | Package |
| --- | --- |
| `tuitter` | `./cmd/tuitter` |
| `xeeting` | `./cmd/xeeting` (legacy alias) |

Both call the same Reader (`internal/app`).

```bash
go install ./cmd/tuitter
tuitter
```
