# Requirements: Tastory

**Defined:** 2026-12-26
**Core Value:** Turn every meal into a personal, ranked memory, and let friends' taste guide where you eat next.

## v1 Requirements

### Shell & Navigation
- [x] **NAV-01**: Persistent sidebar on desktop, bottom nav on mobile, 6 working routes (Home, Discover, Diary, Wishlist, Social, Profile)
- [x] **NAV-02**: Restaurant detail view reachable from every card

### Home
- [x] **HOME-01**: Personalised greeting with search input
- [x] **HOME-02**: "Trending in Vijayawada" image-led cards (name, cuisine, area, price, rating, save)
- [x] **HOME-03**: Discover-by-cuisine tiles (Indian, Italian, Chinese, Japanese, Korean, Mexican, Cafes, Street Food, Desserts)
- [x] **HOME-04**: "Popular with friends" strip
- [x] **HOME-05**: Curated collections

### Discover
- [x] **DISC-01**: Search by name/cuisine/area; filter by cuisine and price
- [x] **DISC-02**: Interactive map of restaurants (Leaflet/OSM)

### Diary & Rankings
- [x] **DIARY-01**: Log a visit with date, sentiment, dishes and review
- [x] **RANK-01**: Pairwise "which did you prefer?" insertion to build a personal ranked list with derived 0–10 scores
- [x] **DIARY-02**: Diary timeline of visits

### Wishlist & Collections
- [x] **WISH-01**: Save/unsave restaurants; wishlist page
- [x] **COLL-01**: Create collections and add restaurants to them

### Social
- [x] **SOC-01**: Friends activity feed (visits, reviews)
- [x] **SOC-02**: Follow/unfollow friends

### Profile
- [x] **PROF-01**: Profile with stats (visits, ranked, cuisines, top 3), taste profile

### Data & Theme (added 2026-12-26)
- [x] **DATA-02**: Real Vijayawada listings from OpenStreetMap with ODbL attribution; no invented ratings for real businesses
- [x] **UI-02**: Light visual theme
- [x] **DATA-03**: Fuller coverage (all branches, bakeries, sweet shops, bars) with stable IDs and history-preserving refresh
- [x] **ADD-01**: Members can add missing places
- [x] **UI-03**: Black-and-white palette; no overlapping text

### Accounts (added 2026-12-26)
- [x] **AUTH-01..06**: Sign-up-first flow, login/logout, per-account data, onboarding, secure storage
- [x] **DATA-04**: No invented data: OSM-derived descriptions and neighbourhoods, inferred cuisines flagged, sample people and stock photos labelled
- [x] **UX-01**: No double submits, stale-render guard, error feedback

### Landing, photos & Docker (added 2026-12-26)
- [x] **AUTH-07/08**: Landing page with "this or that" hero; show-password eye; back arrow
- [x] **PHOTO-01..04**: Member photo uploads, cover replacement, safe re-encoding, owner deletion
- [x] **DATA-02**: Docker Compose with named volume; nothing stored in the project folder

### Persistence
- [x] **DATA-01**: All user actions persist across server restarts

## v2 Requirements
- **AUTH-09**: Email verification, password reset
- **REC-01**: Taste-based recommendation model
- **CITY-01**: Multi-city expansion (Hyderabad, Bengaluru, Chennai…)
- **PHOTO-01**: User photo uploads

## Out of Scope
| Feature | Reason |
|---------|--------|
| Delivery, booking | Not the product |
| Owner dashboard | Consumer-only |
| Paid map/places APIs | Zero-cost constraint |

## Traceability
| Requirement | Phase | Status |
|-------------|-------|--------|
| DATA-01, NAV-01, NAV-02, HOME-01..05, DISC-01, DISC-02, WISH-01 | Phase 1 | Complete |
| DIARY-01, DIARY-02, RANK-01, COLL-01, SOC-01, SOC-02, PROF-01 | Phase 2 | Complete |
| (docs + release) | Phase 3 | Complete |
| DATA-02, UI-02 | Phase 4 | Complete |
| DATA-03, ADD-01, UI-03 | Phase 5 | Complete |

---
*Last updated: 2026-12-26*
