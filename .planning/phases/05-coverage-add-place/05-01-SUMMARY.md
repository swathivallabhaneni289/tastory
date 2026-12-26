---
phase: 05-coverage-add-place
plan: 01
status: complete
completed: 2026-12-26
---
# Phase 5 Plan 01: Coverage & Add-a-Place Summary

- The importer keeps every chain branch (deduping pins within 150 m), adds bakeries, sweet shops, bars and food courts, widens the area to the suburbs, excludes the south bank of the Krishna, and skips milk booths. Result: 437 places (up from 275).
- Stable `osm-<type><id>` IDs. `migrate()` remaps old IDs by ID, then name and area, then name, and keeps visits, rankings, saves, the user's collections and member-added places.
- `POST /api/restaurants`, plus add-a-place entry points in Discover, the no-results state and Log a meal.
- Black-and-white palette and monochrome avatars. Restaurant titles moved below the photo. Collection-card image overflow fixed (reported by the user with a screenshot).

**Verification:** `go vet` and `go test` pass, including `TestMigrateKeepsUserHistory`. The live server migrated v3 → v4 and kept the user's 3 saves and their collection. POST returned 201, then 409 for the duplicate and 400 for a bad name or cuisine.
