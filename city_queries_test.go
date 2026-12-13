package parseapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"testing"
)

func TestCityQueriesEncodeFiltersAndOpaqueCursor(t *testing.T) {
	ctx := context.Background()
	zero, maximum := int64(0), int64(5000000)
	cursor := "opaque+/=cursor?&"
	base := "min_population=0&max_population=5000000&timezones=Asia%2FTokyo&bbox=170%2C-20%2C-170%2C20&sort=-population&cursor=opaque%2B%2F%3Dcursor%3F%26"
	cases := []struct {
		name, path, query string
		invoke            func(*Client) error
	}{
		{"browse", "/city", "country=JP&limit=5&" + base, func(c *Client) error {
			_, err := c.CityList(ctx, CityListOptions{Country: "JP", Limit: 5, Hierarchy: true, MinPopulation: &zero, MaxPopulation: &maximum, Timezones: []string{"Asia/Tokyo"}, BBox: "170,-20,-170,20", Sort: "-population", Cursor: cursor})
			return err
		}},
		{"coordinate nearby", "/city", "nearby=true&lat=0&lon=0&radius=20&unit=mi&country=JP&state=27&" + base, func(c *Client) error {
			_, err := c.CityNearbyCoords(ctx, 0, 0, CityNearbyCoordsOptions{Radius: 20, Unit: "mi", Country: "JP", State: "27", MinPopulation: &zero, MaxPopulation: &maximum, Timezones: []string{"Asia/Tokyo"}, BBox: "170,-20,-170,20", Sort: "-population", Cursor: cursor})
			return err
		}},
		{"search page", "/city", "q=Sak&" + base, func(c *Client) error {
			_, err := c.CitySearch(ctx, "Sak", CitySearchOptions{Page: true, MinPopulation: &zero, MaxPopulation: &maximum, Timezones: []string{"Asia/Tokyo"}, BBox: "170,-20,-170,20", Sort: "-population", Cursor: cursor})
			return err
		}},
		{"named nearby page", "/city/Sakai/nearby", base, func(c *Client) error {
			_, err := c.CityNearby(ctx, "Sakai", CityNearbyOptions{Page: true, MinPopulation: &zero, MaxPopulation: &maximum, Timezones: []string{"Asia/Tokyo"}, BBox: "170,-20,-170,20", Sort: "-population", Cursor: cursor})
			return err
		}},
		{"browse defaults", "/city", "", func(c *Client) error { _, err := c.CityList(ctx); return err }},
		{"coordinate defaults", "/city", "nearby=true&lat=0&lon=0", func(c *Client) error { _, err := c.CityNearbyCoords(ctx, 0, 0); return err }},
		{"cursor alone", "/city", "q=Sak&cursor=opaque%2B%2F%3Dcursor%3F%26", func(c *Client) error {
			_, err := c.CitySearch(ctx, "Sak", CitySearchOptions{Cursor: cursor})
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, call := newTestClient(t, okJSON(`{}`))
			if err := tc.invoke(client); err != nil {
				t.Fatal(err)
			}
			got, _ := url.ParseQuery(call.rawQry)
			want, _ := url.ParseQuery(tc.query)
			if call.path != tc.path || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %s?%s, want %s?%s", call.path, call.rawQry, tc.path, tc.query)
			}
		})
	}
}

func TestCityQueriesDecodePaginationWithoutInventingCursor(t *testing.T) {
	var list CityList
	if err := json.Unmarshal([]byte(`{"object":"list","has_more":false,"url":"/city","cities":[{"id":"city_one","name":"One","country":"JP"}],"country":"JP","next_cursor":"opaque","future":true}`), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Cities) != 1 || list.NextCursor == nil || *list.NextCursor != "opaque" || list.Country == nil || *list.Country != "JP" {
		t.Fatalf("lost collection metadata: %#v", list)
	}
	var coords CityNearbyCoords
	if err := json.Unmarshal([]byte(`{"latitude":0,"longitude":0,"radius":20,"unit":"mi","object":"list","has_more":false,"url":"/city","nearby":[{"id":"city_one","name":"One","country":"JP","distance":4,"distance_mi":2.485}],"next_cursor":null}`), &coords); err != nil {
		t.Fatal(err)
	}
	if coords.Latitude != 0 || coords.Longitude != 0 || coords.Radius != 20 || len(coords.Nearby) != 1 || coords.Nearby[0].Distance != 4 || coords.NextCursor != nil {
		t.Fatalf("lost coordinate collection: %#v", coords)
	}
	for _, body := range []string{`{"cities":[]}`, `{"cities":[],"next_cursor":null}`} {
		var legacy CitySearch
		if err := json.Unmarshal([]byte(body), &legacy); err != nil {
			t.Fatal(err)
		}
		if legacy.NextCursor != nil {
			t.Fatal("invented cursor")
		}
	}
	for _, body := range []string{`{"nearby":[]}`, `{"nearby":[],"next_cursor":null}`} {
		var legacy CityNearby
		if err := json.Unmarshal([]byte(body), &legacy); err != nil {
			t.Fatal(err)
		}
		if legacy.NextCursor != nil {
			t.Fatal("invented cursor")
		}
	}
}

func TestSelectedCityNeighborsAndDefaultDictionary(t *testing.T) {
	ctx := context.Background()
	client, call := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/city/Portland" {
			w.WriteHeader(409)
			w.Write([]byte(`{"code":"ambiguous_city","matches":[{"id":"city_ybw9xzwp7qrq","state":"OR"}]}`))
			return
		}
		w.Write([]byte(`{"city":"Portland","next":"/city/page","nearby":[{"level":"municipality"}]}`))
	})
	_, err := client.City(ctx, "Portland")
	conflict, ok := err.(*Error)
	if !ok || len(conflict.Matches) != 1 || conflict.Matches[0].City == nil {
		t.Fatalf("missing choices: %v", err)
	}
	page, err := client.CityNearbyID(ctx, *conflict.Matches[0].City, CityNearbyIDOptions{Limit: 1})
	if err != nil || page.Next == nil || page.Nearby[0].Level == nil {
		t.Fatalf("page: %#v, %v", page, err)
	}
	if call.path != "/city/id/city_ybw9xzwp7qrq/nearby" || call.rawQry != "limit=1" || call.header.Get("X-API-Version") != "2.5.0" {
		t.Fatal(call)
	}
	_, err = client.ConvertEmoji(ctx, "👍", "to_shortcodes")
	query, _ := url.ParseQuery(call.rawQry)
	if err != nil || query.Get("shortcode_source") != "cldr" || call.header.Get("X-API-Version") != "2.5.0" {
		t.Fatal(call, err)
	}
}

func TestLookupChoicesFollowTheirErrorCode(t *testing.T) {
	cases := []struct {
		code, rows, want string
		value            func(LookupMatch) *string
	}{
		{"ambiguous_company", `[{"id": "co_4qjm36kuqrnn", "name": "TEEKAY CORP LTD"}]`, "co_4qjm36kuqrnn", func(m LookupMatch) *string { return m.Company }},
		{"ambiguous_state", `[{"country": "AR", "state": "F", "name": "La Rioja", "type": null}]`, "F", func(m LookupMatch) *string { return m.State }},
		{"ambiguous_county", `[{"country": "US", "state": null, "county": "01129", "name": "Washington County"}]`, "01129", func(m LookupMatch) *string { return m.County }},
		{"ambiguous_emoji", `[{"emoji": "#️⃣", "name": "Keycap: #"}]`, "#️⃣", func(m LookupMatch) *string { return m.Emoji }},
	}
	for _, tc := range cases {
		var rows []json.RawMessage
		if err := json.Unmarshal([]byte(tc.rows), &rows); err != nil {
			t.Fatal(err)
		}
		choices := lookupMatches(tc.code, rows)
		if len(choices) != 1 || tc.value(choices[0]) == nil || *tc.value(choices[0]) != tc.want {
			t.Fatalf("%s: %#v", tc.code, choices)
		}
	}
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(409)
		w.Write([]byte(`{"code":"ambiguous_postal","countries":["US",null,"gb","GB","XYZ"]}`))
	})
	_, err := client.Postal(context.Background(), "1000")
	conflict, ok := err.(*Error)
	if !ok || !reflect.DeepEqual(conflict.Countries, []string{"US", "GB"}) || conflict.Matches != nil {
		t.Fatalf("unexpected choices: %#v", err)
	}
}

func TestTimeAcceptsOptionsAlone(t *testing.T) {
	client, call := newTestClient(t, okJSON(`{}`))
	if _, err := client.TimeFrom(context.Background(), TimeOptions{IATA: "JFK"}); err != nil {
		t.Fatal(err)
	}
	if call.path != "/time" || call.rawQry != "iata=JFK" {
		t.Fatal(call)
	}
	if _, err := client.ListTimeZones(context.Background(), TimeZonesOptions{Country: "US"}); err != nil {
		t.Fatal(err)
	}
	if call.path != "/time/zones" || call.rawQry != "country=US" {
		t.Fatal(call)
	}
}
