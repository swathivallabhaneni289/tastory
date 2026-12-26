// Command osmimport turns an OpenStreetMap Overpass export of Vijayawada
// eateries into Tastory's seed file (seed/vijayawada.json).
//
// Fetch the input (free, no key):
//
//	curl -s --data-urlencode 'data=[out:json][timeout:90];(nwr["amenity"~"^(restaurant|cafe|fast_food|ice_cream|food_court|bar|pub|biergarten)$"]["name"](16.44,80.55,16.60,80.76);nwr["shop"~"^(bakery|confectionery|pastry|sweets)$"]["name"](16.44,80.55,16.60,80.76););out center tags;' \
//	  https://overpass-api.de/api/interpreter -o vja.json
//	curl -s --data-urlencode 'data=[out:json][timeout:60];(node["place"~"^(suburb|neighbourhood|quarter|village)$"]["name"](16.44,80.55,16.60,80.76););out;' \
//	  https://overpass-api.de/api/interpreter -o places.json
//	go run ./cmd/osmimport vja.json places.json > seed/vijayawada.json
//
// Data © OpenStreetMap contributors, available under the ODbL.
package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"
)

type element struct {
	Type   string                      `json:"type"`
	ID     int64                       `json:"id"`
	Lat    float64                     `json:"lat"`
	Lon    float64                     `json:"lon"`
	Center *struct{ Lat, Lon float64 } `json:"center"`
	Tags   map[string]string           `json:"tags"`
}

type out struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Cuisine     string   `json:"cuisine"`
	Kind        string   `json:"kind"`
	Area        string   `json:"area"`
	City        string   `json:"city"`
	Lat         float64  `json:"lat"`
	Lng         float64  `json:"lng"`
	Image       string   `json:"image"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
	// CuisineInferred is true when OSM has no cuisine tag and the category
	// was derived from the name or venue type.
	CuisineInferred bool   `json:"cuisineInferred"`
	Hours           string `json:"hours"`
	Address         string `json:"address"`
	Phone           string `json:"phone,omitempty"`
	Website         string `json:"website,omitempty"`
	OSM             string `json:"osm"`
}

type area struct {
	Name     string
	Lat, Lng float64
}

// majorAreas are the neighbourhoods used for grouping. Their coordinates come
// from OpenStreetMap place nodes (the second input file), never typed by hand.
var majorAreas = map[string]string{ // OSM name -> display name
	"1 Town": "One Town", "Ajit Singh Nagar": "", "Auto Nagar": "", "Bhavanipuram": "", "Chittinagar": "",
	"Enikepadu": "", "Gandhi Nagar": "", "Gollapudi": "", "Governorpeta": "", "Gunadala": "", "Gurunanak Nagar": "",
	"Kanuru": "", "Kothapeta": "", "Krishna Lanka": "", "Labbipet": "", "Machavaram": "", "Moghalraja Puram": "",
	"Nunna": "", "Patamata": "", "Payakapuram": "", "Penamaluru": "", "Poranki": "", "Prasadampadu": "",
	"Ramavarappadu": "", "Satyanarayana Puram": "", "Suryaraopeta": "", "Vidhyadharapuram": "", "Yanamalakuduru": "",
	"Benz Circle": "", "Siddhartha Nagar": "",
}

var areas []area

func loadAreas(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var in struct{ Elements []element }
	if err := json.Unmarshal(b, &in); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, e := range in.Elements {
		name := e.Tags["name"]
		disp, ok := majorAreas[name]
		if !ok || seen[name] || southOfRiver(e.Lat, e.Lon) {
			continue
		}
		seen[name] = true
		if disp == "" {
			disp = name
		}
		areas = append(areas, area{disp, e.Lat, e.Lon})
	}
	if len(areas) < 10 {
		return fmt.Errorf("only %d neighbourhoods found in %s", len(areas), path)
	}
	return nil
}

var (
	// Names that don't identify a specific place.
	generic  = regexp.MustCompile(`(?i)^(restaurant|restorant|cafe|canteen|tiffins?|tiffin (centre|center|spot)|fast food( cent(er|re)| unit)?|tea (shop|point|coffee)|coffee (shop|cup)|chat( point| and drink)?|pani puri|chicken shop|ice cream (point|shop)|halim|haleem|catering stall|juice.*|fresh.*juice|fruit.*juice|coconut.*|sugar ?can.*|family restaurant|food in|old toll gate road|m\.?k\.?r complex|raj towers|bernard floods|party place|good morning|seven days|barbeque|tea coffee|coff|brew|harsha|ramu|syed|tuba|alfa|k hotel|bakery|bakers?|sweets?( shop)?|cake shop|bar|hotel|mess|dhaba|food court|snacks?|ice ?creams?)$`)
	skipKind = regexp.MustCompile(`(?i)juice|frozen_yogurt|beef|coconut|sugar ?cane|catering|recreational|chicken shop|chiken center|bajji punugu bandi|anna canteen`)

	reDessert  = regexp.MustCompile(`(?i)ice ?cream|falooda|faludha|sweet|kova|bakery|bake|waffle|chocolate|baskin|ibaco|cream stone|gelato|milk ?shake|thick ?shake|froffles|dessert|badam milk|roll over|iceberg|kingdom ice|yaminer|amul|mittai`)
	reCafe     = regexp.MustCompile(`(?i)coffee|caf[eé]|caff|brew|chai|\btea\b|starbucks|irani`)
	reItalian  = regexp.MustCompile(`(?i)pizza|domino|mamamiya|italian|velvet crust`)
	reChinese  = regexp.MustCompile(`(?i)chin(e|a)se|chainese|manchurian|noodle|nan ?king|momo|wok`)
	reJapanese = regexp.MustCompile(`(?i)sushi|japanese|ramen`)
	reKorean   = regexp.MustCompile(`(?i)korean`)
	reMexican  = regexp.MustCompile(`(?i)mexican|taco|burrito`)
	reFast     = regexp.MustCompile(`(?i)\bkfc\b|mcdonald|burger|subway|sandwich|shakes|fried chicken|bfc|frankie|tibbs`)
	reStreet   = regexp.MustCompile(`(?i)chat|chaat|pani ?puri|bajji|punugu|samosa|pav bhaji|ragada|hot chips|shawarma|shavarma|khichdi|kichidi|fast ?food|food ?(junction|plaza|hub|corner|on wheel)|pulka|curry point|curries point|curry shop`)
	reBiryani  = regexp.MustCompile(`(?i)biryani|biriyani|briyani|mandi|paradise|bawarchi|kalyani`)
	reTiffin   = regexp.MustCompile(`(?i)tiffin|tiffen|tiffine|idly|idli|dosa|breakfast|mess\b|bhavan|bhawan|vilas|filter coffee`)
)

var images = map[string][]string{
	"Indian":      {"1585937421612-70a008356fbe", "1596797038530-2c107229654b", "1565557623262-b51c2513a641", "1630383249896-424e482df921"},
	"Biryani":     {"1563379091339-03b21ab4a4f8", "1589302168068-964664d93dc0", "1631515243349-e0cb75fb8d3a"},
	"Italian":     {"1565299624946-b28f40a0ae38", "1574071318508-1cdbab80d002", "1621996346565-e3dbc646d9a9"},
	"Chinese":     {"1525755662778-989d0524087e", "1512058564366-18510be2db19", "1563245372-f21724e3856d"},
	"Japanese":    {"1579871494447-9811cf80d66c", "1569718212165-3a8278d5f624"},
	"Korean":      {"1590846406792-0adc7f938f1d", "1617093727343-374698b1b08d"},
	"Mexican":     {"1565299585323-38d6b0865b47", "1551504734-5ee1c4a1479b"},
	"Cafes":       {"1501339847302-ac426a4a7cbb", "1495474472287-4d71bcdd2085", "1534422298391-e4f8c172dddb", "1559339352-11d035aa65de"},
	"Street Food": {"1601050690597-df0568f70950", "1606491956689-2ea866880c84", "1603133872878-684f208fb84b"},
	"Desserts":    {"1488477181946-6428a0291777", "1567188040759-fb8a883dc6d8", "1551024601-bec78aea704b"},
	"Fast Food":   {"1550547660-d9450f859349", "1546069901-ba9599a7e63c"},
	"Bars":        {"1514933651103-005eec06c04b", "1559339352-11d035aa65de"},
}

func classify(name, cuisine, amenity, shop string) (string, []string) {
	s := name + " " + strings.ReplaceAll(cuisine, ";", " ")
	var tags []string
	switch {
	case shop == "bakery" || shop == "pastry":
		return "Desserts", append(tags, "Bakery")
	case shop == "confectionery" || shop == "sweets":
		return "Desserts", append(tags, "Sweet shop")
	case amenity == "bar" || amenity == "pub" || amenity == "biergarten":
		return "Bars", tags
	case amenity == "cafe" && regexp.MustCompile(`(?i)caf[eé]|coffee`).MatchString(name):
		return "Cafes", tags
	case amenity == "ice_cream" || reDessert.MatchString(s):
		return "Desserts", tags
	case reJapanese.MatchString(name):
		return "Japanese", tags
	case reKorean.MatchString(name):
		return "Korean", tags
	case reMexican.MatchString(name):
		return "Mexican", tags
	case reBiryani.MatchString(name):
		if strings.Contains(strings.ToLower(name), "mandi") {
			tags = append(tags, "Arabian mandi")
		}
		return "Biryani", tags
	case reTiffin.MatchString(s) && !reCafe.MatchString(name):
		return "Indian", append(tags, "Tiffin & breakfast")
	case reItalian.MatchString(name) || (cuisine == "pizza" && !reCafe.MatchString(name)):
		return "Italian", append(tags, "Pizza")
	case reChinese.MatchString(name):
		return "Chinese", tags
	case reFast.MatchString(s):
		return "Fast Food", tags
	case amenity == "cafe" || reCafe.MatchString(name):
		return "Cafes", tags
	case reStreet.MatchString(name) || amenity == "fast_food":
		return "Street Food", tags
	}
	if strings.Contains(cuisine, "barbecue") || strings.Contains(strings.ToLower(name), "barbeque") || strings.Contains(strings.ToLower(name), "grill") {
		tags = append(tags, "Barbecue")
	}
	if strings.Contains(cuisine, "regional") || strings.Contains(cuisine, "rayalaseema") || regexp.MustCompile(`(?i)andhra|ruchulu|bhoj|kodi|karam|telugu|attarillu|podh?arillu`).MatchString(name) {
		tags = append(tags, "Andhra")
	}
	if regexp.MustCompile(`(?i)dhaba|dabha|punjabi`).MatchString(name) {
		tags = append(tags, "North Indian")
	}
	return "Indian", tags
}

func nearest(lat, lng float64) (string, float64) {
	best, bd := "", math.MaxFloat64
	for _, a := range areas {
		dy := (lat - a.Lat) * 111
		dx := (lng - a.Lng) * 111 * math.Cos(lat*math.Pi/180)
		if d := math.Hypot(dx, dy); d < bd {
			best, bd = a.Name, d
		}
	}
	return best, bd
}

func titleCase(s string) string {
	if strings.ToLower(s) != s {
		return s // has capitals already (e.g. KFC): trust it
	}
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

func pick(list []string, key string) string {
	h := fnv.New32a()
	h.Write([]byte(key))
	return "https://images.unsplash.com/photo-" + list[int(h.Sum32())%len(list)] + "?auto=format&fit=crop&w=1200&q=80"
}

var kindLabel = map[string]string{
	"restaurant": "restaurant", "cafe": "café", "fast_food": "quick-service spot", "ice_cream": "ice cream parlour",
	"food_court": "food court", "bar": "bar", "pub": "pub", "biergarten": "beer garden",
	"bakery": "bakery", "pastry": "pastry shop", "confectionery": "sweet shop", "sweets": "sweet shop",
}

// southOfRiver approximates the Krishna's course: Vijayawada is on the north bank.
func southOfRiver(lat, lng float64) bool {
	if lng >= 80.605 {
		return lat < 16.506-(lng-80.605)*0.45
	}
	return lat < 16.506+(80.605-lng)*0.4
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: osmimport eateries.json places.json > seed/vijayawada.json")
		os.Exit(2)
	}
	if err := loadAreas(os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var in struct{ Elements []element }
	if err := json.Unmarshal(b, &in); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	seen := map[string][][2]float64{}
	var res []out
	for _, e := range in.Elements {
		t := e.Tags
		name := strings.TrimSpace(t["name"])
		lat, lng := e.Lat, e.Lon
		if e.Center != nil {
			lat, lng = e.Center.Lat, e.Center.Lon
		}
		addr := strings.ToLower(t["addr:street"] + " " + t["addr:suburb"] + " " + t["addr:city"] + " " + name)
		switch {
		case name == "" || len(name) < 3 || generic.MatchString(name):
			continue
		case t["shop"] == "dairy" || (t["shop"] != "" && !regexp.MustCompile(`^(bakery|confectionery|pastry|sweets)$`).MatchString(t["shop"])):
			continue // milk booths and other shops aren't places to eat
		case skipKind.MatchString(t["cuisine"]) || skipKind.MatchString(name):
			continue
		case strings.Contains(addr, "tadepal") || strings.Contains(addr, "tadeppal") || strings.Contains(addr, "kunchanapalli") || strings.Contains(addr, "nidamanuru"):
			continue // across the river / outside city limits
		case southOfRiver(lat, lng): // Tadepalli, Mangalagiri: not Vijayawada
			continue
		}
		// Keep every branch of a chain, but drop duplicate pins of the same
		// place (same name within ~150 m).
		key := regexp.MustCompile(`[^a-z0-9]`).ReplaceAllString(strings.ToLower(name), "")
		dup := false
		for _, p := range seen[key] {
			if math.Hypot((lat-p[0])*111, (lng-p[1])*111*math.Cos(lat*math.Pi/180)) < 0.15 {
				dup = true
			}
		}
		if dup {
			continue
		}
		seen[key] = append(seen[key], [2]float64{lat, lng})

		ar, dist := nearest(lat, lng)
		if dist > 3.5 {
			continue
		}
		name = titleCase(name)
		cuisine, tags := classify(name, t["cuisine"], t["amenity"], t["shop"])
		kindKey := t["amenity"]
		if kindKey == "" {
			kindKey = t["shop"]
		}
		kind := kindLabel[kindKey]
		if kind == "" {
			kind = "place to eat"
		}
		// Describe only what the listing states: its type, place and any cuisine tag.
		desc := fmt.Sprintf("%s in %s, Vijayawada.", strings.ToUpper(kind[:1])+kind[1:], ar)
		if c := strings.TrimSpace(t["cuisine"]); c != "" {
			desc += " OpenStreetMap lists its cuisine as " + humanList(c) + "."
		}
		var addrParts []string
		for _, k := range []string{"addr:housenumber", "addr:street", "addr:suburb"} {
			if v := strings.TrimSpace(t[k]); v != "" {
				addrParts = append(addrParts, v)
			}
		}
		if tags == nil {
			tags = []string{}
		}
		res = append(res, out{
			ID:   fmt.Sprintf("osm-%s%d", e.Type[:1], e.ID), // stable across re-imports
			Name: name, Cuisine: cuisine, Kind: kindKey, Area: ar, City: "Vijayawada",
			Lat: math.Round(lat*1e5) / 1e5, Lng: math.Round(lng*1e5) / 1e5,
			Image: pick(images[cuisine], name), Tags: tags, Description: desc,
			CuisineInferred: strings.TrimSpace(t["cuisine"]) == "" && t["shop"] == "" && t["amenity"] != "ice_cream" && t["amenity"] != "bar" && t["amenity"] != "pub",
			Hours:           t["opening_hours"], Address: strings.Join(addrParts, ", "),
			Phone: firstNonEmpty(t["phone"], t["contact:phone"]), Website: firstNonEmpty(t["website"], t["contact:website"]),
			OSM: fmt.Sprintf("https://www.openstreetmap.org/%s/%d", e.Type, e.ID),
		})
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].Name != res[j].Name {
			return res[i].Name < res[j].Name
		}
		return res[i].Area < res[j].Area
	})
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(map[string]any{
		"source":      "OpenStreetMap via Overpass API",
		"license":     "Data © OpenStreetMap contributors, ODbL 1.0 (https://opendatacommons.org/licenses/odbl/)",
		"restaurants": res,
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	counts := map[string]int{}
	for _, r := range res {
		counts[r.Cuisine]++
	}
	fmt.Fprintf(os.Stderr, "%d places: %v\n", len(res), counts)
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

// humanList turns "pizza;burger;coffee_shop" into "pizza, burger and coffee shop".
func humanList(tag string) string {
	var parts []string
	for _, p := range strings.FieldsFunc(tag, func(r rune) bool { return r == ';' || r == ',' }) {
		p = strings.TrimSpace(strings.ReplaceAll(p, "_", " "))
		if p != "" {
			parts = append(parts, strings.ToLower(p))
		}
	}
	switch len(parts) {
	case 0:
		return tag
	case 1:
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}
