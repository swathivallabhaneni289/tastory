package main

import "time"

// CurrentUserID is the signed-in demo user for the MVP.
const CurrentUserID = "u1"

func img(id string) string {
	return "https://images.unsplash.com/photo-" + id + "?auto=format&fit=crop&w=1200&q=80"
}

// seedData returns the launch dataset. Restaurant names are fictional;
// neighbourhoods and coordinates are real places in Vijayawada.
func seedData() Data {
	rs := []Restaurant{
		{ID: "r1", Name: "Krishna Tiffin Room", Cuisine: "Indian", Area: "Governorpet", Price: 1, Rating: 8.9, Lat: 16.5132, Lng: 80.6238, Image: img("1630383249896-424e482df921"), Tags: []string{"Breakfast", "Hidden gem", "Vegetarian"}, Description: "A 6 a.m. institution where the dosa tawa never cools. Crisp pesarattu, ghee-soaked idli and filter coffee poured from a height.", Signature: []string{"Pesarattu Upma", "Ghee Karam Idli", "Filter Coffee"}, Hours: "6:00 – 11:30, 16:30 – 21:30"},
		{ID: "r2", Name: "Kaaram & Co.", Cuisine: "Indian", Area: "Labbipet", Price: 2, Rating: 9.2, Lat: 16.5041, Lng: 80.6452, Image: img("1596797038530-2c107229654b"), Tags: []string{"Andhra meals", "Spicy", "Lunch"}, Description: "Unapologetically fiery Andhra meals on banana leaf. The gongura mutton has a cult following and the ulavacharu is worth the trip alone.", Signature: []string{"Gongura Mutton", "Ulavacharu", "Andhra Full Meals"}, Hours: "12:00 – 16:00, 19:00 – 23:00"},
		{ID: "r3", Name: "Durga Ghat Biryani House", Cuisine: "Indian", Area: "One Town", Price: 2, Rating: 9.0, Lat: 16.5176, Lng: 80.6101, Image: img("1563379091339-03b21ab4a4f8"), Tags: []string{"Biryani", "Late night", "Classic"}, Description: "Dum biryani sealed in copper handis since the eighties. Come hungry, come late, and order the fry-piece biryani.", Signature: []string{"Chicken Dum Biryani", "Fry Piece Biryani", "Mirchi ka Salan"}, Hours: "11:30 – 1:00"},
		{ID: "r4", Name: "Nawabi Handi", Cuisine: "Indian", Area: "Benz Circle", Price: 3, Rating: 8.6, Lat: 16.4996, Lng: 80.6562, Image: img("1589302168068-964664d93dc0"), Tags: []string{"Biryani", "Family", "Mughlai"}, Description: "Slow-cooked Mughlai fare with a generous hand on saffron. Their mutton biryani comes with a raita you'll want to drink.", Signature: []string{"Mutton Dum Biryani", "Galouti Kebab", "Double ka Meetha"}, Hours: "12:00 – 23:30"},
		{ID: "r5", Name: "Bezawada Spice Co.", Cuisine: "Indian", Area: "Patamata", Price: 2, Rating: 8.4, Lat: 16.4931, Lng: 80.6641, Image: img("1585937421612-70a008356fbe"), Tags: []string{"Curries", "Biryani", "Group dinner"}, Description: "Modern Andhra kitchen with a tight menu of curries and a smoky Ulavacharu chicken biryani that started as a weekend special.", Signature: []string{"Ulavacharu Chicken Biryani", "Natu Kodi Pulusu", "Royyala Iguru"}, Hours: "12:00 – 15:30, 19:00 – 23:00"},
		{ID: "r6", Name: "Trattoria Riva", Cuisine: "Italian", Area: "Benz Circle", Price: 3, Rating: 8.7, Lat: 16.4988, Lng: 80.6575, Image: img("1565299624946-b28f40a0ae38"), Tags: []string{"Wood-fired", "Date night", "Wine"}, Description: "A wood-fired oven, hand-stretched dough and a short list of pastas made each morning. Ask for the corner table by the oven.", Signature: []string{"Margherita DOP", "Cacio e Pepe", "Tiramisu"}, Hours: "12:30 – 15:30, 19:00 – 23:30"},
		{ID: "r7", Name: "Basilico", Cuisine: "Italian", Area: "Moghalrajpuram", Price: 3, Rating: 8.1, Lat: 16.5087, Lng: 80.6508, Image: img("1621996346565-e3dbc646d9a9"), Tags: []string{"Pasta", "Quiet", "Vegetarian friendly"}, Description: "A calm, plant-filled room serving fresh pasta and generous salads. The pesto is made with local basil grown on their terrace.", Signature: []string{"Pesto Trofie", "Burrata Salad", "Panna Cotta"}, Hours: "12:00 – 22:30"},
		{ID: "r8", Name: "Red Lantern Wok", Cuisine: "Chinese", Area: "MG Road", Price: 2, Rating: 8.0, Lat: 16.5068, Lng: 80.6398, Image: img("1525755662778-989d0524087e"), Tags: []string{"Noodles", "Comfort", "Quick bite"}, Description: "Indo-Chinese done right: smoky wok hei, sticky chilli garlic noodles and a dragon chicken that disappears fast.", Signature: []string{"Chilli Garlic Noodles", "Dragon Chicken", "Hot & Sour Soup"}, Hours: "12:00 – 23:00"},
		{ID: "r9", Name: "Jade Courtyard", Cuisine: "Chinese", Area: "Gunadala", Price: 3, Rating: 7.8, Lat: 16.5212, Lng: 80.6618, Image: img("1512058564366-18510be2db19"), Tags: []string{"Dim sum", "Family", "Weekend"}, Description: "Cantonese-leaning menu with hand-pleated dim sum on weekends and a fried rice that's quietly excellent.", Signature: []string{"Crystal Prawn Dumplings", "Wok Tossed Fried Rice", "Honey Chilli Lotus Stem"}, Hours: "12:00 – 15:00, 19:00 – 23:00"},
		{ID: "r10", Name: "Komorebi", Cuisine: "Japanese", Area: "Benz Circle", Price: 4, Rating: 9.1, Lat: 16.5003, Lng: 80.6549, Image: img("1579871494447-9811cf80d66c"), Tags: []string{"Omakase", "Date night", "Special occasion"}, Description: "An eight-seat counter with a nightly omakase. The chef sources fish from the Machilipatnam coast and ages it in-house.", Signature: []string{"Chef's Omakase", "Seared Salmon Nigiri", "Yuzu Sorbet"}, Hours: "19:00 – 23:00 (closed Mon)"},
		{ID: "r11", Name: "Ramen Yatai", Cuisine: "Japanese", Area: "Labbipet", Price: 2, Rating: 8.3, Lat: 16.5051, Lng: 80.6441, Image: img("1569718212165-3a8278d5f624"), Tags: []string{"Ramen", "Hidden gem", "Solo dining"}, Description: "A tiny ramen bar with a 14-hour chicken paitan broth. Six stools, one menu card, always a short queue.", Signature: []string{"Chicken Paitan Ramen", "Spicy Miso Ramen", "Gyoza"}, Hours: "12:00 – 15:00, 18:30 – 22:30"},
		{ID: "r12", Name: "Seoul Table", Cuisine: "Korean", Area: "Patamata", Price: 3, Rating: 8.5, Lat: 16.4942, Lng: 80.6628, Image: img("1590846406792-0adc7f938f1d"), Tags: []string{"Bibimbap", "K-food", "Groups"}, Description: "Sizzling stone-pot bibimbap, house kimchi fermented for three weeks and a soju list that runs longer than the menu.", Signature: []string{"Dolsot Bibimbap", "Kimchi Jjigae", "Korean Fried Chicken"}, Hours: "12:00 – 23:00"},
		{ID: "r13", Name: "Gochu House", Cuisine: "Korean", Area: "MG Road", Price: 3, Rating: 8.2, Lat: 16.5074, Lng: 80.6381, Image: img("1617093727343-374698b1b08d"), Tags: []string{"BBQ", "Groups", "Late night"}, Description: "Table-top grills, unlimited banchan and loud playlists. Perfect for birthdays and big groups.", Signature: []string{"Samgyeopsal", "Bulgogi", "Tteokbokki"}, Hours: "17:00 – 0:30"},
		{ID: "r14", Name: "Casa Maíz", Cuisine: "Mexican", Area: "Moghalrajpuram", Price: 2, Rating: 8.0, Lat: 16.5096, Lng: 80.6522, Image: img("1565299585323-38d6b0865b47"), Tags: []string{"Tacos", "Casual", "Cocktails"}, Description: "Tortillas pressed to order, slow-braised fillings and a salsa bar with a habanero sauce that earns its warning label.", Signature: []string{"Birria Tacos", "Elote", "Churros"}, Hours: "12:00 – 23:30"},
		{ID: "r15", Name: "Taco Tuk Tuk", Cuisine: "Mexican", Area: "Gunadala", Price: 1, Rating: 7.9, Lat: 16.5203, Lng: 80.6634, Image: img("1551504734-5ee1c4a1479b"), Tags: []string{"Street style", "Hidden gem", "Late night"}, Description: "A converted auto-rickshaw serving paneer and chicken tikka tacos. Fusion that actually works.", Signature: []string{"Tikka Tacos", "Loaded Nachos", "Mango Salsa Quesadilla"}, Hours: "18:00 – 1:00"},
		{ID: "r16", Name: "Riverside Roast", Cuisine: "Cafes", Area: "Bhavanipuram", Price: 2, Rating: 8.8, Lat: 16.5302, Lng: 80.5951, Image: img("1501339847302-ac426a4a7cbb"), Tags: []string{"Coffee", "Brunch", "River view"}, Description: "Single-origin pour-overs with a view of the Krishna. The sourdough is baked in the back every morning.", Signature: []string{"Araku Pour Over", "Avocado Sourdough", "Cardamom Bun"}, Hours: "7:30 – 22:00"},
		{ID: "r17", Name: "Third Wave Bezawada", Cuisine: "Cafes", Area: "MG Road", Price: 2, Rating: 8.4, Lat: 16.5062, Lng: 80.6412, Image: img("1495474472287-4d71bcdd2085"), Tags: []string{"Coffee", "Work friendly", "Quiet"}, Description: "Laptop-friendly roastery with fast Wi-Fi, strong cold brew and an excellent almond croissant.", Signature: []string{"Cold Brew Tonic", "Almond Croissant", "Flat White"}, Hours: "8:00 – 22:30"},
		{ID: "r18", Name: "Brunch Club 520", Cuisine: "Cafes", Area: "Benz Circle", Price: 2, Rating: 8.6, Lat: 16.4981, Lng: 80.6551, Image: img("1567620905732-2d1ec7ab7445"), Tags: []string{"Brunch", "Weekend", "Pancakes"}, Description: "All-day brunch with towering soufflé pancakes, shakshuka and a weekend line that starts at 9.", Signature: []string{"Soufflé Pancakes", "Shakshuka", "Masala Chai Latte"}, Hours: "8:00 – 17:00"},
		{ID: "r19", Name: "Eat Street Chaat Corner", Cuisine: "Street Food", Area: "Governorpet", Price: 1, Rating: 8.7, Lat: 16.5141, Lng: 80.6252, Image: img("1601050690597-df0568f70950"), Tags: []string{"Chaat", "Evening", "Vegetarian"}, Description: "The evening crowd knows: pani puri with tangy mint water, crisp samosas and a masala mirchi bajji that bites back.", Signature: []string{"Pani Puri", "Mirchi Bajji", "Samosa Chaat"}, Hours: "16:30 – 22:30"},
		{ID: "r20", Name: "Punugulu Point", Cuisine: "Street Food", Area: "Gandhinagar", Price: 1, Rating: 8.5, Lat: 16.5158, Lng: 80.6292, Image: img("1606491956689-2ea866880c84"), Tags: []string{"Snacks", "Hidden gem", "Cheap eats"}, Description: "Golden punugulu fried to order with peanut chutney. Twenty rupees, zero regrets.", Signature: []string{"Punugulu", "Egg Bonda", "Allam Pachadi"}, Hours: "6:30 – 10:30, 16:00 – 21:00"},
		{ID: "r21", Name: "Kova & Co.", Cuisine: "Desserts", Area: "One Town", Price: 1, Rating: 8.8, Lat: 16.5188, Lng: 80.6112, Image: img("1488477181946-6428a0291777"), Tags: []string{"Sweets", "Classic", "Takeaway"}, Description: "Third-generation sweet shop. Their palakova and bobbatlu sell out before sunset on festival days.", Signature: []string{"Palakova", "Bobbatlu", "Kaju Barfi"}, Hours: "9:00 – 22:00"},
		{ID: "r22", Name: "Midnight Gelato", Cuisine: "Desserts", Area: "Patamata", Price: 2, Rating: 8.3, Lat: 16.4925, Lng: 80.6655, Image: img("1567188040759-fb8a883dc6d8"), Tags: []string{"Gelato", "Late night", "Date night"}, Description: "Small-batch gelato churned daily with flavours like filter coffee, sitaphal and salted jaggery.", Signature: []string{"Sitaphal Gelato", "Filter Coffee Gelato", "Salted Jaggery"}, Hours: "13:00 – 1:00"},
		{ID: "r23", Name: "The Ember Room", Cuisine: "Indian", Area: "Kanuru", Price: 4, Rating: 9.0, Lat: 16.4852, Lng: 80.6928, Image: img("1414235077428-338989a2e8c0"), Tags: []string{"Fine dining", "Tasting menu", "Special occasion"}, Description: "A seasonal tasting menu reimagining coastal Andhra produce over open fire. The best table in the city for a celebration.", Signature: []string{"Seven-course Tasting", "Charred Prawns with Gongura", "Jaggery Crème Brûlée"}, Hours: "19:00 – 23:30"},
	}
	for i := range rs {
		rs[i].City = "Vijayawada"
	}

	users := []User{
		{ID: "u1", Name: "Ananya Rao", Handle: "ananya", Bio: "Chasing the perfect pesarattu across Vijayawada.", Color: "#d08a4a"},
		{ID: "u2", Name: "Karthik Reddy", Handle: "karthik.eats", Bio: "Biryani purist. Will drive 30 km for a good mirchi ka salan.", Color: "#7a8cc9"},
		{ID: "u3", Name: "Meghana Chowdary", Handle: "meghana", Bio: "Coffee, brunch and anything with sourdough.", Color: "#b77ab8"},
		{ID: "u4", Name: "Rahul Varma", Handle: "rahulv", Bio: "Ramen nerd and late-night snacker.", Color: "#5fa98a"},
		{ID: "u5", Name: "Divya Sri", Handle: "divyasri", Bio: "Dessert first. Always.", Color: "#c96a6a"},
		{ID: "u6", Name: "Sai Teja", Handle: "saiteja", Bio: "Street food scout. If it's fried, I've tried it.", Color: "#c2a84f"},
		{ID: "u7", Name: "Priya Lakshmi", Handle: "priyal", Bio: "Planning every weekend around a new restaurant.", Color: "#4f9fc2"},
	}

	now := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	ago := func(days int) (string, time.Time) {
		t := now.AddDate(0, 0, -days)
		return t.Format("2006-01-02"), t
	}
	seq := 0
	var visits []Visit
	add := func(user, rest string, days int, sent, review string, dishes ...string) {
		seq++
		d, t := ago(days)
		visits = append(visits, Visit{ID: "v" + itoa(seq), UserID: user, RestaurantID: rest, Date: d, Sentiment: sent, Review: review, Dishes: dishes, CreatedAt: t})
	}

	// Signed-in user's diary.
	add("u1", "r1", 2, "loved", "Pesarattu upma at 7 a.m. with filter coffee. This is what Sunday mornings should taste like.", "Pesarattu Upma", "Filter Coffee")
	add("u1", "r2", 6, "loved", "The gongura mutton is as good as everyone says. Bring tissues, it's spicy.", "Gongura Mutton", "Ulavacharu")
	add("u1", "r6", 11, "loved", "Blistered crust, great tomatoes. Cacio e pepe was a touch salty.", "Margherita DOP", "Cacio e Pepe")
	add("u1", "r17", 15, "fine", "Solid coffee, good place to work. Croissant was a day old.", "Flat White")
	add("u1", "r8", 21, "fine", "Comforting noodles, nothing life changing.", "Chilli Garlic Noodles")
	add("u1", "r9", 30, "disliked", "Dumplings were gummy and the service was slow on a Sunday.", "Crystal Prawn Dumplings")

	// Friends' activity.
	add("u2", "r3", 1, "loved", "Fry-piece biryani at midnight. Nothing in this city comes close.", "Fry Piece Biryani")
	add("u2", "r4", 4, "fine", "Great raita, biryani was a little dry this time.", "Mutton Dum Biryani")
	add("u2", "r5", 9, "loved", "Ulavacharu biryani is a genius idea. Smoky and deep.", "Ulavacharu Chicken Biryani")
	add("u2", "r2", 13, "loved", "Andhra meals done with real heat.", "Andhra Full Meals")
	add("u3", "r16", 1, "loved", "Pour over with a river view at sunrise. Unbeatable.", "Araku Pour Over", "Cardamom Bun")
	add("u3", "r18", 3, "loved", "Soufflé pancakes wobble like they should. Go before 9.", "Soufflé Pancakes")
	add("u3", "r17", 8, "fine", "Fine for work, coffee is a bit acidic.", "Cold Brew Tonic")
	add("u3", "r7", 16, "loved", "Pesto trofie that tastes like a terrace garden.", "Pesto Trofie")
	add("u4", "r11", 2, "loved", "That paitan broth is silky. Best ramen between Hyderabad and Chennai.", "Chicken Paitan Ramen", "Gyoza")
	add("u4", "r10", 5, "loved", "Omakase was a revelation. The aged fish is next-level.", "Chef's Omakase")
	add("u4", "r13", 12, "fine", "Fun night, meat quality was average.", "Samgyeopsal")
	add("u4", "r15", 18, "loved", "Tikka tacos from an auto. Bezawada fusion at its best.", "Tikka Tacos")
	add("u5", "r22", 1, "loved", "Sitaphal gelato tastes exactly like the fruit. Obsessed.", "Sitaphal Gelato")
	add("u5", "r21", 6, "loved", "Palakova that melts instantly. Took home two boxes.", "Palakova")
	add("u5", "r6", 10, "loved", "Tiramisu alone is worth the visit.", "Tiramisu")
	add("u5", "r14", 20, "fine", "Churros were great, tacos were okay.", "Churros")
	add("u6", "r19", 2, "loved", "Pani puri with real tang. The mirchi bajji will humble you.", "Pani Puri", "Mirchi Bajji")
	add("u6", "r20", 7, "loved", "Twenty rupees of happiness.", "Punugulu")
	add("u7", "r23", 3, "loved", "Seven courses, not one miss. The charred prawns with gongura are unforgettable.", "Seven-course Tasting")
	add("u7", "r12", 9, "loved", "Stone-pot bibimbap with the crispy rice at the bottom. Perfect.", "Dolsot Bibimbap")

	rankings := map[string]map[string][]string{
		"u1": {"loved": {"r2", "r1", "r6"}, "fine": {"r17", "r8"}, "disliked": {"r9"}},
		"u2": {"loved": {"r3", "r5", "r2"}, "fine": {"r4"}},
		"u3": {"loved": {"r16", "r18", "r7"}, "fine": {"r17"}},
		"u4": {"loved": {"r10", "r11", "r15"}, "fine": {"r13"}},
		"u5": {"loved": {"r22", "r21", "r6"}, "fine": {"r14"}},
		"u6": {"loved": {"r19", "r20"}},
		"u7": {"loved": {"r23", "r12"}},
	}

	collections := []Collection{
		{ID: "c1", OwnerID: "tastory", Title: "Best biryani in Vijayawada", Description: "Dum, fry-piece and the city's own ulavacharu twist.", RestaurantIDs: []string{"r3", "r5", "r4"}, Curated: true},
		{ID: "c2", OwnerID: "tastory", Title: "Hidden gems", Description: "Tiny counters and roadside legends locals keep to themselves.", RestaurantIDs: []string{"r20", "r11", "r1", "r15"}, Curated: true},
		{ID: "c3", OwnerID: "tastory", Title: "Best brunch spots", Description: "Slow mornings, strong coffee, great eggs.", RestaurantIDs: []string{"r18", "r16", "r17", "r1"}, Curated: true},
		{ID: "c4", OwnerID: "tastory", Title: "Date night", Description: "Low lights and menus worth dressing up for.", RestaurantIDs: []string{"r10", "r23", "r6", "r22"}, Curated: true},
		{ID: "c5", OwnerID: "tastory", Title: "Late-night cravings", Description: "Open past midnight when the hunger hits.", RestaurantIDs: []string{"r3", "r15", "r13", "r22"}, Curated: true},
		{ID: "c6", OwnerID: "u1", Title: "Sunday breakfast run", Description: "My weekend morning rotation.", RestaurantIDs: []string{"r1", "r20", "r16"}},
	}

	return Data{
		Restaurants: rs,
		Users:       users,
		Visits:      visits,
		Collections: collections,
		Rankings:    rankings,
		Saved:       map[string][]string{"u1": {"r10", "r11", "r22", "r23"}},
		Follows:     map[string][]string{"u1": {"u2", "u3", "u4", "u5"}},
		Seq:         1000,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
