---
phase: 04-real-data-light-theme
plan: 01
status: complete
completed: 2026-12-26
---
# Phase 4 Plan 01: Real Data & Light Theme Summary

- `cmd/osmimport` turns an Overpass export (482 raw elements) into 275 cleaned Vijayawada listings in `seed/vijayawada.json`, with a cuisine, nearest neighbourhood and OSM link for each.
- The seed carries no ratings, reviews or rankings of real businesses. `communityScore` averages member rankings, and friends' seeded activity is limited to places they want to try.
- The seed version auto-reseeds old data files.
- Light, warm theme across the CSS, with CARTO light map tiles and an "Illustrative photo" label.

**Requirements:** DATA-02, UI-02
**Verification:** `go vet` and `go test` pass. The live server reseeded (v0 → v3). Home, feed, users, profile, diary, wishlist and collections all return 200. Logging a visit gave myScore 10 and communityScore 10 from 1 ranking.
