# Tastory

## What This Is

Tastory is a social restaurant discovery platform. People log where they ate, rank the places they've visited, keep a wishlist, build collections and see where their friends are eating. Vijayawada is the launch city. It is built as a single Go binary with an embedded web frontend.

## Core Value

Turn every meal into a personal, ranked memory, and let friends' taste guide where you eat next.

## Requirements

### Validated
(None yet — ship to validate)

### Active
See `.planning/REQUIREMENTS.md`.

### Out of Scope
- Food delivery — not the product
- Table booking / reservations — not the product
- Restaurant-owner dashboards — consumer product only
- Real authentication / multi-tenant accounts — single demo user for MVP
- Paid services of any kind — zero-cost constraint

## Context
- Launch city: Vijayawada, Andhra Pradesh (Benz Circle, MG Road, Governorpet, Labbipet, Patamata, Moghalrajpuram, Gunadala, Bhavanipuram).
- Restaurant names in seed data are fictional; neighbourhoods are real.
- Visual direction: dark, cinematic, editorial (#080808 base, amber accent, Inter type).

## Constraints
- **Timebox**: ~60 minutes to a working MVP.
- **Cost**: $0 — no paid APIs, no hosted DB, no API keys.
- **Stack**: Go (stdlib only) backend, vanilla JS SPA embedded via `embed`, JSON-file persistence, Leaflet + OpenStreetMap for maps.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Stdlib `net/http` with Go 1.22+ routing patterns | Zero dependencies, fast build | — Pending |
| JSON file store with mutex | No CGO, no DB server, portable | — Pending |
| Vanilla JS hash-router SPA | No Node toolchain, embedded in binary | — Pending |
| Pairwise-comparison ranking | Rankings feel personal and relative, not just star counts | — Pending |

---
*Last updated: 2026-12-26 after initialization*
