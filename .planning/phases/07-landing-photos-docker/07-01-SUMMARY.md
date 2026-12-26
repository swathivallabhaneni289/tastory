---
phase: 07-landing-photos-docker
plan: 01
status: complete
completed: 2026-12-26
---
# Phase 7 Plan 01: Landing, Photos & Docker Summary

- **Landing page.** Went through several design iterations based on feedback; it now opens on a full-screen light/dark "which would you pick?" split. Rank four dishes, then see your list next to the sign-up panel. Below that: how it works, feature cards, real neighbourhood list, closing panel. The header spans the full width. The auth pages are single cards with a corner back arrow and a show-password eye.
- **Member photos** (`photos.go`). Uploads come from the log-meal modal or the restaurant page. The browser resizes them to 1600px JPEG. The server accepts only JPEG/PNG up to 10 MB and 4096 px, re-encodes them (dropping EXIF), stores them under random names in an uploads dir next to the data file, and serves them to members only. Uploads are limited to 30 per hour, and members can delete their own. The restaurant `memberPhoto` field drives covers everywhere.
- **Docker.** The Dockerfile does a static build into distroless as non-root. Compose defines a named volume `tastory-data` and binds the port to 127.0.0.1. The user's existing account was copied into the volume and the local `data/` folder was removed.
- **Visual QA.** Done with an offscreen WebKit renderer at desktop and mobile widths.

**Verification:** `go test` passes (adds `TestPhotos`). A throwaway container tested sign-up, upload, and that session and photo persist across a restart. The volume ownership check shows uid 65532. Cost audit: every dependency is free (Docker Desktop is free for personal use).
