# Requirements: Tastory

**Defined:** 2026-12-26
**Core Value:** Turn every meal into a personal, ranked memory, and let friends' taste guide where you eat next.

## v1 Requirements

### Shell & Navigation
- [ ] **NAV-01**: Persistent sidebar on desktop, bottom nav on mobile, 6 working routes (Home, Discover, Diary, Wishlist, Social, Profile)
- [ ] **NAV-02**: Restaurant detail view reachable from every card

### Home
- [ ] **HOME-01**: Personalised greeting with search input
- [ ] **HOME-02**: "Trending in Vijayawada" image-led cards (name, cuisine, area, price, rating, save)
- [ ] **HOME-03**: Discover-by-cuisine tiles (Indian, Italian, Chinese, Japanese, Korean, Mexican, Cafes, Street Food, Desserts)
- [ ] **HOME-04**: "Popular with friends" strip
- [ ] **HOME-05**: Curated collections

### Discover
- [ ] **DISC-01**: Search by name/cuisine/area; filter by cuisine and price
- [ ] **DISC-02**: Interactive map of restaurants (Leaflet/OSM)

### Diary & Rankings
- [ ] **DIARY-01**: Log a visit with date, sentiment, dishes and review
- [ ] **RANK-01**: Pairwise "which did you prefer?" insertion to build a personal ranked list with derived 0–10 scores
- [ ] **DIARY-02**: Diary timeline of visits

### Wishlist & Collections
- [ ] **WISH-01**: Save/unsave restaurants; wishlist page
- [ ] **COLL-01**: Create collections and add restaurants to them

### Social
- [ ] **SOC-01**: Friends activity feed (visits, reviews)
- [ ] **SOC-02**: Follow/unfollow friends

### Profile
- [ ] **PROF-01**: Profile with stats (visits, ranked, cuisines, top 3), taste profile

### Persistence
- [ ] **DATA-01**: All user actions persist across server restarts

## v2 Requirements
- **AUTH-01**: Real accounts and sign-in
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
| DATA-01, NAV-01, NAV-02, HOME-01..05, DISC-01, DISC-02, WISH-01 | Phase 1 | Pending |
| DIARY-01, DIARY-02, RANK-01, COLL-01, SOC-01, SOC-02, PROF-01 | Phase 2 | Pending |
| (docs + release) | Phase 3 | Pending |

---
*Last updated: 2026-12-26*
