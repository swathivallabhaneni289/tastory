/* Tastory: single-page frontend. No framework, no build step. */
(() => {
  "use strict";

  // ---------- Utilities ----------
  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => [...root.querySelectorAll(sel)];
  const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  const fmt1 = (n) => (Math.round(n * 10) / 10).toFixed(1);
  const initials = (name) => name.split(" ").map((p) => p[0]).slice(0, 2).join("").toUpperCase();
  const firstName = (name) => name.split(" ")[0];
  // Google Maps search URL: free, no API key (https://developers.google.com/maps/documentation/urls).
  const gmaps = (q) => "https://www.google.com/maps/search/?api=1&query=" + encodeURIComponent(q);

  async function api(path, opts = {}) {
    const res = await fetch("/api" + path, {
      method: opts.method || "GET",
      headers: opts.body ? { "Content-Type": "application/json" } : {},
      body: opts.body ? JSON.stringify(opts.body) : undefined,
    });
    if (res.status === 204) return null;
    const data = await res.json().catch(() => ({}));
    if (res.status === 401 && !path.startsWith("/auth/")) {
      state.me = null;
      location.hash = "#/login";
      renderPublic();
      throw new Error("Please sign in to continue.");
    }
    if (!res.ok) throw Object.assign(new Error(data.error || `Request failed (${res.status})`), { status: res.status, data });
    return data;
  }

  function toast(msg) {
    const t = $("#toast");
    t.textContent = msg;
    t.classList.add("show");
    clearTimeout(toast._t);
    toast._t = setTimeout(() => t.classList.remove("show"), 2400);
  }

  const localDate = (ymd) => new Date(ymd + "T00:00");

  function relTime(iso) {
    const d = new Date(iso);
    const days = Math.floor((Date.now() - d.getTime()) / 86400000);
    if (days <= 0) return "today";
    if (days === 1) return "yesterday";
    if (days < 7) return `${days}d ago`;
    if (days < 30) return `${Math.floor(days / 7)}w ago`;
    return d.toLocaleDateString("en-IN", { day: "numeric", month: "short" });
  }

  const sentLabel = { loved: "Loved it", fine: "It was fine", disliked: "Didn't like it", want: "Wants to try" };
  const sentVerb = { loved: "loved", fine: "thought was fine", disliked: "didn't love", want: "wants to try" };
  const kindLabel = {
    restaurant: "Restaurant", cafe: "Café", fast_food: "Quick service", ice_cream: "Ice cream parlour",
    bakery: "Bakery", pastry: "Pastry shop", confectionery: "Sweet shop", sweets: "Sweet shop",
    bar: "Bar", pub: "Pub", biergarten: "Beer garden", food_court: "Food court",
  };

  // ---------- Icons ----------
  const I = {
    home: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10.5 12 3l9 7.5V20a1 1 0 0 1-1 1h-5v-6h-6v6H4a1 1 0 0 1-1-1z"/></svg>',
    compass: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="m15.5 8.5-2 5-5 2 2-5z"/></svg>',
    book: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 4.5A1.5 1.5 0 0 1 5.5 3H20v16H5.5A1.5 1.5 0 0 0 4 20.5z"/><path d="M4 20.5A1.5 1.5 0 0 0 5.5 22H20"/><path d="M9 8h7M9 12h5"/></svg>',
    bookmark: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3h12v18l-6-4.5L6 21z"/></svg>',
    users: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="9" cy="8" r="3.5"/><path d="M2.5 20c.8-3.5 3.4-5.5 6.5-5.5s5.7 2 6.5 5.5"/><path d="M16 4.6a3.5 3.5 0 0 1 0 6.8M18 14.8c1.8.7 3 2.5 3.5 5.2"/></svg>',
    user: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="4"/><path d="M4 21c1-4 4.2-6 8-6s7 2 8 6"/></svg>',
    search: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/></svg>',
    star: '<svg viewBox="0 0 24 24"><path d="m12 2.8 2.9 5.9 6.5.9-4.7 4.6 1.1 6.5L12 17.6l-5.8 3.1 1.1-6.5L2.6 9.6l6.5-.9z"/></svg>',
    plus: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>',
    eye: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/></svg>',
    eyeOff: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.6 5.1A10.8 10.8 0 0 1 12 5c6.4 0 10 7 10 7a17.6 17.6 0 0 1-3.2 4.1M6.6 6.6A17.4 17.4 0 0 0 2 12s3.6 7 10 7a9.7 9.7 0 0 0 5.4-1.6"/><path d="M9.9 9.9a3 3 0 0 0 4.2 4.2"/><path d="M3 3l18 18"/></svg>',
    camera: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8h3l2-3h6l2 3h3a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V9a1 1 0 0 1 1-1z"/><circle cx="12" cy="13.5" r="3.5"/></svg>',
    back: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 5l-7 7 7 7"/></svg>',
    close: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18"/></svg>',
    trash: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13"/></svg>',
    pin: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 21s-7-6.2-7-11.5A7 7 0 0 1 19 9.5C19 14.8 12 21 12 21z"/><circle cx="12" cy="9.5" r="2.5"/></svg>',
    list: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"/></svg>',
    check: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 5 5 9-10"/></svg>',
  };

  const NAV = [
    { href: "#/", label: "Home", icon: I.home, match: (p) => p === "" },
    { href: "#/discover", label: "Discover", icon: I.compass, match: (p) => p.startsWith("discover") || p.startsWith("r/") },
    { href: "#/diary", label: "My Diary", short: "Diary", icon: I.book, match: (p) => p.startsWith("diary") },
    { href: "#/wishlist", label: "Wishlist", short: "Saved", icon: I.bookmark, match: (p) => p.startsWith("wishlist") || p.startsWith("c/") },
    { href: "#/social", label: "Social", icon: I.users, match: (p) => p.startsWith("social") || p.startsWith("u/") },
    { href: "#/profile", label: "Profile", icon: I.user, match: (p) => p.startsWith("profile") },
  ];

  // ---------- Shared components ----------
  const imgTag = (src, alt = "", cls = "") =>
    `<img src="${esc(src)}" alt="${esc(alt)}" class="${cls}" loading="lazy" onerror="this.onerror=null;this.removeAttribute('src');this.classList.add('img-fallback')">`;

  // Monochrome avatars: a grey shade per person, keeps the palette black and white.
  const SHADES = ["#111111", "#3a3a3a", "#5a5a5a", "#262626", "#4a4a4a", "#707070", "#1c1c1c"];
  const shade = (id) => SHADES[[...String(id)].reduce((a, c) => a + c.charCodeAt(0), 0) % SHADES.length];
  const sampleTag = (u) => (u && u.sample && u.id !== state.me?.id ? ` <span class="tag-sample" title="Built-in demo profile, not a real person">Sample</span>` : "");
  const avatar = (u, size = "") =>
    `<span class="avatar ${size}" style="background:${shade(u.id)}" aria-hidden="true">${esc(initials(u.name))}</span>`;

  // Places only ever show photos members took there. Until someone uploads one,
  // a place gets a plain black-and-white tile with an icon for its type of venue,
  // never a stock photo of food it may not serve.
  const VENUE_ICONS = {
    icecream: "M7.5 10a4.5 4.5 0 0 1 9 0M6.5 10h11M8 10l4 11 4-11",
    coffee: "M4 9h12v4.5A5.5 5.5 0 0 1 10.5 19h-1A5.5 5.5 0 0 1 4 13.5zM16 11h1.5a2.5 2.5 0 0 1 0 5H16M8 3.5V6M12 3.5V6M3 21h14",
    cake: "M4 21h16M5 21v-8h14v8M5 16.5c2.3 1.3 4.7 1.3 7 0s4.7-1.3 7 0M12 13V9.5M12 7a1.2 1.2 0 0 0 1.2-1.2C13.2 4.6 12 3 12 3s-1.2 1.6-1.2 2.8A1.2 1.2 0 0 0 12 7z",
    sweets: "M8 12a4 4 0 1 0 8 0 4 4 0 1 0-8 0M8 12 3.5 9v6zM16 12l4.5-3v6z",
    pot: "M4 10h16M5.5 10v5a5 5 0 0 0 5 5h3a5 5 0 0 0 5-5v-5M9 10V8.5a3 3 0 0 1 6 0V10M12 3v2.5",
    bowl: "M3 12h18a9 9 0 0 1-18 0zM8 8.5c0-1.2 1-1.6 1-2.8M12 8.5c0-1.2 1-1.6 1-2.8M16 8.5c0-1.2 1-1.6 1-2.8",
    noodles: "M3 13h18a9 9 0 0 1-18 0zM15 3l-4 10M20 4.5 13.5 13",
    pizza: "M12 21 3.5 6.5a15 15 0 0 1 17 0zM9 10a1 1 0 1 0 2 0 1 1 0 1 0-2 0M13 13.5a1 1 0 1 0 2 0 1 1 0 1 0-2 0",
    taco: "M3 18a9 9 0 0 1 18 0zM7 13c1-1 2 0 3-1s2 0 3-1 2 0 3-1",
    burger: "M4 10a8 6 0 0 1 16 0zM3 13.5h18M5 17h14a3 3 0 0 1-3 3H8a3 3 0 0 1-3-3z",
    samosa: "M12 4 3 19h18zM8.5 14.5h7",
    glass: "M5 4h14l-7 8zM12 12v8M8 20h8",
    plate: "M7 3v8M5 3v5a2 2 0 0 0 4 0V3M7 11v10M17 3c-2 0-3 2-3 6s1 4 3 4v8",
  };
  const venueType = (r) => {
    const t = (r.tags || []).join(" ");
    if (r.kind === "ice_cream" || /Ice cream/.test(t)) return "icecream";
    if (/Bakery/.test(t)) return "cake";
    if (/Sweet shop/.test(t)) return "sweets";
    if (/Pizza/.test(t)) return "pizza";
    return { Desserts: "cake", Cafes: "coffee", Biryani: "pot", Indian: "bowl", Chinese: "noodles", Japanese: "noodles", Korean: "noodles", Italian: "pizza", Mexican: "taco", "Fast Food": "burger", "Street Food": "samosa", Bars: "glass" }[r.cuisine] || "plate";
  };
  const TILE_SHADES = [["#111111", "#ffffff"], ["#ececec", "#111111"], ["#2a2a2a", "#ffffff"], ["#f5f5f5", "#111111"]];
  const hashOf = (s) => [...String(s)].reduce((a, c) => (a * 31 + c.charCodeAt(0)) >>> 0, 7);
  function tileSrc(type, seed) {
    const [bg, fg] = TILE_SHADES[hashOf(seed) % TILE_SHADES.length];
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><rect width="400" height="300" fill="${bg}"/><g transform="translate(168.8 118.8) scale(2.6)" fill="none" stroke="${fg}" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round"><path d="${VENUE_ICONS[type] || VENUE_ICONS.plate}"/></g></svg>`;
    return "data:image/svg+xml;charset=utf-8," + encodeURIComponent(svg);
  }
  const cover = (r) => r.memberPhoto || tileSrc(venueType(r), r.id);
  const hasPhoto = (r) => !!r.memberPhoto;
  // The most specific label we have: "Ice cream" or "Bakery" beats "Desserts".
  const label = (r) => (r.tags && r.tags[0]) || r.cuisine;

  // Shrink and re-encode in the browser (also handles iPhone HEIC in Safari and
  // drops location metadata), then upload. The server re-encodes again.
  async function prepPhoto(file) {
    let bmp;
    try { bmp = await createImageBitmap(file, { imageOrientation: "from-image" }); }
    catch { throw new Error("That photo format isn't supported. Try a JPEG or PNG."); }
    const scale = Math.min(1, 1600 / Math.max(bmp.width, bmp.height));
    const c = document.createElement("canvas");
    c.width = Math.round(bmp.width * scale);
    c.height = Math.round(bmp.height * scale);
    c.getContext("2d").drawImage(bmp, 0, 0, c.width, c.height);
    return new Promise((res, rej) => c.toBlob((b) => (b ? res(b) : rej(new Error("Couldn't process that photo."))), "image/jpeg", 0.85));
  }
  async function uploadPhoto(restaurantId, file, visitId) {
    const fd = new FormData();
    fd.append("photo", await prepPhoto(file), "photo.jpg");
    if (visitId) fd.append("visitId", visitId);
    const res = await fetch(`/api/restaurants/${restaurantId}/photos`, { method: "POST", body: fd });
    const data = await res.json().catch(() => ({}));
    if (res.status === 401) { location.hash = "#/login"; throw new Error("Please sign in to continue."); }
    if (!res.ok) throw new Error(data.error || "Upload failed");
    return data;
  }
  const photoStrip = (urls) => urls?.length
    ? `<div class="photo-strip">${urls.slice(0, 4).map((u) => `<span class="ps-item">${imgTag(u, "Member photo")}</span>`).join("")}</div>` : "";

  function restaurantCard(r, opts = {}) {
    const scoreBadge = r.myScore != null
      ? `<span class="score mine" title="Your score">${fmt1(r.myScore)}</span>`
      : r.communityScore != null
        ? `<span class="score" title="Average of ${r.communityCount} member ranking${r.communityCount > 1 ? "s" : ""}">${I.star}${fmt1(r.communityScore)}</span>`
        : `<span class="score new" title="No one has ranked this yet">Not ranked</span>`;
    return `
      <a class="rcard ${opts.landscape ? "landscape" : ""}" href="#/r/${r.id}">
        <div class="rcard-media">
          ${imgTag(cover(r), hasPhoto(r) ? "Member photo of " + r.name : "")}
          <div class="rcard-top">
            ${opts.rank ? `<span class="medal">${opts.rank}</span>` : scoreBadge}
            <button class="icon-btn ${r.saved ? "on" : ""}" data-save="${r.id}" aria-label="${r.saved ? "Remove from wishlist" : "Save to wishlist"}" aria-pressed="${r.saved}">${I.bookmark}</button>
          </div>
        </div>
        <div class="rcard-info">
          <h3>${esc(r.name)}</h3>
          <div class="meta">${esc(label(r))}<span class="dot"></span>${esc(r.area)}</div>
        </div>
        ${opts.remove ? `<button class="btn btn-sm btn-ghost" style="margin-top:10px" data-remove-item="${r.id}">${I.trash} Remove</button>` : ""}
        ${opts.friends && r.friendCount ? `<div class="friends-note">${I.users.replace("<svg", '<svg width="15" height="15"')} ${r.friendCount} friend${r.friendCount > 1 ? "s" : ""} been or saved</div>` : ""}
      </a>`;
  }

  function collectionCard(c) {
    const covers = c.covers.length ? c.covers.map(cover) : [tileSrc("plate", c.id)];
    return `
      <a class="coll" href="#/c/${c.id}">
        <div class="coll-covers n${covers.length}">${covers.map((src) => imgTag(src, "")).join("")}</div>
        <div class="coll-body">
          <div class="h3">${esc(c.title)}</div>
          <p>${c.restaurantIds.length} place${c.restaurantIds.length === 1 ? "" : "s"}${c.description ? " · " + esc(c.description) : ""}</p>
        </div>
      </a>`;
  }

  const empty = (icon, title, body, cta = "") =>
    `<div class="empty">${icon}<h3>${esc(title)}</h3><p>${esc(body)}</p>${cta}</div>`;

  const skeleton = (n = 6, h = 340) =>
    `<div class="skel" style="height:44px;width:40%;margin-bottom:28px"></div><div class="grid">${Array.from({ length: n }, () => `<div class="skel" style="height:${h}px"></div>`).join("")}</div>`;

  // ---------- State ----------
  const state = { me: null };
  let activeMap = null;

  // ---------- Router ----------
  const routes = [
    [/^$/, viewHome],
    [/^discover$/, viewDiscover],
    [/^diary$/, viewDiary],
    [/^wishlist$/, viewWishlist],
    [/^social$/, viewSocial],
    [/^profile$/, viewProfile],
    [/^r\/([\w-]+)$/, viewRestaurant],
    [/^c\/([\w-]+)$/, viewCollection],
    [/^u\/([\w-]+)$/, viewUser],
    [/^welcome$/, viewWelcome],
  ];

  function parseHash() {
    const raw = location.hash.replace(/^#\/?/, "");
    const [path, qs] = raw.split("?");
    return { path: path.replace(/\/$/, ""), params: new URLSearchParams(qs || "") };
  }

  let renderSeq = 0;
  async function render() {
    if (!state.me) return renderPublic();
    const seq = ++renderSeq;
    const { path, params } = parseHash();
    if (activeMap) { activeMap.remove(); activeMap = null; }
    renderNav(path);
    const view = $("#view");
    if (path === "login" || path === "signup") { location.hash = "#/"; return; }
    const match = routes.find(([re]) => re.test(path));
    if (!match) { view.innerHTML = empty(I.compass, "Page not found", "That page doesn't exist.", `<a class="btn" href="#/">Go home</a>`); return; }
    const args = path.match(match[0]).slice(1);
    view.innerHTML = skeleton();
    try {
      await match[1](view, params, ...args);
      if (seq !== renderSeq) return; // a newer navigation took over
      view.insertAdjacentHTML("beforeend", `<footer class="site-foot"><span>Restaurant listings © <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap contributors</a> (ODbL). Restaurant photos are taken by members. Other people shown are sample profiles.</span><span>Tastory · Vijayawada</span></footer>`);
    } catch (err) {
      if (seq !== renderSeq || !state.me) return;
      console.error(err);
      view.innerHTML = empty(I.close, "Something went wrong", err.message, `<button class="btn" onclick="location.reload()">Retry</button>`);
    }
    // Restart entry animation.
    view.style.animation = "none"; void view.offsetWidth; view.style.animation = "";
  }

  function renderNav(path) {
    $("#nav").innerHTML = NAV.map((n) => `<a href="${n.href}" class="${n.match(path) ? "active" : ""}">${n.icon}<span>${n.label}</span></a>`).join("");
    $("#bottom-nav").innerHTML = NAV.map((n) => `<a href="${n.href}" class="${n.match(path) ? "active" : ""}" aria-label="${n.label}">${n.icon}<span>${n.short || n.label}</span></a>`).join("");
  }

  function go(hash) {
    if (location.hash === hash) render(); else location.hash = hash;
  }

  // ---------- Views ----------
  async function viewHome(el) {
    const home = await api("/home");
    const hour = new Date().getHours();
    const greet = hour < 12 ? "Good morning" : hour < 17 ? "Good afternoon" : "Good evening";
    el.innerHTML = `
      <section class="hero">
        ${imgTag("https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?auto=format&fit=crop&w=1800&q=80", "", "hero-img")}
        <div class="hero-body">
          <div class="eyebrow">Vijayawada · ${hour < 12 ? "This morning" : hour < 17 ? "This afternoon" : "This evening"}</div>
          <h1 class="h1">${greet}, ${esc(firstName(state.me.name))}.</h1>
          <p>Remember every meal, rank the places you love and find your next favourite through people whose taste you trust.</p>
          <form class="search" id="home-search" role="search">
            ${I.search}
            <input name="q" placeholder="Search biryani, tiffin, Benz Circle…" aria-label="Search restaurants" autocomplete="off">
            <button class="btn btn-accent btn-sm" type="submit">Search</button>
          </form>
        </div>
      </section>

      <section class="section">
        <div class="section-head"><div><h2 class="h2">Explore Vijayawada</h2><p>Places across the city, from tiffin centres to ice cream parlours. Rank them as you go.</p></div><a class="link" href="#/discover">See all</a></div>
        <div class="rail">${home.explore.map((r) => restaurantCard(r)).join("")}</div>
      </section>

      <section class="section">
        <div class="section-head"><div><h2 class="h2">Discover by cuisine</h2><p>From early-morning tiffin to late-night falooda.</p></div></div>
        <div class="cuisines">${home.cuisines.map((c) => `
          <a class="ctile ${c.count ? "" : "empty-tile"}" style="--ct-bg:${TILE_SHADES[hashOf(c.name) % TILE_SHADES.length][0]};--ct-fg:${TILE_SHADES[hashOf(c.name) % TILE_SHADES.length][1]}" href="#/discover?cuisine=${encodeURIComponent(c.name)}"><span class="ct-ico" aria-hidden="true"><svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="${VENUE_ICONS[venueType({ cuisine: c.name })]}"/></svg></span><span>${esc(c.name)}</span><small>${c.count ? c.count + " places" : "None listed yet"}</small></a>`).join("")}
        </div>
      </section>

      <section class="section">
        <div class="section-head"><div><h2 class="h2">Popular with friends</h2><p>Places the people you follow have been to or want to try.</p></div><a class="link" href="#/social">Activity</a></div>
        ${home.friends.length ? `<div class="rail wide">${home.friends.map(friendCard).join("")}</div>`
          : empty(I.users, "No friend activity yet", "Follow a few people to see where they're eating.", `<a class="btn" href="#/social">Find people</a>`)}
      </section>

      <section class="section">
        <div class="section-head"><div><h2 class="h2">Curated collections</h2><p>Guides to Vijayawada, grouped by what you're craving.</p></div><a class="link" href="#/wishlist?tab=collections">Your collections</a></div>
        <div class="rail wide">${home.collections.map(collectionCard).join("")}</div>
      </section>`;
    $("#home-search").addEventListener("submit", (e) => {
      e.preventDefault();
      const q = new FormData(e.target).get("q").trim();
      go("#/discover" + (q ? "?q=" + encodeURIComponent(q) : ""));
    });
  }


  function friendCard(v) {
    return `
      <a class="fcard" href="#/r/${v.restaurant.id}">
        <div class="fcard-img">${imgTag(v.photos?.[0] || cover(v.restaurant), v.restaurant.name)}</div>
        <div class="fcard-body">
          <div class="who">${avatar(v.user)}<div><b>${esc(v.user.name)}${sampleTag(v.user)}</b><div class="meta">${v.sentiment === "want" ? "Wants to try · " : ""}${relTime(v.createdAt)}</div></div>
            ${v.score != null ? `<span class="score-ring ${v.sentiment}" style="margin-left:auto">${fmt1(v.score)}</span>` : ""}</div>
          <div class="h3">${esc(v.restaurant.name)}</div>
          <div class="meta">${esc(label(v.restaurant))}<span class="dot"></span>${esc(v.restaurant.area)}</div>
          ${v.review ? `<p class="quote">“${esc(v.review)}”</p>` : ""}
          ${v.photos?.length > 1 ? photoStrip(v.photos.slice(1)) : ""}
        </div>
      </a>`;
  }

  async function viewDiscover(el, params) {
    const f = {
      q: params.get("q") || "",
      cuisine: params.get("cuisine") || "",
      area: params.get("area") || "",
      sort: params.get("sort") || "",
      view: params.get("view") || "grid",
    };
    const qs = new URLSearchParams(Object.entries(f).filter(([k, v]) => v && k !== "view")).toString();
    const data = await api("/restaurants?" + qs);
    const setParam = (k, v) => {
      const p = new URLSearchParams(Object.entries({ ...f, [k]: v }).filter(([, val]) => val));
      if (p.get("view") === "grid") p.delete("view");
      go("#/discover" + (p.toString() ? "?" + p : ""));
    };

    el.innerHTML = `
      <div class="page-head">
        <div><div class="eyebrow">Discover</div><h1 class="h1" style="margin-top:8px">Find your next table</h1>
          <p>${data.results.length} real places in Vijayawada, filtered your way.</p></div>
        <div class="actions" style="align-items:center">
          <button class="btn" data-action="add-place">${I.plus} Add a place</button>
          <div class="seg" role="tablist">
            <button class="${f.view === "grid" ? "active" : ""}" data-view="grid">Grid</button>
            <button class="${f.view === "map" ? "active" : ""}" data-view="map">Map</button>
          </div>
        </div>
      </div>
      <div class="filters">
        <form class="search" id="disc-search" role="search" style="background:var(--bg-2)">
          ${I.search}<input name="q" value="${esc(f.q)}" placeholder="Search by name, cuisine, neighbourhood or street" aria-label="Search restaurants" autocomplete="off">
          ${f.q ? `<button type="button" class="btn btn-sm btn-ghost" id="clear-q">Clear</button>` : ""}
        </form>
        <div class="filter-row">
          <button class="pill ${!f.cuisine ? "active" : ""}" data-cuisine="">All</button>
          ${data.cuisines.map((c) => `<button class="pill ${f.cuisine === c ? "active" : ""}" data-cuisine="${esc(c)}">${esc(c)}</button>`).join("")}
        </div>
        <div class="filter-row">
          <select class="select" id="area" aria-label="Neighbourhood"><option value="">All neighbourhoods</option>
            ${data.areas.map((a) => `<option ${f.area === a ? "selected" : ""}>${esc(a)}</option>`).join("")}</select>
          <select class="select" id="sort" aria-label="Sort"><option value="">Most saved</option>
            <option value="score" ${f.sort === "score" ? "selected" : ""}>Highest ranked</option>
            <option value="name" ${f.sort === "name" ? "selected" : ""}>Name A–Z</option></select>
        </div>
      </div>
      <div id="results"></div>`;

    const results = $("#results", el);
    if (!data.results.length) {
      results.innerHTML = empty(I.search, "No matches", f.cuisine && !f.q && !f.area ? `No ${f.cuisine} places are listed in Vijayawada yet.` : "Can't find it? It may not be listed yet. Add it and you can log your visit right away.", `<div class="actions" style="justify-content:center"><button class="btn btn-accent" data-action="add-place" data-prefill="${esc(f.q)}">${I.plus} Add ${f.q ? "“" + esc(f.q) + "”" : "a place"}</button>${f.q ? `<a class="btn" href="${gmaps(f.q + ", Vijayawada")}" target="_blank" rel="noopener">Search Google Maps</a>` : ""}<a class="btn" href="#/discover">Reset filters</a></div>`);
    } else if (f.view === "map") {
      results.innerHTML = `<div class="map" id="map"></div>`;
      drawMap($("#map"), data.results);
    } else {
      results.innerHTML = `<div class="grid">${data.results.map((r) => restaurantCard(r, { friends: true })).join("")}</div>`;
    }

    $("#disc-search", el).addEventListener("submit", (e) => { e.preventDefault(); setParam("q", new FormData(e.target).get("q").trim()); });
    $("#clear-q", el)?.addEventListener("click", () => setParam("q", ""));
    $$("[data-cuisine]", el).forEach((b) => b.addEventListener("click", () => setParam("cuisine", b.dataset.cuisine)));
    $$("[data-view]", el).forEach((b) => b.addEventListener("click", () => setParam("view", b.dataset.view)));
    $("#area", el).addEventListener("change", (e) => setParam("area", e.target.value));
    $("#sort", el).addEventListener("change", (e) => setParam("sort", e.target.value));
  }

  function drawMap(node, list, opts = {}) {
    if (!window.L) { node.innerHTML = `<div class="empty" style="border:0">Map unavailable offline.</div>`; return; }
    const map = L.map(node, { scrollWheelZoom: !opts.static, zoomControl: !opts.static, attributionControl: true });
    activeMap = map;
    L.tileLayer("https://{s}.basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png", {
      maxZoom: 19, subdomains: "abcd",
      attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> &copy; <a href="https://carto.com/attributions">CARTO</a>',
    }).addTo(map);
    const pts = [];
    list.forEach((r) => {
      const sc = r.myScore ?? r.communityScore;
      const icon = sc != null
        ? L.divIcon({ className: "", html: `<div class="pin ${r.myScore != null ? "mine" : ""}">${fmt1(sc)}</div>`, iconSize: [34, 34], iconAnchor: [17, 17] })
        : L.divIcon({ className: "", html: `<div class="pin dot"></div>`, iconSize: [16, 16], iconAnchor: [8, 8] });
      const m = L.marker([r.lat, r.lng], { icon }).addTo(map);
      m.bindPopup(`<a class="popup" href="#/r/${r.id}">${imgTag(cover(r), r.name)}<span><b>${esc(r.name)}</b><span class="meta">${esc(label(r))} · ${esc(r.area)}</span></span></a>`);
      pts.push([r.lat, r.lng]);
    });
    if (pts.length === 1) map.setView(pts[0], 15);
    else map.fitBounds(pts, { padding: [40, 40] });
  }

  async function viewRestaurant(el, _params, id) {
    const data = await api("/restaurants/" + id);
    const r = data.restaurant;
    const friendReviews = data.reviews.filter((v) => v.userId !== state.me.id);
    el.innerHTML = `
      <section class="detail-hero">
        ${imgTag(cover(r), r.name)}
        <button class="icon-btn back" onclick="history.length > 1 ? history.back() : (location.hash='#/discover')" aria-label="Back">${I.back}</button>
        ${hasPhoto(r) ? `<span class="photo-note">Member photo</span>` : ""}
      </section>
      <div class="detail-head">
          <div class="detail-title">
            <div class="eyebrow">${esc(label(r))} · ${esc(kindLabel[r.kind] || "Restaurant")} · ${esc(r.area)}</div>
            <h1 class="h1">${esc(r.name)}</h1>
            <div class="chips">${r.tags.map((t) => `<span class="chip">${esc(t)}</span>`).join("")}</div>
          </div>
          <div class="actions">
            <button class="btn btn-accent" data-log="${r.id}">${I.plus} ${r.myScore != null ? "Log another visit" : "Log a visit"}</button>
            <button class="btn" data-save="${r.id}" aria-pressed="${r.saved}">${I.bookmark} ${r.saved ? "Saved" : "Save"}</button>
            <button class="btn" id="add-to-coll">${I.list} Add to collection</button>
          </div>
      </div>

      <div class="detail-grid">
        <div>
          <div class="stat-row">
            <div class="stat"><b>${r.communityScore != null ? fmt1(r.communityScore) : "–"}</b><span>${r.communityScore != null ? `Tastory score · ${r.communityCount} ranking${r.communityCount > 1 ? "s" : ""}` : "No rankings yet"}</span></div>
            <div class="stat accent"><b>${r.myScore != null ? fmt1(r.myScore) : "–"}</b><span>${r.myScore != null ? "Your score" : "Not ranked yet"}</span></div>
            <div class="stat"><b>${r.friendCount}</b><span>Friends been or saved</span></div>
          </div>
          <section class="section" style="margin-top:36px">
            <h2 class="h2" style="margin-bottom:10px">About</h2>
            <p class="sub" style="font-size:16px;margin:0">${esc(r.description)}${r.cuisineInferred ? ` Tastory groups it under ${esc(r.cuisine)} based on its name.` : ""} ${r.communityScore == null ? "No one on Tastory has ranked it yet." : ""}</p>
          </section>
          <section class="section" style="margin-top:40px">
            <div class="section-head"><div><h2 class="h2">Photos</h2><p>${data.photos.length ? `${data.photos.length} from members` : "No member photos yet. Add the first one."}</p></div>
              <label class="btn btn-sm" for="ph-input">${I.camera} Add photos</label>
              <input type="file" id="ph-input" accept="image/*" multiple hidden></div>
            ${data.photos.length ? `<div class="photo-grid">${data.photos.map((ph) => `
              <figure class="ph">
                <a href="${esc(ph.url)}" target="_blank" rel="noopener">${imgTag(ph.url, "Photo by " + ph.user.name)}</a>
                <figcaption>${ph.mine ? "You" : esc(ph.user.name)}</figcaption>
                ${ph.mine ? `<button class="ph-del" data-del-photo="${ph.id}" aria-label="Delete photo" title="Delete photo">${I.trash}</button>` : ""}
              </figure>`).join("")}</div>` : ""}
          </section>
          <section class="section" style="margin-top:40px">
            <div class="section-head"><h2 class="h2">Reviews</h2><span class="meta">${data.reviews.length} visit${data.reviews.length === 1 ? "" : "s"} logged</span></div>
            ${data.reviews.length ? `<div>${data.reviews.map(reviewRow).join("")}</div>`
              : empty(I.book, "No reviews yet", "Be the first to log a visit here.", `<button class="btn btn-accent" data-log="${r.id}">Log a visit</button>`)}
          </section>
        </div>
        <aside>
          <div class="panel"><div class="kv">
            <div><span>Neighbourhood</span><b>${esc(r.area)}, ${esc(r.city)}</b></div>
            ${r.address ? `<div><span>Address</span><b style="text-align:right">${esc(r.address)}</b></div>` : ""}
            <div><span>Hours</span><b style="text-align:right">${r.hours ? esc(r.hours) : '<span class="muted" style="font-weight:500">Not listed</span>'}</b></div>
            ${r.phone ? `<div><span>Phone</span><b><a href="tel:${esc(r.phone)}">${esc(r.phone)}</a></b></div>` : ""}
            ${/^https?:\/\//.test(r.website || "") ? `<div><span>Website</span><b><a href="${esc(r.website)}" target="_blank" rel="noopener noreferrer">Visit site</a></b></div>` : ""}
            <div><span>Google Maps</span><b><a href="${gmaps(`${r.name}, ${r.area}, Vijayawada`)}" target="_blank" rel="noopener">Reviews, photos &amp; directions</a></b></div>
          </div>
          <p class="note" style="margin:16px 0 0">${r.source === "member"
            ? `Added by a Tastory member.${r.approxLocation ? " The map pin shows the neighbourhood, not the exact spot." : ""}`
            : `Listing from <a href="${esc(r.osm)}" target="_blank" rel="noopener" style="text-decoration:underline">OpenStreetMap</a>. Spotted a mistake? You can fix it there.`}</p></div>
          <div class="panel" style="padding:0;overflow:hidden"><div class="map sm" id="mini-map" style="border:0;border-radius:0"></div></div>
          ${friendReviews.length ? `<div class="panel"><div class="h3" style="margin-bottom:12px">Friends who've been</div>
            ${friendReviews.slice(0, 4).map((v) => `<a class="person" href="#/u/${v.user.id}">${avatar(v.user)}<div class="person-info"><b>${esc(v.user.name)}</b><span class="sent ${v.sentiment}">${sentLabel[v.sentiment]}</span></div></a>`).join("")}</div>` : ""}
        </aside>
      </div>

      ${data.similar.length ? `<section class="section"><div class="section-head"><div><h2 class="h2">More ${esc(r.cuisine)}</h2><p>If you liked this, try these next.</p></div></div>
        <div class="rail">${data.similar.map((s) => restaurantCard(s)).join("")}</div></section>` : ""}`;

    drawMap($("#mini-map"), [r], { static: true });
    $("#add-to-coll").addEventListener("click", () => openCollectionPicker(r, data.myCollections));
    $("#ph-input").addEventListener("change", async (e) => {
      const files = [...e.target.files].slice(0, 6);
      e.target.value = "";
      if (!files.length) return;
      toast(files.length > 1 ? `Uploading ${files.length} photos…` : "Uploading photo…");
      let ok = 0;
      for (const f of files) {
        try { await uploadPhoto(r.id, f); ok++; } catch (err) { toast(err.message); }
      }
      if (ok) { toast(ok > 1 ? `${ok} photos added` : "Photo added"); render(); }
    });
    $$("[data-del-photo]", el).forEach((b) => b.addEventListener("click", async () => {
      if (!confirm("Delete this photo?")) return;
      try { await api("/photos/" + b.dataset.delPhoto, { method: "DELETE" }); toast("Photo deleted"); render(); }
      catch (err) { toast(err.message); }
    }));
  }

  function reviewRow(v) {
    return `
      <div class="review">
        <div class="who" style="margin-bottom:0">
          <a href="${v.userId === state.me.id ? "#/profile" : "#/u/" + v.user.id}">${avatar(v.user)}</a>
          <div style="flex:1"><b>${v.userId === state.me.id ? "You" : esc(v.user.name)}</b>
            <div class="meta"><span class="sent ${v.sentiment}">${sentLabel[v.sentiment]}</span><span class="dot"></span>${localDate(v.date).toLocaleDateString("en-IN", { day: "numeric", month: "short", year: "numeric" })}</div></div>
          ${v.score != null ? `<span class="score-ring ${v.sentiment}">${fmt1(v.score)}</span>` : ""}
        </div>
        ${v.review ? `<p>${esc(v.review)}</p>` : ""}
        ${v.dishes?.length ? `<div class="chips" style="margin-top:10px">${v.dishes.map((d) => `<span class="chip">${esc(d)}</span>`).join("")}</div>` : ""}
        ${photoStrip(v.photos)}
      </div>`;
  }

  async function viewDiary(el, params) {
    const tab = params.get("tab") || "rankings";
    const [rank, diary] = await Promise.all([api("/rankings"), api("/diary")]);
    el.innerHTML = `
      <div class="page-head">
        <div><div class="eyebrow">My Diary</div><h1 class="h1" style="margin-top:8px">Every meal, remembered</h1>
          <p>${diary.length} visits logged · ${rank.ranked.length} restaurants ranked. Your scores come from head-to-head comparisons, not guesswork.</p></div>
        <button class="btn btn-accent" data-action="quick-log">${I.plus} Log a meal</button>
      </div>
      <div class="tabs" role="tablist">
        <button class="${tab === "rankings" ? "active" : ""}" data-tab="rankings">Rankings</button>
        <button class="${tab === "timeline" ? "active" : ""}" data-tab="timeline">Timeline</button>
      </div>
      <div id="diary-body"></div>`;
    $$("[data-tab]", el).forEach((b) => b.addEventListener("click", () => go("#/diary?tab=" + b.dataset.tab)));
    const body = $("#diary-body", el);

    if (tab === "rankings") {
      if (!rank.ranked.length) { body.innerHTML = empty(I.list, "Your rankings start here", "Log your first meal and Tastory will place it in your personal ranking.", `<button class="btn btn-accent" data-action="quick-log">Log a meal</button>`); return; }
      body.innerHTML = ["loved", "fine", "disliked"].map((s) => {
        const items = rank.ranked.filter((x) => x.sentiment === s);
        if (!items.length) return "";
        return `<div class="rank-group"><h3><span class="sent ${s}"></span>${sentLabel[s]} · ${items.length}</h3>
          ${items.map((x) => `
            <a class="rank-row" href="#/r/${x.id}">
              <span class="rank-num">${x.rank}</span>${imgTag(cover(x), x.name)}
              <div><h4>${esc(x.name)}</h4><div class="meta">${esc(label(x))}<span class="dot"></span>${esc(x.area)}</div></div>
              <span class="score-ring ${s}">${fmt1(x.score)}</span>
            </a>`).join("")}</div>`;
      }).join("");
    } else {
      if (!diary.length) { body.innerHTML = empty(I.book, "No visits yet", "Your dining diary is empty. Log a meal to start.", `<button class="btn btn-accent" data-action="quick-log">Log a meal</button>`); return; }
      let month = "";
      body.innerHTML = diary.map((v) => {
        const d = localDate(v.date);
        const m = d.toLocaleDateString("en-IN", { month: "long", year: "numeric" });
        const head = m !== month ? `<div class="timeline-month">${m}</div>` : "";
        month = m;
        return `${head}
          <div class="vrow">
            <div class="vdate"><b>${d.getDate()}</b><span>${d.toLocaleDateString("en-IN", { weekday: "short" })}</span></div>
            <a href="#/r/${v.restaurant.id}">${imgTag(v.photos?.[0] || cover(v.restaurant), v.restaurant.name)}</a>
            <div><a href="#/r/${v.restaurant.id}" class="h3">${esc(v.restaurant.name)}</a>
              <div class="meta"><span class="sent ${v.sentiment}">${sentLabel[v.sentiment]}</span><span class="dot"></span>${esc(v.restaurant.area)}${v.score != null ? `<span class="dot"></span>Score ${fmt1(v.score)}` : ""}</div>
              ${v.review ? `<p>${esc(v.review)}</p>` : ""}
              ${v.dishes?.length ? `<div class="chips" style="margin-top:10px">${v.dishes.map((x) => `<span class="chip">${esc(x)}</span>`).join("")}</div>` : ""}
            </div>
            <button class="icon-btn" data-del-visit="${v.id}" aria-label="Delete visit" style="background:transparent">${I.trash}</button>
          </div>`;
      }).join("");
      $$("[data-del-visit]", body).forEach((b) => b.addEventListener("click", async () => {
        if (!confirm("Delete this visit from your diary?")) return;
        try {
          await api("/visits/" + b.dataset.delVisit, { method: "DELETE" });
          toast("Visit deleted");
          render();
        } catch (err) { toast(err.message); }
      }));
    }
  }

  async function viewWishlist(el, params) {
    const tab = params.get("tab") || "saved";
    const [saved, colls] = await Promise.all([api("/wishlist"), api("/collections")]);
    el.innerHTML = `
      <div class="page-head">
        <div><div class="eyebrow">Wishlist</div><h1 class="h1" style="margin-top:8px">Places you want to try</h1>
          <p>Save restaurants as you discover them, then group them into collections for every mood.</p></div>
      </div>
      <div class="tabs" role="tablist">
        <button class="${tab === "saved" ? "active" : ""}" data-tab="saved">Saved · ${saved.length}</button>
        <button class="${tab === "collections" ? "active" : ""}" data-tab="collections">Collections · ${colls.mine.length}</button>
      </div>
      <div id="wl-body"></div>`;
    $$("[data-tab]", el).forEach((b) => b.addEventListener("click", () => go("#/wishlist?tab=" + b.dataset.tab)));
    const body = $("#wl-body", el);
    if (tab === "saved") {
      body.innerHTML = saved.length ? `<div class="grid">${saved.map((r) => restaurantCard(r, { friends: true })).join("")}</div>`
        : empty(I.bookmark, "Nothing saved yet", "Tap the bookmark on any restaurant to keep it here for later.", `<a class="btn btn-accent" href="#/discover">Discover restaurants</a>`);
    } else {
      body.innerHTML = `
        <div class="grid">
          <button class="coll coll-new" id="new-coll"><div>${I.plus}<div class="h3">New collection</div><div class="meta">Group places for a mood or an occasion</div></div></button>
          ${colls.mine.map(collectionCard).join("")}
        </div>
        <section class="section"><div class="section-head"><div><h2 class="h2">Curated by Tastory</h2><p>Guides from our Vijayawada editors.</p></div></div>
          <div class="grid">${colls.curated.map(collectionCard).join("")}</div></section>`;
      $("#new-coll").addEventListener("click", () => openNewCollection());
    }
  }

  async function viewCollection(el, _params, id) {
    const data = await api("/collections/" + id);
    const c = data.collection;
    el.innerHTML = `
      <button class="btn btn-ghost btn-sm" onclick="history.length > 1 ? history.back() : (location.hash='#/wishlist?tab=collections')" style="margin-bottom:22px">${I.back} Back</button>
      <div class="page-head">
        <div><div class="eyebrow">${c.curated ? "Curated by Tastory" : "Your collection"}</div><h1 class="h1" style="margin-top:8px">${esc(c.title)}</h1>
          <p>${esc(c.description || "")}${c.description ? " · " : ""}${data.restaurants.length} places</p></div>
        <div class="seg"><button class="active" data-view="grid">Grid</button><button data-view="map">Map</button></div>
      </div>
      <div id="coll-body"></div>`;
    const body = $("#coll-body");
    const showGrid = () => {
      if (activeMap) { activeMap.remove(); activeMap = null; }
      body.innerHTML = data.restaurants.length ? `<div class="grid">${data.restaurants.map((r) => restaurantCard(r, { remove: data.editable })).join("")}</div>`
        : empty(I.list, "This collection is empty", "Open any restaurant and choose “Add to collection”.", `<a class="btn btn-accent" href="#/discover">Find restaurants</a>`);
      $$("[data-remove-item]", body).forEach((b) => b.addEventListener("click", async (e) => {
        e.preventDefault(); e.stopPropagation();
        try {
          await api(`/collections/${c.id}/items/${b.dataset.removeItem}`, { method: "DELETE" });
          toast("Removed from collection");
          render();
        } catch (err) { toast(err.message); }
      }));
    };
    showGrid();
    $$("[data-view]", el).forEach((b) => b.addEventListener("click", () => {
      $$("[data-view]", el).forEach((x) => x.classList.toggle("active", x === b));
      if (b.dataset.view === "map" && data.restaurants.length) { body.innerHTML = `<div class="map" id="map"></div>`; drawMap($("#map"), data.restaurants); }
      else showGrid();
    }));
  }

  async function viewSocial(el) {
    const [feed, people] = await Promise.all([api("/feed"), api("/users")]);
    el.innerHTML = `
      <div class="page-head"><div><div class="eyebrow">Social</div><h1 class="h1" style="margin-top:8px">What your friends are eating</h1>
        <p>Rankings, reviews and new favourites from people you follow.</p></div></div>
      <div class="social-grid">
        <div>${feed.length ? feed.map(feedItem).join("") : empty(I.users, "Your feed is quiet", "Follow people on the right to fill your feed with their dining diaries.")}</div>
        <aside class="sticky"><div class="panel">
          <div class="h3" style="margin-bottom:2px">People in Vijayawada</div>
          <p class="note" style="margin:0 0 8px">These are built-in sample profiles for the demo.</p>
          ${people.map((p) => `
            <div class="person">
              <a href="#/u/${p.id}">${avatar(p)}</a>
              <a class="person-info" href="#/u/${p.id}"><b>${esc(p.name)}${sampleTag(p)}</b><span>@${esc(p.handle)} · ${p.saved} saved · ${p.visits} visits</span></a>
              <button class="btn btn-sm ${p.following ? "" : "btn-accent"}" data-follow="${p.id}" data-on="${p.following}">${p.following ? "Following" : "Follow"}</button>
            </div>`).join("")}
        </div></aside>
      </div>`;
  }

  function feedItem(v) {
    return `
      <article class="feed-item">
        <div>
          <div class="who"><a href="#/u/${v.user.id}">${avatar(v.user, "md")}</a>
            <div><div class="action"><a href="#/u/${v.user.id}">${esc(v.user.name)}</a>${sampleTag(v.user)} ${sentVerb[v.sentiment]} <a href="#/r/${v.restaurant.id}">${esc(v.restaurant.name)}</a></div>
              <div class="meta">${relTime(v.createdAt)}<span class="dot"></span>${esc(label(v.restaurant))}<span class="dot"></span>${esc(v.restaurant.area)}</div></div>
            ${v.score != null ? `<span class="score-ring ${v.sentiment}" style="margin-left:auto">${fmt1(v.score)}</span>` : ""}</div>
          ${v.review ? `<p class="quote" style="font-size:15px">“${esc(v.review)}”</p>` : ""}
          ${v.dishes?.length ? `<div class="chips" style="margin-top:12px">${v.dishes.map((d) => `<span class="chip">${esc(d)}</span>`).join("")}</div>` : ""}
        </div>
        <a href="#/r/${v.restaurant.id}">${imgTag(v.photos?.[0] || cover(v.restaurant), v.restaurant.name)}</a>
      </article>`;
  }

  async function viewProfile(el) {
    const p = await api("/profile");
    el.innerHTML = profileLayout({
      user: p.user, self: true,
      stats: [[p.visits, "Visits"], [p.rankedCount, "Ranked"], [p.saved, "Saved"], [p.following, "Following"], [p.followers, "Followers"]],
      top: p.top, cuisines: p.cuisines, areas: p.areas, collections: p.collections,
    });
  }

  async function viewUser(el, _params, id) {
    if (id === state.me.id) return go("#/profile");
    const d = await api("/users/" + id);
    const cuisineCount = {};
    d.ranked.forEach((r) => (cuisineCount[r.cuisine] = (cuisineCount[r.cuisine] || 0) + 1));
    const cuisines = Object.entries(cuisineCount).map(([name, count]) => ({ name, count })).sort((a, b) => b.count - a.count);
    el.innerHTML = profileLayout({
      user: d.user, self: false, following: d.user.following,
      stats: [[d.user.visits, "Visits"], [d.ranked.length, "Ranked"], [d.user.followers, "Followers"]],
      top: d.ranked.slice(0, 3), cuisines, areas: [], collections: [],
      extra: `<section class="section"><div class="section-head"><h2 class="h2">${esc(firstName(d.user.name))}'s recent activity</h2></div>${d.visits.length ? d.visits.map(feedItem).join("") : empty(I.book, "No activity yet", "Nothing logged or saved so far.")}</section>`,
    });
  }

  function profileLayout(o) {
    const maxC = Math.max(1, ...o.cuisines.map((c) => c.count));
    const maxA = Math.max(1, ...o.areas.map((c) => c.count));
    const bars = (list, max) => list.map((c) => `<div class="bar-row"><span>${esc(c.name)}</span><div class="bar"><i style="width:${(c.count / max) * 100}%"></i></div><span class="muted">${c.count}</span></div>`).join("");
    const taste = o.cuisines.length ? `Leans ${o.cuisines.slice(0, 2).map((c) => c.name).join(" & ")}` : "Still exploring";
    return `
      <section class="profile-head">
        ${avatar(o.user, "lg")}
        <div style="flex:1;min-width:240px">
          <div class="eyebrow">${o.self ? "Your profile" : "@" + esc(o.user.handle)}${o.self ? "" : sampleTag(o.user)}</div>
          <h1 class="h1" style="margin:6px 0 4px">${esc(o.user.name)}</h1>
          ${o.user.bio ? `<div class="sub">${esc(o.user.bio)}</div>` : o.self ? `<div class="sub">Member since you signed up. Log meals to build your taste profile.</div>` : ""}
          <div class="profile-stats">${o.stats.map(([n, l]) => `<div><b>${n}</b><span>${l}</span></div>`).join("")}</div>
        </div>
        ${o.self ? `<div class="actions"><button class="btn btn-accent" data-action="quick-log">${I.plus} Log a meal</button><button class="btn" data-action="logout">Log out</button></div>`
          : `<button class="btn ${o.following ? "" : "btn-accent"}" data-follow="${o.user.id}" data-on="${o.following}">${o.following ? "Following" : "Follow"}</button>`}
      </section>

      <section class="section">
        <div class="section-head"><div><h2 class="h2">${o.self ? "Your" : esc(firstName(o.user.name)) + "'s"} top 3</h2><p>The best of the best, decided head to head.</p></div>${o.self ? `<a class="link" href="#/diary">Full ranking</a>` : ""}</div>
        ${o.top.length ? `<div class="podium">${o.top.map((r, i) => restaurantCard(r, { rank: i + 1 })).join("")}</div>`
          : empty(I.star, "No rankings yet", "Log a few meals to build a top 3.", "")}
      </section>

      <section class="section">
        <div class="section-head"><div><h2 class="h2">Taste profile</h2><p>${esc(taste)}</p></div></div>
        <div class="${o.areas.length ? "two-col" : ""}">
          <div class="panel"><div class="h3" style="margin-bottom:16px">Cuisines</div><div class="bars">${bars(o.cuisines, maxC) || '<span class="muted">No visits yet</span>'}</div></div>
          ${o.areas.length ? `<div class="panel" style="margin-top:0"><div class="h3" style="margin-bottom:16px">Neighbourhoods</div><div class="bars">${bars(o.areas, maxA)}</div></div>` : ""}
        </div>
      </section>

      ${o.self ? `<section class="section"><div class="section-head"><div><h2 class="h2">Your collections</h2></div><a class="link" href="#/wishlist?tab=collections">Manage</a></div>
        ${o.collections.length ? `<div class="grid">${o.collections.map(collectionCard).join("")}</div>` : empty(I.list, "No collections yet", "Group restaurants into lists you can share.", `<a class="btn" href="#/wishlist?tab=collections">Create one</a>`)}</section>` : ""}
      ${o.extra || ""}`;
  }

  // ---------- Modals ----------
  function openModal(html, { wide = false } = {}) {
    const root = $("#modal-root");
    root.innerHTML = `<div class="overlay"><div class="modal ${wide ? "wide" : ""}" role="dialog" aria-modal="true">${html}</div></div>`;
    const overlay = $(".overlay", root);
    const close = () => { root.innerHTML = ""; document.removeEventListener("keydown", onKey); };
    const onKey = (e) => { if (e.key === "Escape") close(); };
    document.addEventListener("keydown", onKey);
    overlay.addEventListener("click", (e) => { if (e.target === overlay || e.target.closest("[data-close]")) close(); });
    setTimeout(() => $("input, textarea, button:not([data-close])", overlay)?.focus(), 50);
    return { el: $(".modal", root), close };
  }

  const modalHead = (title, sub = "") =>
    `<div class="modal-head"><div><h2 class="h2">${esc(title)}</h2>${sub ? `<p>${sub}</p>` : ""}</div><button class="icon-btn" data-close aria-label="Close" style="background:var(--elev)">${I.close}</button></div>`;

  // Step 0: choose a restaurant (from the global "Log a meal" button).
  async function openRestaurantPicker() {
    const { results } = await api("/restaurants");
    const m = openModal(`${modalHead("Log a meal", "Where did you eat?")}
      <div class="search" style="height:48px;background:var(--card)">${I.search}<input id="pick-q" placeholder="Search restaurants" autocomplete="off"></div>
      <div class="picker-list" id="pick-list"></div>
      <button class="btn btn-block" style="margin-top:14px" id="pick-add">${I.plus} Can't find it? Add a missing place</button>`);
    $("#pick-add", m.el).addEventListener("click", () => {
      const q = $("#pick-q", m.el).value.trim();
      m.close();
      openAddPlace(q, (created) => openLogVisit(created));
    });
    const list = $("#pick-list", m.el);
    const draw = (q) => {
      const ql = q.toLowerCase();
      const rows = results.filter((r) => !ql || (r.name + r.cuisine + r.area).toLowerCase().includes(ql));
      list.innerHTML = rows.map((r) => `<button class="picker-item" data-pick="${r.id}">${imgTag(cover(r), "")}<span><b>${esc(r.name)}</b><div class="meta">${esc(label(r))} · ${esc(r.area)}</div></span></button>`).join("") || `<p class="muted" style="padding:12px">No matches.</p>`;
    };
    draw("");
    $("#pick-q", m.el).addEventListener("input", (e) => draw(e.target.value));
    list.addEventListener("click", (e) => {
      const b = e.target.closest("[data-pick]");
      if (!b) return;
      m.close();
      openLogVisit(results.find((r) => r.id === b.dataset.pick));
    });
  }

  // Step 1–3: details → pairwise comparisons → result.
  async function openLogVisit(r) {
    const rank = await api("/rankings");
    const byId = Object.fromEntries(rank.ranked.map((x) => [x.id, x]));
    const d0 = new Date();
    const today = `${d0.getFullYear()}-${String(d0.getMonth() + 1).padStart(2, "0")}-${String(d0.getDate()).padStart(2, "0")}`;
    const m = openModal(`${modalHead("Log your visit", esc(r.name) + " · " + esc(r.area))}
      <form id="visit-form">
        <div class="field"><label>How was it?</label>
          <div class="sentiments">
            <button type="button" data-sent="loved"><b>Loved it</b><small>Would return</small></button>
            <button type="button" data-sent="fine" class="fine"><b>It was fine</b><small>Decent</small></button>
            <button type="button" data-sent="disliked" class="disliked"><b>Didn't like it</b><small>Skip it</small></button>
          </div></div>
        <div class="field"><label for="v-date">Date</label><input class="input" type="date" id="v-date" value="${today}" max="${today}" required></div>
        <div class="field"><label for="v-dishes">What did you order? <span class="muted">(comma separated)</span></label>
          <input class="input" id="v-dishes" placeholder="e.g. Chicken biryani, Mirchi bajji"></div>
        <div class="field"><label for="v-review">Notes</label><textarea class="textarea" id="v-review" maxlength="2000" placeholder="What made it memorable?"></textarea></div>
        <div class="field"><label>Photos <span class="muted">(optional, up to 4)</span></label>
          <div class="ph-pick" id="v-thumbs"><label class="ph-add" for="v-photos" aria-label="Add photos">${I.camera}</label></div>
          <input type="file" id="v-photos" accept="image/*" multiple hidden></div>
        <button class="btn btn-accent btn-block" type="submit" id="v-next" disabled>Continue</button>
      </form>`);

    let photos = [];
    const drawThumbs = () => {
      $("#v-thumbs", m.el).innerHTML = photos.map((f, i) => `<span class="ph-thumb"><img src="${URL.createObjectURL(f)}" alt=""><button type="button" data-unpick="${i}" aria-label="Remove photo">×</button></span>`).join("")
        + (photos.length < 4 ? `<label class="ph-add" for="v-photos" aria-label="Add photos">${I.camera}</label>` : "");
      $$("[data-unpick]", m.el).forEach((b) => b.addEventListener("click", () => { photos.splice(+b.dataset.unpick, 1); drawThumbs(); }));
    };
    $("#v-photos", m.el).addEventListener("change", (e) => {
      photos = [...photos, ...e.target.files].filter((f) => f.type.startsWith("image/") || /\.(heic|heif)$/i.test(f.name)).slice(0, 4);
      e.target.value = "";
      drawThumbs();
    });

    let sentiment = "";
    $$("[data-sent]", m.el).forEach((b) => b.addEventListener("click", () => {
      sentiment = b.dataset.sent;
      $$("[data-sent]", m.el).forEach((x) => x.classList.toggle("active", x === b));
      $("#v-next", m.el).disabled = false;
    }));

    let submitting = false;
    $("#visit-form", m.el).addEventListener("submit", async (e) => {
      e.preventDefault();
      if (!sentiment || submitting) return;
      submitting = true;
      $("#v-next", m.el).disabled = true;
      const payload = {
        restaurantId: r.id, sentiment,
        date: $("#v-date", m.el).value,
        dishes: $("#v-dishes", m.el).value.split(",").map((s) => s.trim()).filter(Boolean),
        review: $("#v-review", m.el).value.trim(),
      };
      const group = (rank.groups[sentiment] || []).filter((id) => id !== r.id && byId[id]);
      const position = await compareFlow(m.el, r, group.map((id) => byId[id]));
      if (position == null) return;
      let visit;
      try {
        visit = await api("/visits", { method: "POST", body: { ...payload, position } });
      } catch (err) { toast(err.message); m.close(); return; }
      if (photos.length) {
        m.el.innerHTML = `<div class="result"><div class="eyebrow">Uploading photos…</div><p class="sub">0 of ${photos.length}</p></div>`;
        let done = 0, failed = 0;
        for (const f of photos) {
          try { await uploadPhoto(r.id, f, visit.id); } catch { failed++; }
          done++;
          const p2 = $(".result .sub", m.el);
          if (p2) p2.textContent = `${done} of ${photos.length}`;
        }
        if (failed) toast(`${failed} photo${failed > 1 ? "s" : ""} couldn't be uploaded`);
      }
      const fresh = await api("/rankings");
      const mine = fresh.ranked.find((x) => x.id === r.id);
      m.el.innerHTML = `
        <div class="result">
          <div class="eyebrow">Added to your diary</div>
          <div class="big">${mine ? fmt1(mine.score) : "–"}</div>
          <div class="h2">${esc(r.name)}</div>
          <p class="sub">Ranked #${mine?.rank ?? "–"} of ${fresh.ranked.length} restaurants you've been to.</p>
          <div class="actions" style="justify-content:center;margin-top:22px">
            <button class="btn" data-close>Done</button>
            <a class="btn btn-accent" href="#/diary" data-close>View rankings</a>
          </div>
        </div>`;
      toast("Visit logged");
      render();
    });
  }

  // Binary-insertion via "which did you prefer?" prompts. Resolves to an index.
  function compareFlow(el, r, list) {
    return new Promise((resolve) => {
      if (!list.length) return resolve(0);
      let lo = 0, hi = list.length, asked = 0;
      const total = Math.ceil(Math.log2(list.length + 1));
      const step = () => {
        if (lo >= hi) return resolve(lo);
        const mid = Math.floor((lo + hi) / 2);
        const other = list[mid];
        asked++;
        el.innerHTML = `${modalHead("Which did you prefer?", `Comparison ${asked} of up to ${total}. Pick the one you'd go back to.`)}
          <div class="progress"><i style="width:${(asked / total) * 100}%"></i></div>
          <div class="compare">
            <button class="compare-card" data-pick="new">${imgTag(cover(r), "")}<div><b>${esc(r.name)}</b><span class="meta">${esc(label(r))} · ${esc(r.area)}</span></div></button>
            <div class="compare-or">OR</div>
            <button class="compare-card" data-pick="old">${imgTag(cover(other), "")}<div><b>${esc(other.name)}</b><span class="meta">${esc(label(other))} · ${esc(other.area)}</span></div></button>
          </div>
          <div style="text-align:center;margin-top:18px"><button class="btn btn-ghost btn-sm" data-pick="tie">Too close to call</button></div>`;
        let answered = false;
        $$("[data-pick]", el).forEach((b) => b.addEventListener("click", () => {
          if (answered) return;
          answered = true;
          const p = b.dataset.pick;
          if (p === "new") hi = mid;
          else if (p === "old") lo = mid + 1;
          else return resolve(mid + 1); // tie: place right after
          step();
        }));
      };
      step();
    });
  }

  // Add a restaurant that isn't listed yet. `then` receives the new place.
  async function openAddPlace(prefill = "", then) {
    const meta = await api("/restaurants?q=__none__");
    const m = openModal(`${modalHead("Add a missing place", "Know a Vijayawada spot that isn't listed? Add it for everyone.")}
      <form id="ap-form">
        <div class="field"><label for="ap-name">Name</label><input class="input" id="ap-name" maxlength="80" required value="${esc(prefill)}" placeholder="e.g. Babai Hotel"></div>
        <div class="field"><label for="ap-cuisine">Cuisine</label><select class="input" id="ap-cuisine" required>
          ${meta.cuisines.map((c) => `<option>${esc(c)}</option>`).join("")}</select></div>
        <div class="field"><label for="ap-area">Neighbourhood</label><select class="input" id="ap-area" required>
          ${meta.areas.map((a) => `<option>${esc(a)}</option>`).join("")}</select></div>
        <div class="field"><label for="ap-addr">Street or landmark <span class="muted">(optional)</span></label><input class="input" id="ap-addr" maxlength="200" placeholder="e.g. Near Benz Circle flyover"></div>
        <button class="btn btn-accent btn-block" type="submit">Add place</button>
      </form>`);
    $("#ap-form", m.el).addEventListener("submit", async (e) => {
      e.preventDefault();
      const btn = $("button[type=submit]", m.el);
      if (btn.disabled) return;
      btn.disabled = true;
      const res = await fetch("/api/restaurants", {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: $("#ap-name", m.el).value, cuisine: $("#ap-cuisine", m.el).value, area: $("#ap-area", m.el).value, address: $("#ap-addr", m.el).value }),
      });
      const data = await res.json().catch(() => ({}));
      if (res.status === 401) { m.close(); showAuth("login"); return; }
      if (res.status === 409 && data.id) {
        m.close();
        toast("Already listed");
        if (then) { const existing = await api("/restaurants/" + data.id); then(existing.restaurant); } else go("#/r/" + data.id);
        return;
      }
      if (!res.ok) { btn.disabled = false; toast(data.error || "Couldn't add that place"); return; }
      m.close();
      toast(`Added ${data.name}`);
      if (then) then(data); else go("#/r/" + data.id);
    });
  }

  function openNewCollection(thenAdd) {
    const m = openModal(`${modalHead("New collection", "Group places for a mood, an occasion or a friend.")}
      <form id="nc-form">
        <div class="field"><label for="nc-title">Title</label><input class="input" id="nc-title" maxlength="80" placeholder="e.g. Rainy-day comfort food" required></div>
        <div class="field"><label for="nc-desc">Description</label><input class="input" id="nc-desc" maxlength="160" placeholder="Optional"></div>
        <button class="btn btn-accent btn-block" type="submit">Create collection</button>
      </form>`);
    $("#nc-form", m.el).addEventListener("submit", async (e) => {
      e.preventDefault();
      const btn = $("button[type=submit]", m.el);
      if (btn.disabled) return;
      btn.disabled = true;
      try {
        const c = await api("/collections", { method: "POST", body: { title: $("#nc-title", m.el).value, description: $("#nc-desc", m.el).value } });
        if (thenAdd) await api(`/collections/${c.id}/items`, { method: "POST", body: { restaurantId: thenAdd } });
        m.close();
        toast(thenAdd ? `Added to “${c.title}”` : "Collection created");
        render();
      } catch (err) { btn.disabled = false; toast(err.message); }
    });
  }

  function openCollectionPicker(r, mine) {
    const m = openModal(`${modalHead("Add to collection", esc(r.name))}
      <div class="check-list">${mine.map((c) => {
        const has = c.restaurantIds.includes(r.id);
        return `<div class="check-item"><span><b>${esc(c.title)}</b><div class="meta">${c.restaurantIds.length} places</div></span>
          <button class="btn btn-sm ${has ? "" : "btn-accent"}" data-coll="${c.id}" data-has="${has}">${has ? I.check + " Added" : "Add"}</button></div>`;
      }).join("") || `<p class="muted">You don't have any collections yet.</p>`}</div>
      <button class="btn btn-block" style="margin-top:16px" id="nc-from-picker">${I.plus} New collection</button>`);
    $$("[data-coll]", m.el).forEach((b) => b.addEventListener("click", async () => {
      if (b.disabled) return;
      const has = b.dataset.has === "true";
      const coll = mine.find((c) => c.id === b.dataset.coll);
      b.disabled = true;
      try {
        if (has) await api(`/collections/${b.dataset.coll}/items/${r.id}`, { method: "DELETE" });
        else await api(`/collections/${b.dataset.coll}/items`, { method: "POST", body: { restaurantId: r.id } });
      } catch (err) { toast(err.message); return; } finally { b.disabled = false; }
      if (coll) coll.restaurantIds = has ? coll.restaurantIds.filter((x) => x !== r.id) : [...coll.restaurantIds, r.id];
      b.dataset.has = String(!has);
      b.classList.toggle("btn-accent", has);
      b.innerHTML = !has ? I.check + " Added" : "Add";
      toast(!has ? "Added to collection" : "Removed from collection");
    }));
    $("#nc-from-picker", m.el).addEventListener("click", () => { m.close(); openNewCollection(r.id); });
  }

  // ---------- Global delegated actions ----------
  document.addEventListener("click", async (e) => {
    const save = e.target.closest("[data-save]");
    if (save) {
      e.preventDefault(); e.stopPropagation();
      const on = save.getAttribute("aria-pressed") === "true";
      try {
        await api(`/restaurants/${save.dataset.save}/save`, { method: on ? "DELETE" : "POST" });
        $$(`[data-save="${save.dataset.save}"]`).forEach((b) => {
          b.setAttribute("aria-pressed", String(!on));
          b.classList.toggle("on", !on);
          if (b.classList.contains("btn")) b.innerHTML = `${I.bookmark} ${!on ? "Saved" : "Save"}`;
        });
        toast(on ? "Removed from wishlist" : "Saved to wishlist");
        if (parseHash().path === "wishlist") render();
      } catch (err) { toast(err.message); }
      return;
    }
    const follow = e.target.closest("[data-follow]");
    if (follow) {
      e.preventDefault();
      if (follow.disabled) return;
      follow.disabled = true;
      const on = follow.dataset.on === "true";
      try {
        await api(`/users/${follow.dataset.follow}/follow`, { method: on ? "DELETE" : "POST" });
        follow.dataset.on = String(!on);
        follow.classList.toggle("btn-accent", on);
        follow.textContent = on ? "Follow" : "Following";
        toast(on ? "Unfollowed" : "Following");
        if (parseHash().path !== "welcome") render();
      } catch (err) { toast(err.message); } finally { follow.disabled = false; }
      return;
    }
    const log = e.target.closest("[data-log]");
    if (log) {
      e.preventDefault();
      try {
        const { restaurant } = await api("/restaurants/" + log.dataset.log);
        openLogVisit(restaurant);
      } catch (err) { toast(err.message); }
      return;
    }
    if (e.target.closest('[data-action="logout"]')) {
      e.preventDefault();
      await fetch("/api/auth/logout", { method: "POST" }).catch(() => {});
      state.me = null;
      if (location.hash === "#/" || location.hash === "") renderPublic(); else location.hash = "#/";
      toast("Logged out");
      return;
    }
    if (e.target.closest('[data-action="quick-log"]')) { e.preventDefault(); openRestaurantPicker().catch((err) => toast(err.message)); return; }
    const add = e.target.closest('[data-action="add-place"]');
    if (add) { e.preventDefault(); openAddPlace(add.dataset.prefill || ""); }
  });

  // ---------- Auth ----------
  function showAuth(mode = "signup") {
    state.me = null;
    renderSeq++;
    if (activeMap) { activeMap.remove(); activeMap = null; }
    $("#modal-root").innerHTML = "";
    document.body.classList.add("signed-out");
    const signup = mode === "signup";
    $("#view").innerHTML = `
      <section class="auth">
        <a class="auth-back" href="#/" aria-label="Back to home" title="Back to home">${I.back}</a>
        <div class="auth-card">
          <a class="brand" href="#/" style="padding:0;margin-bottom:28px" aria-label="Tastory home"><span class="brand-mark">t</span><span class="brand-word">tastory</span></a>
          <h1 class="h1" style="font-size:32px">${signup ? "Create your account" : "Welcome back"}</h1>
          <p class="sub" style="margin:8px 0 26px">${signup ? "Log your meals, rank the places you love and see where friends eat in Vijayawada." : "Log in to your dining diary."}</p>
          <form id="auth-form" novalidate>
            ${signup ? `<div class="field"><label for="au-name">Your name</label><input class="input" id="au-name" autocomplete="name" maxlength="60" required></div>` : ""}
            <div class="field"><label for="au-email">Email</label><input class="input" id="au-email" type="email" autocomplete="email" required></div>
            <div class="field"><label for="au-pass">Password</label><div class="pw-wrap"><input class="input" id="au-pass" type="password" autocomplete="${signup ? "new-password" : "current-password"}" minlength="8" required><button type="button" class="pw-toggle" id="au-eye" aria-label="Show password" aria-pressed="false">${I.eye}</button></div>
              ${signup ? `<small class="muted">At least 8 characters.</small>` : ""}</div>
            <p class="auth-error" id="au-err" role="alert"></p>
            <button class="btn btn-accent btn-block" type="submit" style="height:48px">${signup ? "Sign up" : "Log in"}</button>
          </form>
          <p class="sub" style="margin:22px 0 0;text-align:center">${signup ? "Already have an account?" : "New to Tastory?"}
            <button class="link-btn" id="au-switch">${signup ? "Log in" : "Create an account"}</button></p>
        </div>
      </section>`;
    $("#au-switch").addEventListener("click", () => { location.hash = signup ? "#/login" : "#/signup"; });
    fillAuthPanel();
    $("#au-eye").addEventListener("click", (e) => {
      const input = $("#au-pass");
      const show = input.type === "password";
      input.type = show ? "text" : "password";
      e.currentTarget.innerHTML = show ? I.eyeOff : I.eye;
      e.currentTarget.setAttribute("aria-label", show ? "Hide password" : "Show password");
      e.currentTarget.setAttribute("aria-pressed", String(show));
      input.focus();
    });
    setTimeout(() => $(signup ? "#au-name" : "#au-email")?.focus(), 30);
    $("#auth-form").addEventListener("submit", async (e) => {
      e.preventDefault();
      const btn = $("button[type=submit]", e.target);
      const err = $("#au-err");
      if (btn.disabled) return;
      err.textContent = "";
      const body = { email: $("#au-email").value, password: $("#au-pass").value };
      if (signup) body.name = $("#au-name").value;
      if (signup && body.password.length < 8) { err.textContent = "Password must be at least 8 characters."; return; }
      btn.disabled = true;
      btn.textContent = signup ? "Creating account…" : "Logging in…";
      try {
        const me = await api(signup ? "/auth/signup" : "/auth/login", { method: "POST", body });
        await enterApp(me, signup ? "#/welcome" : "#/");
      } catch (ex) {
        err.textContent = ex.message;
        btn.disabled = false;
        btn.textContent = signup ? "Sign up" : "Log in";
      }
    });
  }

  // ---------- Public pages (signed out) ----------
  function renderPublic() {
    const { path } = parseHash();
    if (path === "signup") return showAuth("signup");
    if (path === "login") return showAuth("login");
    showLanding();
  }

  function showLanding() {
    state.me = null;
    renderSeq++;
    if (activeMap) { activeMap.remove(); activeMap = null; }
    $("#modal-root").innerHTML = "";
    document.body.classList.add("signed-out");
    const step = (n, title, body) => `
      <div class="lp-step reveal"><span class="lp-step-n">0${n}</span><h3>${title}</h3><p>${body}</p></div>`;
    const feat = (icon, title, body, cls = "") => `
      <div class="lp-feat reveal ${cls}"><div><span class="lp-feat-ic">${icon}</span><h3>${title}</h3><p>${body}</p></div>${cls === "wide" ? `<div class="lp-chips" id="lp-cuisines"></div>` : ""}</div>`;
    $("#view").innerHTML = `
      <div class="landing">
        <div class="lp-top">
          <header class="lp-nav">
            <a class="brand" href="#/" style="padding:0"><span class="brand-mark">t</span><span class="brand-word">tastory</span></a>
            <div class="lp-cta"><a class="btn btn-ghost btn-sm" href="#/login">Log in</a><a class="btn btn-accent btn-sm" href="#/signup">Sign up</a></div>
          </header>

          <section class="lp-split" id="lp-split" aria-label="Which would you pick?"></section>
        </div>

        <section class="lp-dark">
          <div class="lp-wrap">
            <h2 class="lp-h2 reveal">How it works</h2>
            <div class="lp-steps">
              ${step(1, "Log a meal", "Pick the place and say how it was: loved it, fine, or didn't like it.")}
              ${step(2, "Compare", "Answer a few quick “which did you prefer?” questions against places you've been.")}
              ${step(3, "See your list", "Every place gets a score out of 10 from where it lands in your ranking.")}
            </div>
          </div>
        </section>

        <section class="lp-wrap lp-section">
          <h2 class="lp-h2 reveal">Everything in one place</h2>
          <div class="lp-feats">
            ${feat(I.compass, "Discover", "Search by name, cuisine or neighbourhood, or browse every place on a map.", "wide")}
            ${feat(I.star, "Honest scores", "Scores come only from members' rankings. Nothing bought, nothing invented.", "dark")}
            ${feat(I.book, "Diary", "Every visit with the date, what you ordered and your notes.")}
            ${feat(I.bookmark, "Wishlist & lists", "Save places to try and group them into collections.")}
            ${feat(I.users, "Friends", "Follow people and see where they've been and want to go.")}
          </div>
        </section>

        <section class="lp-wrap lp-section lp-areas-sec">
          <div class="lp-areas-head reveal">
            <h2 class="lp-h2" style="margin:0"><span data-stat="places">400+</span> places across <span data-stat="areas">20+</span> neighbourhoods</h2>
            <p>Real listings from OpenStreetMap. Missing one? Add it in seconds.</p>
          </div>
          <div class="lp-areas reveal" id="lp-areas"></div>
        </section>

        <section class="lp-wrap">
          <div class="lp-final reveal">
            <h2>Start your food diary</h2>
            <p>Free, no ads. Takes 20 seconds.</p>
            <a class="btn lp-btn lp-btn-invert" href="#/signup">Sign up free</a>
          </div>
        </section>

        <footer class="lp-wrap lp-foot">
          <span><b>tastory</b> · Vijayawada</span>
          <span>Listings © <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap contributors</a></span>
        </footer>
      </div>`;
    startDemo();

    // In-page anchors without touching the hash router.
    $$("[data-scroll]").forEach((a) => a.addEventListener("click", (e) => {
      e.preventDefault();
      document.querySelector(a.getAttribute("href"))?.scrollIntoView({ behavior: "smooth", block: "start" });
    }));
    // Reveal sections as they scroll into view.
    const io = "IntersectionObserver" in window ? new IntersectionObserver((entries) => {
      entries.forEach((en) => { if (en.isIntersecting) { en.target.classList.add("in"); io.unobserve(en.target); } });
    }, { threshold: 0.15 }) : null;
    $$(".reveal").forEach((el) => (io ? io.observe(el) : el.classList.add("in")));
    fillPublicStats();
  }

  // Landing hero: a full-screen "this or that". Rank four dishes with the same
  // insertion method the app uses for restaurants. Dishes only, so no real
  // business gets a made-up score.
  function startDemo() {
    const root = $("#lp-split");
    if (!root) return;
    const dishes = [
      { name: "Chicken biryani", note: "Dum-cooked, with raita" },
      { name: "Masala dosa", note: "Chutney and sambar" },
      { name: "Pani puri", note: "Street-side, extra spicy" },
      { name: "Filter coffee", note: "Strong, in a steel tumbler" },
    ];
    const total = 5; // most comparisons four items can need
    let ranked, next, lo, hi, asked;
    const reset = () => { ranked = [dishes[0]]; next = 1; lo = 0; hi = 1; asked = 0; ask(); };
    const lines = (t) => t.split(" ").map((w) => `<span>${esc(w)}</span>`).join("");
    const bar = () => `
      <div class="sp-bar"><div class="sp-bar-inner">
        <div class="sp-steps">${Array.from({ length: total }, (_, i) => `<i class="${i < asked ? "on" : ""}"></i>`).join("")}</div>
        <span class="sp-bar-text">Tastory is a food diary for Vijayawada. You rank places by choosing between two.</span>
        <a class="sp-bar-cta" href="#/signup">Sign up free →</a>
      </div></div>`;
    const ask = () => {
      if (next >= dishes.length) return done();
      if (lo >= hi) { ranked.splice(lo, 0, dishes[next]); next++; lo = 0; hi = ranked.length; return ask(); }
      const mid = (lo + hi) >> 1;
      const a = dishes[next], b = ranked[mid];
      root.className = "lp-split";
      root.innerHTML = `
        <div class="sp-label">Which would you pick?</div>
        <button class="sp-side sp-light" data-pick="new"><span class="sp-name">${lines(a.name)}</span><span class="sp-note">${esc(a.note)}</span></button>
        <button class="sp-side sp-dark" data-pick="old"><span class="sp-name">${lines(b.name)}</span><span class="sp-note">${esc(b.note)}</span></button>
        <span class="sp-or" aria-hidden="true">or</span>
        ${bar()}`;
      let answered = false;
      $$("[data-pick]", root).forEach((btn) => btn.addEventListener("click", () => {
        if (answered) return;
        answered = true;
        asked++;
        root.classList.add(btn.dataset.pick === "new" ? "chose-light" : "chose-dark");
        setTimeout(() => {
          if (btn.dataset.pick === "new") hi = mid; else lo = mid + 1;
          ask();
        }, 420);
      }));
    };
    const done = () => {
      const n = ranked.length;
      root.className = "lp-split is-done";
      root.innerHTML = `
        <div class="sp-side sp-light sp-result">
          <div class="sp-result-inner">
            <div class="sp-kicker">Your ranking</div>
            <ol class="sp-list">${ranked.map((d, i) => {
              const score = n === 1 ? 10 : 10 - (i * 3.2) / (n - 1);
              return `<li style="--i:${i}"><span class="sp-n">${i + 1}</span><b>${esc(d.name)}</b><span class="sp-score">${score.toFixed(1)}</span></li>`;
            }).join("")}</ol>
            <button class="link-btn" id="sp-again" style="margin:18px 0 0">Try again</button>
          </div>
        </div>
        <div class="sp-side sp-dark sp-result">
          <div class="sp-result-inner">
            <div class="sp-kicker" style="color:#8a8a8a">That's Tastory</div>
            <h1 class="sp-headline">Now rank the places you actually eat.</h1>
            <p class="sp-copy"><b data-stat="places">400+</b> real places across <b data-stat="areas">20+</b> Vijayawada neighbourhoods. Free, no ads.</p>
            <div class="lp-actions" style="justify-content:flex-start"><a class="btn lp-btn lp-btn-invert" href="#/signup">Sign up free</a><a class="btn lp-btn lp-btn-ghost-dark" href="#/login">Log in</a></div>
          </div>
        </div>`;
      $("#sp-again").addEventListener("click", reset);
      fillPublicStats();
    };
    reset();
  }

  // Real counts and names for the public pages (no personal data).
  let publicStats = null;
  async function fillPublicStats() {
    try {
      publicStats = publicStats || (await (await fetch("/api/public/stats")).json());
    } catch { return; }
    $$('[data-stat="places"]').forEach((el) => (el.textContent = publicStats.places));
    $$('[data-stat="areas"]').forEach((el) => (el.textContent = publicStats.areas.length));
    $$('[data-stat="cuisines"]').forEach((el) => (el.textContent = publicStats.cuisines.length));
    const row = (items) => {
      const html = items.map((t, i) => `<span class="${i % 2 ? "outline" : ""}">${esc(t)}</span>`).join("");
      return html + html; // doubled for a seamless loop
    };
    if ($("#mq-1")) $("#mq-1").innerHTML = row(publicStats.areas.slice(0, 14));
    if ($("#mq-2")) $("#mq-2").innerHTML = row([...publicStats.cuisines, ...publicStats.areas.slice(14, 20)]);
    if ($("#lp-mq")) $("#lp-mq").innerHTML = row([...publicStats.areas.slice(0, 12), ...publicStats.cuisines]);
    if ($("#lp-cuisines")) $("#lp-cuisines").innerHTML = publicStats.cuisines.map((t) => `<span>${esc(t)}</span>`).join("");
    if ($("#lp-areas")) $("#lp-areas").innerHTML = publicStats.areas.map((t) => `<a href="#/signup" class="lp-area">${esc(t)}</a>`).join("");
  }
  const fillAuthPanel = fillPublicStats;

  async function enterApp(me, hash) {
    state.me = me;
    document.body.classList.remove("signed-out");
    $("#me-chip").innerHTML = `${avatar(state.me)}<span><b>${esc(state.me.name)}</b><small>@${esc(state.me.handle)}</small></span>`;
    if (hash && location.hash !== hash) location.hash = hash; // hashchange renders
    else render();
  }

  async function viewWelcome(el) {
    const people = await api("/users");
    el.innerHTML = `
      <section class="welcome">
        <div class="eyebrow">Welcome, ${esc(firstName(state.me.name))}</div>
        <h1 class="h1" style="margin:8px 0 10px">Follow a few people</h1>
        <p class="sub" style="margin:0 0 24px;max-width:560px">Their visits and wishlists fill your feed. These are built-in sample profiles, so you can see how the social side works before your friends join.</p>
        <div class="panel">${people.map((p) => `
          <div class="person">
            ${avatar(p, "md")}
            <div class="person-info"><b>${esc(p.name)}${sampleTag(p)}</b><span>${esc(p.bio || "@" + p.handle)}</span></div>
            <button class="btn btn-sm ${p.following ? "" : "btn-accent"}" data-follow="${p.id}" data-on="${p.following}">${p.following ? "Following" : "Follow"}</button>
          </div>`).join("")}</div>
        <div class="actions" style="margin-top:22px"><a class="btn btn-accent" href="#/">Continue to Tastory</a><a class="btn btn-ghost" href="#/discover">Skip and explore</a></div>
      </section>`;
  }

  // ---------- Boot ----------
  async function boot() {
    window.addEventListener("hashchange", () => { render(); window.scrollTo({ top: 0, behavior: "instant" }); });
    const res = await fetch("/api/me");
    if (res.status === 401) { renderPublic(); return; }
    if (!res.ok) throw new Error(`Server error (${res.status})`);
    await enterApp(await res.json());
  }
  boot().catch((err) => { $("#view").innerHTML = empty(I.close, "Can't reach Tastory", err.message, ""); });
})();
