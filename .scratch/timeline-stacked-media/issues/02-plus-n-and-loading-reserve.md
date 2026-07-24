# 02 — Keep +N and loading reserve on stacked Timeline

**What to build:** On the always-stacked Timeline path (including wide terminals), multi-image Media Posts still show a clear `+N` hint for extras beyond the first image, and loading/failed Media still reserves the full ~24×8 thumb box so card height does not jump when the image arrives. Timeline still shows only the first image; Detail carousel stays as today.

**Blocked by:** 01 — Always-stack Timeline Media

**Status:** done

- [x] Single-image Media Posts show no `+N` hint
- [x] Multi-image Media Posts show `+N` where N is the count of images beyond the first
- [x] Loading/failed Media reserves the thumb box height on stacked Timeline (wide and narrow)
- [x] Timeline still renders only the first image
- [x] Detail still cycles all images with existing keys
