---
phase: 06-accounts-polish
plan: 01
status: complete
completed: 2026-12-26
---
# Phase 6 Plan 01: Accounts & Polish Summary

- `auth.go` adds sign-up, login and logout. Passwords use PBKDF2-SHA256 (stdlib, Go 1.24) and are stored with credentials kept apart from public users. Session tokens are stored hashed. Logins are rate-limited per email.
- Every handler runs on a request-scoped `ctx{App, me}`, so data belongs to each account. `migrate()` keeps every real account and all user-created data across dataset refreshes.
- The frontend opens on sign-up or login, then shows a welcome step (follow sample people). Log out is on the profile.
- Data-honesty audit: neighbourhoods come from OSM place nodes, descriptions state only listed facts, inferred cuisines are flagged, and sample people and stock photos are labelled. Generic shop names are filtered (432 places).
- An independent frontend review found 10 issues, all fixed: double submits, the double-click compare, venue labels for 93 places, the stale collection picker, the 409 in log flow, the render race, error toasts and local date parsing.

**Verification:** `go test` passes (`TestAuth`, `TestEndToEndFlows`, `TestSeedHasNoInventedOpinions`, `TestMigrateKeepsUserHistory`). Live smoke test: 401 when signed out, signup 201 with an HttpOnly cookie, all pages 200, logout 204, then 401. No plaintext password in the data file.
