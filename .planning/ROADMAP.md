# Roadmap: Tastory

## Overview

Three coarse phases take Tastory from empty folder to a public, documented MVP within one hour: a working discovery core, the personal and social layer, then docs and release.

## Phases

- [x] **Phase 1: Discovery Core** - Go API, JSON store, seed data, app shell, Home, Discover, Map, Wishlist, Detail
- [x] **Phase 2: Diary, Rankings & Social** - Visit logging, pairwise rankings, collections, friends feed, profile
- [x] **Phase 3: Docs & Release** - PRD, README, verification, GitHub repo
- [x] **Phase 4: Real Data & Light Theme** - Real Vijayawada listings from OpenStreetMap, honest scoring, light visual theme
- [x] **Phase 7: Landing, Photos & Docker** - Landing page, member photo uploads, Docker Compose deployment
- [x] **Phase 6: Accounts & Polish** - Sign-up-first flow, per-user data, onboarding, data-honesty audit, smoothness fixes
- [x] **Phase 5: Coverage & Add-a-Place** - All branches + bakeries/bars, member-added places, history-preserving data refresh, black theme, overlap fixes

## Phase Details

### Phase 1: Discovery Core
**Goal**: A user can browse, search, map and save Vijayawada restaurants in a polished dark UI
**Depends on**: Nothing (first phase)
**Requirements**: DATA-01, NAV-01, NAV-02, HOME-01, HOME-02, HOME-03, HOME-04, HOME-05, DISC-01, DISC-02, WISH-01
**Success Criteria** (what must be TRUE):
  1. `go run .` serves the app on :8080 with all 6 nav routes working
  2. Search/filter returns matching restaurants; map shows pins
  3. Saving a restaurant survives a server restart
**Plans**: 1 plan

Plans:
- [x] 01-01: Backend + store + seed + SPA shell + discovery pages

### Phase 2: Diary, Rankings & Social
**Goal**: A user can log visits, build a ranked list, curate collections and follow friends
**Depends on**: Phase 1
**Requirements**: DIARY-01, DIARY-02, RANK-01, COLL-01, SOC-01, SOC-02, PROF-01
**Success Criteria** (what must be TRUE):
  1. Logging a visit triggers pairwise comparisons and places it in the ranking
  2. Social feed shows friends' activity; follow toggles persist
  3. Profile stats reflect logged visits
**Plans**: 1 plan

Plans:
- [x] 02-01: Diary, ranking engine, collections, social, profile

### Phase 3: Docs & Release
**Goal**: Recruiter-ready repository on GitHub
**Depends on**: Phase 2
**Requirements**: (none — release)
**Success Criteria** (what must be TRUE):
  1. README and docs/PRD.md describe the product, stack and how to run
  2. `go vet` and `go build` pass; smoke tests pass against live endpoints
  3. Public GitHub repo created and pushed
**Plans**: 1 plan

Plans:
- [x] 03-01: PRD, README, verify, publish

### Phase 4: Real Data & Light Theme
**Goal**: Replace fictional restaurants with real Vijayawada listings and switch to a light theme
**Depends on**: Phase 3
**Requirements**: DATA-02, UI-02
**Success Criteria** (what must be TRUE):
  1. Every restaurant is a real OpenStreetMap listing inside Vijayawada, with attribution
  2. No seeded ratings or reviews of real businesses; scores come only from member rankings
  3. The UI uses a light, warm palette throughout, including the map tiles
**Plans**: 1 plan

Plans:
- [x] 04-01: OSM importer, seed loader, community scores, light theme, docs

### Phase 5: Coverage & Add-a-Place
**Goal**: Close gaps in restaurant coverage and polish the visual theme
**Depends on**: Phase 4
**Requirements**: DATA-03, ADD-01, UI-03
**Success Criteria** (what must be TRUE):
  1. Chain branches, bakeries, sweet shops and bars are listed (437 places)
  2. A member can add a missing place and log a visit to it immediately
  3. Refreshing the dataset keeps the user's visits, rankings, saves and collections
  4. Black-and-white theme; no text overlaps images or other text
**Plans**: 1 plan

Plans:
- [x] 05-01: Wider import, stable IDs, migration, add-place flow, theme and overlap fixes

### Phase 6: Accounts & Polish
**Goal**: Start from sign-up, give every member their own data, and remove any invented data
**Depends on**: Phase 5
**Requirements**: AUTH-01..06, DATA-04, UX-01
**Success Criteria** (what must be TRUE):
  1. A new visitor sees sign-up; no API data is available without a session
  2. Each member's diary, rankings, saves, collections and follows are their own
  3. The seed holds no invented opinions; descriptions, neighbourhoods and listings come from OpenStreetMap; sample people and stock photos are labelled
  4. No double submissions; stale renders ignored; errors give feedback
**Plans**: 1 plan

Plans:
- [x] 06-01: Auth, per-request user context, onboarding, honesty audit, reviewer fixes

### Phase 7: Landing, Photos & Docker
**Goal**: A real front door for signed-out visitors, member photos instead of stock pictures, and all data kept inside Docker
**Depends on**: Phase 6
**Requirements**: AUTH-07, AUTH-08, PHOTO-01..04, DATA-02
**Success Criteria** (what must be TRUE):
  1. Signed-out visitors land on a home page with Sign up and Log in; the hero is an interactive "which would you pick?" split
  2. Members can upload photos; the newest replaces the stock picture; uploads are re-encoded and served only to members
  3. `docker compose up -d` runs the app with data in a named volume; nothing is written to the project folder
  4. Everything stays free (no paid services or keys)
**Plans**: 1 plan

Plans:
- [x] 07-01: Landing page iterations, photo uploads, Dockerfile + compose

## Progress

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Discovery Core | 1/1 | Complete | 2026-12-26 |
| 2. Diary, Rankings & Social | 1/1 | Complete | 2026-12-26 |
| 3. Docs & Release | 1/1 | Complete | 2026-12-26 |
| 4. Real Data & Light Theme | 1/1 | Complete | 2026-12-26 |
| 5. Coverage & Add-a-Place | 1/1 | Complete | 2026-12-26 |
| 6. Accounts & Polish | 1/1 | Complete | 2026-12-26 |
| 7. Landing, Photos & Docker | 1/1 | Complete | 2026-12-26 |
