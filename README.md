<div align="center">

# tastory

**Rank, remember and share where you eat.**

A social restaurant discovery app. Log your meals, rank places head-to-head, keep a wishlist, build collections and see where your friends are eating. Launching in **Vijayawada** with **432 real places** from OpenStreetMap, and members can add any place that's missing.

![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)
![Dependencies](https://img.shields.io/badge/dependencies-0-success)
![Cost](https://img.shields.io/badge/running%20cost-%240-111111)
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
| ✨ **Landing page** | Signed-out visitors see a home page that opens on a full-screen "which would you pick?" split (rank four dishes head to head), then how it works, features and real counts from the dataset, with **Sign up** and **Log in** |
| 🔐 **Accounts** | Sign up and log in with email and password. Each person's diary, rankings, wishlist, collections and follows are their own. New members pick people to follow on a welcome screen |
| 📸 **Member photos** | Add photos when you log a meal or from a restaurant's page. A place's newest member photo becomes its cover everywhere. Photos are resized in the browser and re-encoded on the server, which strips location metadata. You can delete your own |
| 🏠 **Home** | Personalised greeting and search, *Explore Vijayawada*, cuisine tiles, *Popular with friends* and curated collections |
| ➕ **Add a place** | Can't find a restaurant? Add it in seconds (name, cuisine, neighbourhood) and log your visit straight away |
| 📍 **Google Maps links** | Every place links to Google Maps for reviews, photos and directions; searches with no results can jump to Google Maps |
| 🧭 **Discover** | Search by name, cuisine, neighbourhood or street. Filter by cuisine and area, and sort by most saved, highest ranked or name. Switch between a **grid** and a **map** |
| 📖 **My Diary** | Log visits (sentiment, date, dishes, notes). See your **rankings** grouped by sentiment and a **timeline** by month |
| ⚖️ **Head-to-head ranking** | Binary-insertion comparisons, at most ⌈log₂(n+1)⌉ questions, give a 0–10 score inside a sentiment band |
| 🔖 **Wishlist** | Save from any card. Visited places drop off automatically |
| 🗂️ **Collections** | Make your own lists and browse guides such as *Biryani in Vijayawada*, *Tiffin & breakfast*, *Cafés & coffee*, *Sweets & ice cream*, *Street food & chaat* and *Andhra meals* |
| 👥 **Social** | Friends' activity feed (visits and places they want to try), follow and unfollow, and friend profiles |
| 👤 **Profile** | Stats, a top-3 podium, and a taste profile (cuisine and neighbourhood breakdown) |
| 💾 **Persistence** | Every action is saved to a local JSON file and survives restarts |
| 📱 **Responsive** | Sidebar on desktop, floating bottom nav on mobile |

## Quick start

### With Docker (recommended)

Everything (the app, accounts, visits and uploaded photos) runs in a container and a Docker volume. Nothing is written to your project folder.

```bash
git clone https://github.com/swathivallabhaneni289/tastory.git
cd tastory
docker compose up -d --build
```

Open **http://localhost:8080**. The port is bound to `127.0.0.1`, so only your computer can reach it.

```bash
docker compose logs -f          # watch the server log
docker compose down             # stop (data is kept in the volume)
docker compose down -v          # stop and delete all data, including photos
```

### Without Docker

Requires **Go 1.24+** (it uses `net/http` routing patterns and the standard-library `crypto/pbkdf2`).

```bash
git clone https://github.com/swathivallabhaneni289/tastory.git
cd tastory
go run .
```

Open **http://localhost:8080**. The landing page has **Sign up** and **Log in**. You need a name, an email and a password of at least 8 characters. No email verification, no third-party login.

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

## Where the data comes from

- **Listings are real.** All 432 places come from [OpenStreetMap](https://www.openstreetmap.org/), the free, community-edited map. Each one has its real name, location, neighbourhood and, where mapped, its address, opening hours, phone and website, plus a link back to its OpenStreetMap entry.
- **Scores are earned, not invented.** Tastory doesn't make up ratings or reviews for real businesses. A place's *Tastory score* is the average of members' head-to-head rankings, so a new install starts with every place marked *Not ranked*.
- **Sample people are labelled.** You sign up as yourself. The seven built-in people you can follow are sample profiles, and the app tags them *Sample*. Friends' seeded activity is limited to places they *want to try*, never reviews or scores.
- **Only real photos.** A place shows photos members took there, nothing else. Until someone uploads one, it gets a plain black-and-white tile with an icon for its type of venue (ice-cream cone, coffee cup, biryani pot…), never a stock photo of food it may not serve.
- **Descriptions state only listed facts.** For example, "Quick-service spot in Kanuru, Vijayawada. OpenStreetMap lists its cuisine as chicken." When OpenStreetMap gives no cuisine, Tastory groups the place by its name or venue type and says so on the page.
- **Neighbourhoods come from OpenStreetMap too.** Each place is assigned to the nearest major neighbourhood, using OpenStreetMap's own neighbourhood points.
- **Coverage follows the map.** Cuisines with no Vijayawada listings yet (Japanese, Korean, Mexican) show *None listed yet*.

- **Coverage.** Every branch of a chain is listed separately (Domino's has six). Bakeries, sweet shops, bars and food courts are included, and the city's suburbs (Poranki, Gollapudi, Ramavarappadu and others) are covered. OpenStreetMap still misses places, so members can **add a missing place** in the app. Member-added places say so, and their pin sits at the neighbourhood centre.
- **Your data survives refreshes.** Places have permanent IDs taken from OpenStreetMap. When the bundled dataset changes, the server swaps it in and keeps your visits, rankings, saves, collections and added places.

To refresh the dataset (free, no API key):

```bash
curl -s --data-urlencode 'data=[out:json][timeout:90];(nwr["amenity"~"^(restaurant|cafe|fast_food|ice_cream|food_court|bar|pub|biergarten)$"]["name"](16.44,80.55,16.60,80.76);nwr["shop"~"^(bakery|confectionery|pastry|sweets)$"]["name"](16.44,80.55,16.60,80.76););out center tags;' \
  https://overpass-api.de/api/interpreter -o vja.json
curl -s --data-urlencode 'data=[out:json][timeout:60];(node["place"~"^(suburb|neighbourhood|quarter|village)$"]["name"](16.44,80.55,16.60,80.76););out;' \
  https://overpass-api.de/api/interpreter -o places.json
go run ./cmd/osmimport vja.json places.json > seed/vijayawada.json
```

The importer drops generic names, duplicate pins of the same place, juice, milk and meat stalls, and anything south of the Krishna (Tadepalli, Mangalagiri). It assigns each place a cuisine and its nearest neighbourhood. Then bump `currentSeedVersion` in `seed.go`.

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
- **Data:** [OpenStreetMap](https://www.openstreetmap.org/copyright) listings via the free Overpass API, bundled as `seed/vijayawada.json`.
- **Maps:** [Leaflet](https://leafletjs.com/) with © OpenStreetMap contributors and CARTO light tiles. No API key.
- **Fonts and images:** Inter from Google Fonts; photography from [Unsplash](https://unsplash.com/license).

### Project layout

```
.
├── main.go          # entrypoint, flags, embedded static server
├── api.go           # HTTP routes + handlers + view models
├── auth.go          # sign-up, login, sessions, password hashing
├── photos.go        # photo upload, re-encoding, serving, deletion
├── Dockerfile       # static build → distroless, non-root
├── docker-compose.yml # app + named volume for data and photos
├── store.go         # data model, JSON persistence, ranking logic
├── seed.go          # loads the dataset, demo people, collections
├── seed/vijayawada.json   # 432 real places from OpenStreetMap (ODbL)
├── cmd/osmimport/   # turns an Overpass export into the seed file
├── store_test.go    # ranking, persistence, migration tests
├── api_test.go      # end-to-end API flows + "no invented data" check
├── web/
│   ├── index.html   # app shell
│   ├── app.css      # design system + components
│   └── app.js       # router, views, modals, ranking flow
├── docs/PRD.md      # product requirements document
└── .planning/       # GSD planning artifacts (project, requirements, roadmap, state)
```

## API

All endpoints return JSON. Everything except the auth endpoints needs a signed-in session (otherwise `401`).

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/public/stats` | Place count, neighbourhoods and cuisines for the landing page (no user data) |
| `POST` | `/api/auth/signup` | Create an account `{name, email, password}` and start a session |
| `POST` | `/api/auth/login` | Log in `{email, password}` |
| `POST` | `/api/auth/logout` | End the session |

Signed-in endpoints:

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/me` | Current user |
| `GET` | `/api/home` | Trending, friends' picks, cuisine tiles, curated collections |
| `GET` | `/api/restaurants?q=&cuisine=&area=&sort=` | Search and filter (`sort`: blank for most saved, `score`, `name`) |
| `POST` | `/api/restaurants` | Add a missing place `{name, cuisine, area, address}` (409 if it's already listed) |
| `GET` | `/api/restaurants/{id}` | Detail, reviews, similar places, your collections |
| `POST` / `DELETE` | `/api/restaurants/{id}/save` | Save or unsave |
| `GET` | `/api/wishlist` | Saved restaurants |
| `GET` | `/api/diary` | Your visits, newest first |
| `GET` | `/api/rankings` | Ranked list and sentiment groups |
| `POST` | `/api/visits` | Log a visit `{restaurantId, sentiment, position, date, dishes[], review}` |
| `DELETE` | `/api/visits/{id}` | Delete a visit |
| `POST` | `/api/restaurants/{id}/photos` | Upload a photo (multipart field `photo`, optional `visitId`) |
| `DELETE` | `/api/photos/{id}` | Delete one of your photos |
| `GET` | `/uploads/{file}` | A member photo (signed-in members only) |
| `GET` | `/api/feed` | Activity from people you follow (visits and wants-to-try) |
| `GET` | `/api/users` · `/api/users/{id}` | People, and a person's profile |
| `POST` / `DELETE` | `/api/users/{id}/follow` | Follow or unfollow |
| `GET` / `POST` | `/api/collections` | List or create collections |
| `GET` | `/api/collections/{id}` | Collection detail |
| `POST` | `/api/collections/{id}/items` | Add a restaurant `{restaurantId}` |
| `DELETE` | `/api/collections/{id}/items/{rid}` | Remove a restaurant |
| `GET` | `/api/profile` | Stats, top 3, taste profile |

## Design system

A clean, light, black-and-white editorial theme. The only colour comes from photography.

| Token | Value | Use |
|---|---|---|
| `--bg` | `#F7F7F7` | App background |
| `--bg-2` | `#F0F0F0` | Secondary surfaces |
| `--card` | `#FFFFFF` | Cards |
| `--elev` | `#EFEFEF` | Buttons and chips |
| `--text` / `--text-2` / `--muted` | `#111111` / `#555555` / `#8A8A8A` | Text hierarchy |
| `--accent` | `#111111` | Black: scores, primary actions, active nav |

Inter at 400–800 weight. Pill buttons, 18 px card radius, hairline borders and soft shadows, image-led cards with slow hover zoom, and fade-in page transitions. Respects `prefers-reduced-motion`.


## Security notes

- **Passwords:** hashed with PBKDF2-SHA256 (600,000 iterations, a random salt per user), using only the standard library.
- **Accounts:** emails and password hashes are stored apart from the public profile, so the API never returns them.
- **Sessions:** a random 256-bit token in an `HttpOnly`, `SameSite=Lax` cookie, valid for 30 days. Only a SHA-256 hash of each token is stored.
- **Login protection:** failed logins are rate-limited per email, and unknown emails take as long to check as real ones, so response timing doesn't reveal which accounts exist.
- **Photos:** only JPEG and PNG up to 10 MB and 4096 px are accepted. Every upload is decoded and re-encoded as a new JPEG, so hidden metadata (including GPS location) is dropped and nothing but a real image is stored. Files get random names, are served only to signed-in members with `nosniff`, and uploads are limited to 30 an hour per member.
- **Not production-ready yet:** there's no email verification or password reset, and data lives in a JSON file (in a Docker volume when run with Docker).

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

Code: MIT. Restaurant data in `seed/vijayawada.json`: © OpenStreetMap contributors, available under the [Open Database License](https://opendatacommons.org/licenses/odbl/).
