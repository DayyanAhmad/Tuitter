# Dead Session hard-stops and requires re-import

Cookie Sessions fail often. On auth failure, v1 shows a clear error and requires re-import into the Session store. We reject silently stale Timelines and automatic wipe-without-confirmation.

**Status:** accepted

**Considered Options:** hard stop + re-import · soft stale banner · auto-wipe into import UI
