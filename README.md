<div align="center">

# tastory

**Rank, remember and share where you eat.**

A social restaurant discovery app. Log your meals, rank places head-to-head, keep a wishlist, build collections and see where your friends are eating. Launching in **Vijayawada**.

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Dependencies](https://img.shields.io/badge/dependencies-0-success)
![Cost](https://img.shields.io/badge/running%20cost-%240-d9893d)
![License](https://img.shields.io/badge/license-MIT-lightgrey)

</div>

---

## Why Tastory?

Star ratings blur together. A 4.2★ place could be your favourite or your worst meal of the year. Tastory asks a simpler question after every meal:

> **"Which did you prefer?"**

A few quick head-to-head comparisons place each restaurant in your **personal ranking**, and a 0–10 score comes from where it lands. Over time you build a dining diary that reflects your taste, and a feed of friends whose taste you trust.

Tastory is **not** a delivery app, a booking app or a listings site. It's about discovering, experiencing, rating, remembering and sharing restaurants.

## Features

| | |
|---|---|
| 🏠 **Home** | Personalised greeting and search, *Trending in Vijayawada*, nine cuisine tiles, *Popular with friends* and curated collections |
| 🧭 **Discover** | Search by name, dish, cuisine or neighbourhood. Filter by cuisine, price and area, and sort. Switch between a **grid** and a **dark map** with score pins |
| 📖 **My Diary** | Log visits (sentiment, date, dishes, notes). See your **rankings** grouped by sentiment and a **timeline** by month |
| ⚖️ **Head-to-head ranking** | Binary-insertion comparisons, at most ⌈log₂(n+1)⌉ questions, give a 0–10 score inside a sentiment band |
| 🔖 **Wishlist** | Save from any card. Visited places drop off automatically |
| 🗂️ **Collections** | Make your own lists and browse editorial guides such as *Best biryani in Vijayawada*, *Hidden gems*, *Best brunch spots* and *Date night* |
| 👥 **Social** | Friends' activity feed, follow and unfollow, and friend profiles with their top 3 |
| 👤 **Profile** | Stats, a top-3 podium, and a taste profile (cuisine and neighbourhood breakdown) |
| 💾 **Persistence** | Every action is saved to a local JSON file and survives restarts |
| 📱 **Responsive** | Sidebar on desktop, floating bottom nav on mobile |

## Quick start

Requires **Go 1.22+** (it uses the method and path patterns in `net/http`'s router).

```bash
git clone https://github.com/swathivallabhaneni289/tastory.git
cd tastory
go run .
```

Open **http://localhost:8080**.

On first run the app creates `data/store.json` with seed data. Delete that file to reset.

```bash
# Options
go run . -addr :3000 -data /tmp/tastory.json
# or with environment variables
ADDR=:3000 TASTORY_DATA=/tmp/tastory.json go run .

# Build one self-contained binary (frontend embedded)
go build -o tastory . && ./tastory

# Tests
go test ./...
```

## The ranking algorithm

1. Pick a sentiment: **Loved it**, **It was fine** or **Didn't like it**.
2. Tastory binary-searches your existing list for that sentiment, asking *"Which did you prefer?"* at each midpoint. Choosing **Too close to call** places it right after the compared restaurant.
3. The restaurant is inserted at that index, and every score in the group is recomputed:

| Sentiment | Band | Formula |
|---|---|---|
| Loved it | 10.0 → 6.8 | `score = hi − (hi − lo) · i / (n − 1)` |
| It was fine | 6.7 → 4.0 | (same) |
| Didn't like it | 3.9 → 0.5 | (same) |

The score logic is in [`store.go`](store.go) (`positionScore`, `placeInRanking`). The comparison UI is `compareFlow` in [`web/app.js`](web/app.js).

## Architecture

```
┌────────────────────────── single Go binary ──────────────────────────┐
│                                                                      │
│   embed.FS  ──►  web/ (index.html · app.css · app.js)   ◄── browser  │
│                                                                      │
│   net/http ServeMux ──► handlers (api.go) ──► Store (store.go)       │
│                                               │  RWMutex             │
│                                               ▼                      │
│                                      data/store.json (atomic write)  │
└──────────────────────────────────────────────────────────────────────┘
```

- **Backend:** Go standard library only. `net/http` routing patterns, `encoding/json`, `embed`.
- **Storage:** JSON file protected by a `sync.RWMutex`, written atomically (temp file, then rename). No CGO and no database server.
- **Frontend:** Vanilla JS single-page app with hash routing. No framework and no build step.
- **Maps:** [Leaflet](https://leafletjs.com/) with © OpenStreetMap contributors and CARTO dark tiles. No API key.
- **Fonts and images:** Inter from Google Fonts; photography from [Unsplash](https://unsplash.com/license).

### Project layout

```
.
├── main.go          # entrypoint, flags, embedded static server
├── api.go           # HTTP routes + handlers + view models
├── store.go         # data model, JSON persistence, ranking logic
├── seed.go          # Vijayawada launch dataset
├── store_test.go    # ranking + persistence tests
├── web/
│   ├── index.html   # app shell
│   ├── app.css      # design system + components
│   └── app.js       # router, views, modals, ranking flow
├── docs/PRD.md      # product requirements document
└── .planning/       # GSD planning artifacts (project, requirements, roadmap, state)
```

## API

All endpoints return JSON. The MVP acts as a single demo user.

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/me` | Current user |
| `GET` | `/api/home` | Trending, friends' picks, cuisine tiles, curated collections |
| `GET` | `/api/restaurants?q=&cuisine=&price=&area=&sort=` | Search and filter |
| `GET` | `/api/restaurants/{id}` | Detail, reviews, similar places, your collections |
| `POST` / `DELETE` | `/api/restaurants/{id}/save` | Save or unsave |
| `GET` | `/api/wishlist` | Saved restaurants |
| `GET` | `/api/diary` | Your visits, newest first |
| `GET` | `/api/rankings` | Ranked list and sentiment groups |
| `POST` | `/api/visits` | Log a visit `{restaurantId, sentiment, position, date, dishes[], review}` |
| `DELETE` | `/api/visits/{id}` | Delete a visit |
| `GET` | `/api/feed` | Activity from people you follow |
| `GET` | `/api/users` · `/api/users/{id}` | People, and a person's profile |
| `POST` / `DELETE` | `/api/users/{id}/follow` | Follow or unfollow |
| `GET` / `POST` | `/api/collections` | List or create collections |
| `GET` | `/api/collections/{id}` | Collection detail |
| `POST` | `/api/collections/{id}/items` | Add a restaurant `{restaurantId}` |
| `DELETE` | `/api/collections/{id}/items/{rid}` | Remove a restaurant |
| `GET` | `/api/profile` | Stats, top 3, taste profile |

## Design system

| Token | Value | Use |
|---|---|---|
| `--bg` | `#080808` | App background |
| `--bg-2` | `#101010` | Secondary surfaces |
| `--card` | `#171717` | Cards |
| `--elev` | `#202020` | Elevated surfaces and buttons |
| `--text` / `--text-2` / `--muted` | `#FFFFFF` / `#A0A0A0` / `#6F6F6F` | Text hierarchy |
| `--accent` | `#D9893D` | Warm amber, used sparingly: scores, primary actions, active nav |

Inter at 400–800 weight. Pill buttons, 18 px card radius, subtle 1 px borders, image-led cards with slow hover zoom, and fade-in page transitions. Respects `prefers-reduced-motion`.

## Seed data

- **City:** Vijayawada. The neighbourhoods are real: Benz Circle, MG Road, Governorpet, Labbipet, Patamata, Moghalrajpuram, Gunadala, Bhavanipuram, One Town, Gandhinagar and Kanuru.
- **Restaurants:** 23 places across all nine cuisines. **The names are fictional**, so no real business is reviewed.
- **People:** a demo user plus six friends with visits, reviews and rankings.

## Built with GSD

This project was planned and tracked with the [GSD](https://github.com/open-gsd/gsd-core) workflow. See `.planning/` for `PROJECT.md`, `REQUIREMENTS.md`, `ROADMAP.md` and `STATE.md`.

## Roadmap

- [x] MVP: discovery, diary, head-to-head rankings, wishlist, collections, social, profile
- [ ] Real accounts (magic-link email) and shareable public profiles
- [ ] User photo uploads
- [ ] Taste-similarity recommendations and friend-overlap scores
- [ ] Multi-city: Hyderabad, Bengaluru, Chennai, Mumbai, Delhi

See [`docs/PRD.md`](docs/PRD.md) for the full product requirements.

## License

MIT
