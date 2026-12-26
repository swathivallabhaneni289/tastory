# Tastory: Product Requirements Document

| | |
|---|---|
| **Product** | Tastory: social restaurant discovery |
| **Version** | MVP v0.1 |
| **Launch market** | Vijayawada, Andhra Pradesh, India |
| **Status** | MVP built with real Vijayawada listings; in validation |
| **Last updated** | 26 December 2026 |

---

## 1. Summary

Tastory is a social restaurant discovery platform. People keep a diary of where they've eaten, rank those places against each other, save places they want to try, and find their next meal through friends whose taste they trust.

It is **not** a delivery app, a booking app, an owner dashboard or a generic listings site. It is about **discovering, experiencing, rating, remembering and sharing** restaurants.

## 2. Problem

1. **Star ratings say little.** Aggregate 4.2★ scores blur together. They don't tell you whether *you* will like a place, or how it compares to places you already love.
2. **Meals are forgotten.** People remember that a place was "good" but forget what they ordered, when they went, or how it compared.
3. **Recommendations are scattered.** The best tips come from friends, but they're lost in WhatsApp threads and Instagram stories.
4. **Tier-2 cities are underserved.** Discovery products focus on metros. Cities like Vijayawada have rich food cultures (Andhra meals, biryani, tiffin, sweets) but little curated, taste-driven discovery.

## 3. Vision

> Turn every meal into a personal, ranked memory, and let friends' taste guide where you eat next.

Tastory should feel personal and social: a beautiful diary you're proud to show and a feed you trust more than any review site.

## 4. Target users

| Persona | Description | Key need |
|---|---|---|
| **The Explorer**: Ananya, 26, product designer | Tries 2–3 new places a week, keeps notes in her phone | A beautiful way to log and rank meals, and a top list she's proud to share |
| **The Loyalist**: Karthik, 31, engineer | Has strong opinions (especially on biryani) and a set of go-to places | To settle "which is best?" debates and give friends trustworthy recommendations |
| **The Planner**: Priya, 29, consultant | Plans weekends and date nights around food | Wishlists and collections for occasions, and to see what friends loved recently |
| **The Newcomer**: a student or professional who just moved to the city | Doesn't know where to start | Curated guides and a friends' feed to find good food quickly |

## 5. Goals and non-goals

### Goals (MVP)
- G1: A user can log a visit and see it placed in a personal ranking within 30 seconds.
- G2: A user can find a restaurant by name, cuisine or neighbourhood in two interactions or fewer.
- G3: A user can see what friends have eaten recently and save places to try.
- G4: The product looks premium on both desktop and mobile.
- G5: Zero infrastructure cost: one binary, no paid services.

### Non-goals
- Food delivery or ordering
- Table reservations or booking
- Restaurant-owner tools or analytics
- Monetisation or ads
- Third-party login, email verification and password reset (later)

## 6. Core concept: head-to-head ranking

Stars are absolute and inflated. Tastory ranks **relatively**:

1. After a meal, the user picks a sentiment: **Loved it**, **It was fine** or **Didn't like it**.
2. Tastory runs a short series of **"Which did you prefer?"** comparisons against restaurants already in that sentiment group. It uses binary insertion, so it asks at most ⌈log₂(n+1)⌉ questions.
3. The restaurant is inserted at the chosen position.
4. A **0–10 score** comes from that position within the sentiment's band:

| Sentiment | Score band |
|---|---|
| Loved it | 10.0 → 6.8 |
| It was fine | 6.7 → 4.0 |
| Didn't like it | 3.9 → 0.5 |

Scores spread out by linear interpolation within the band. Every new visit can move other places' scores. Like taste itself, the ranking changes over time.

## 7. Functional requirements

### 7.0 Accounts (AUTH)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| AUTH-01 | The app opens on sign-up for new visitors | No other page or API data is reachable until signed in (API returns 401) |
| AUTH-02 | Sign up with name, email and password (8+ characters) | Duplicate emails are rejected; the email is case-insensitive |
| AUTH-03 | Log in and log out | Sessions last 30 days; logging out ends the session |
| AUTH-04 | Per-account data | Diary, rankings, wishlist, collections and follows belong to the signed-in member |
| AUTH-05 | Onboarding | After sign-up, a welcome step suggests people to follow (sample profiles, clearly labelled) |
| AUTH-06 | Secure storage | Salted PBKDF2 password hashes; hashed session tokens; failed logins rate-limited |
| AUTH-07 | Landing page for signed-out visitors | Full-screen "which would you pick?" split demonstrates ranking with four dishes (no business ratings), then how it works, features and real dataset counts; **Sign up** and **Log in** always visible |
| AUTH-08 | Usable auth forms | Show/hide password via an eye icon; a back arrow returns to the landing page |

### 7.1 Navigation (NAV)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| NAV-01 | Six primary sections: Home, Discover, My Diary, Wishlist, Social, Profile | Every item routes to a working page; active state is visible |
| NAV-02 | Persistent sidebar on desktop; floating bottom nav on mobile (≤860 px) | Layout switches at the breakpoint with no horizontal scroll |
| NAV-03 | Restaurant detail reachable from every card | Clicking any card opens `#/r/{id}` |

### 7.2 Home (HOME)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| HOME-01 | Personalised greeting and search | Greeting uses the time of day and the user's first name; submitting search opens Discover with the query |
| HOME-02 | Explore Vijayawada | Image-led cards (name, cuisine, area, score and a save button), ordered by member activity, at most two per cuisine |
| HOME-03 | Discover by cuisine | Tiles for Indian, Biryani, Italian, Chinese, Japanese, Korean, Mexican, Cafes, Street Food, Desserts and Fast Food, each with a count. Cuisines with no listings say *None listed yet* |
| HOME-04 | Popular with friends | Most recent friend activity (visits or *wants to try*), one per restaurant |
| HOME-05 | Curated collections | Topic guides such as *Biryani in Vijayawada*, *Tiffin & breakfast*, *Cafés & coffee*, *Sweets & ice cream*, *Street food & chaat* and *Andhra meals*. They group places by type and make no claims about quality |

### 7.2a Adding places (ADD)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| ADD-01 | Members can add a place that isn't listed: name, cuisine, neighbourhood and an optional street or landmark | Reachable from Discover, from the no-results state (pre-filled with the search) and from "Log a meal" |
| ADD-02 | Duplicates are blocked | The same name in the same neighbourhood returns the existing place |
| ADD-03 | Member-added places are labelled | The detail page says "Added by a Tastory member" and that the pin marks the neighbourhood, not the exact spot |
| ADD-04 | Dataset refreshes keep user data | Visits, rankings, saves, collections and added places survive a new bundled dataset |

### 7.3 Discover (DISC)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| DISC-01 | Full-text search across name, cuisine, area, tags and street address | "biryani" returns all biryani spots; "Labbipet" returns places in that neighbourhood |
| DISC-02 | Filters: cuisine and neighbourhood; sort by most saved, highest ranked or name | Filters combine, are kept in the URL, and can be shared |
| DISC-03 | Map view | Light map; ranked places show score pins and unranked places show small dots; your own scored places are highlighted; each popup links to the detail page |

### 7.4 Restaurant detail (REST)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| REST-01 | Hero image, cuisine, area, tags | Visible above the fold |
| REST-02 | Tastory score (the average of member rankings, or "No rankings yet"), your score, and how many friends have been or saved it | Shown as three stat blocks |
| REST-03 | About, address, hours, phone, website, directions, a mini-map and a link to the OpenStreetMap listing | Shown when the listing has the data; otherwise "Not listed" |
| REST-04 | Reviews from all visits, newest first | Each shows sentiment, score, dishes and notes |
| REST-05 | Actions: log a visit, save, add to a collection | All persist |

### 7.5 Diary and rankings (DIARY / RANK)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| DIARY-01 | Log a visit: sentiment, date, dishes and notes | Date can't be in the future; notes are capped at 2,000 characters |
| RANK-01 | Pairwise comparison flow | Asks at most ⌈log₂(n+1)⌉ questions; "Too close to call" places the restaurant right after the compared one |
| RANK-02 | Rankings view grouped by sentiment, with rank number and score | Shows the updated order immediately after logging |
| DIARY-02 | Timeline grouped by month | Visits can be deleted; deleting the last visit to a place removes it from the rankings |
| DIARY-03 | A visited restaurant leaves the wishlist | Done automatically when a visit is logged |

### 7.6 Wishlist and collections (WISH / COLL)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| WISH-01 | Save and unsave from any card or detail page | The bookmark state updates everywhere straight away |
| COLL-01 | Create collections (title up to 80 characters, optional description) | Appears under "Your collections" |
| COLL-02 | Add a restaurant to a collection from its detail page, or remove it | Works for your own collections only; curated ones are read-only |
| COLL-03 | Collection page with grid and map views | Both views work |

### 7.7 Social (SOC)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| SOC-01 | Activity feed of followed users | Each entry shows who, what, sentiment, score, review, dishes and an image |
| SOC-02 | Follow and unfollow | The change persists and updates the feed and Home |
| SOC-03 | Friend profile | Their top 3, taste profile and recent visits |

### 7.8 Profile (PROF)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| PROF-01 | Stats: visits, ranked, saved, following and followers | Reflect current data |
| PROF-02 | Top 3 podium | First three restaurants in the ranking |
| PROF-03 | Taste profile | Cuisine and neighbourhood breakdown bars, with a one-line taste summary |

### 7.9 Persistence (DATA)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| DATA-01 | All user actions persist across restarts | Changes are written to the data file through an atomic temp-file rename |
| DATA-02 | Runs in Docker | `docker compose up -d` starts the app; accounts, visits and photos live in a named volume, not the project folder; port bound to `127.0.0.1` |

### 7.10 Member photos (PHOTO)
| ID | Requirement | Acceptance criteria |
|---|---|---|
| PHOTO-01 | Add photos when logging a meal or from a restaurant page | Up to 4 per visit; JPEG/PNG (HEIC converted in the browser where supported) |
| PHOTO-02 | Only real photos of a place | A place's newest member photo is its cover on cards, lists and its page; places without one show a plain tile with an icon for the venue type, never a stock photo |
| PHOTO-03 | Safe storage | Server re-encodes every upload (strips EXIF/GPS), rejects non-images and oversized files, uses random filenames, serves only to signed-in members, limits 30 uploads/hour |
| PHOTO-04 | Owners control their photos | Members delete their own photos; deleting a visit deletes its photos |

## 8. Non-functional requirements

| Area | Requirement |
|---|---|
| Performance | API responses under 5 ms locally; first paint under 1 s on broadband |
| Cost | $0: no paid APIs, keys or hosting |
| Portability | One static Go binary with embedded assets; no CGO and no database server; ships as a distroless, non-root Docker image |
| Accessibility | Semantic landmarks, labelled controls, visible focus rings, respects `prefers-reduced-motion` |
| Security | All user text is HTML-escaped on render; input lengths are validated server-side; mutations are limited to the current user's own data |
| Responsiveness | Designed for 360 px to 1600 px wide |

## 9. Design principles

- **Cinematic and editorial.** Photography leads; the interface frames it.
- **Light and monochrome.** A neutral off-white background `#F7F7F7`, white cards, hairline borders `#E5E5E5` and soft shadows. Text is `#111111`, `#555555` and `#8A8A8A`.
- **Black as the accent.** Primary actions, scores and the active state use black `#111111`. The only colour comes from photography.
- **Inter** type: bold, tight headings with quiet metadata.
- **Pill buttons, rounded cards, subtle borders,** and gentle hover zoom and page fade-ins.
- **No** heavy gradients, cartoon illustrations, emoji-heavy UI or delivery-app look.
- **Honest data.** Real listings never carry invented scores; places show only photos members took there.

## 10. Success metrics

| Metric | Definition | MVP target |
|---|---|---|
| Activation | % of new users who log 3 or more visits in week 1 | 40% |
| Ranking depth | Median ranked restaurants per active user at day 30 | 12 |
| Social graph | Median follows per active user | 5 |
| Save-to-visit | % of saved restaurants later logged as visits | 20% |
| Retention | Week-4 retention | 25% |
| Qualitative | "Tastory knows my taste" (survey, 1–5) | ≥ 4.0 |

## 11. Roadmap

| Phase | Scope |
|---|---|
| **MVP (now)** | Everything in §7: accounts, landing page, member photos, Docker; Vijayawada only |
| **v0.2** | Email verification and password reset, shareable public profiles, photo moderation/reporting |
| **v0.3** | Taste-based recommendations ("people with your top 10 also loved…"), friend-overlap scores |
| **v0.4** | Multi-city: Hyderabad, Bengaluru, Chennai, Mumbai, Delhi; city switcher |
| **v1.0** | Native mobile apps, notifications, lists you can follow, year-in-food recap |

## 12. Risks and open questions

| Risk | Mitigation |
|---|---|
| Cold start: an empty diary feels lifeless | Curated collections and a friends' feed give value from day one |
| Comparison fatigue | Binary insertion keeps questions logarithmic; "Too close to call" exits early |
| Data quality for restaurants | Listings come from OpenStreetMap, cleaned by `cmd/osmimport`. Corrections go upstream to OpenStreetMap, and user-submitted places come later, with moderation |
| Image licensing | MVP uses Unsplash images under the Unsplash License, labelled as illustrative; move to user and venue photos later |

**Open questions:** Should scores be public by default? Should friends' scores be weighted by taste similarity? How do we handle chains with many branches?

## 13. Assumptions

- **Restaurant listings are real.** There are 432 Vijayawada places from OpenStreetMap, including every chain branch, bakeries, sweet shops and bars (© OpenStreetMap contributors, ODbL), each with a name, location, cuisine and nearest neighbourhood.
- **No invented opinions.** The seed contains no ratings, reviews or rankings of real businesses. Scores appear only after members log visits.
- **Real accounts, labelled sample people.** People sign up for their own accounts. Seven built-in sample profiles, including `Ananya Rao`, exist so the social features have someone to follow. All are tagged *Sample* in the UI, and friends' seeded activity is limited to places they want to try.
- **Descriptions and neighbourhoods are derived only from OpenStreetMap.** Cuisines the app infers from a name are flagged on the page. Places show only member photos; otherwise an icon tile for the venue type.
- **Coverage follows OpenStreetMap.** Some cuisines (Japanese, Korean, Mexican) have no Vijayawada listings yet.
