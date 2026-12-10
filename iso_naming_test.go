package parseapi

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestISOWireNamesAcceptReleasedAndCanonicalResponses(t *testing.T) {
	for _, body := range []string{`{"iso_alpha3":"USA","iso_numeric":840}`} {
		var country Country
		if err := json.Unmarshal([]byte(body), &country); err != nil {
			t.Fatal(err)
		}
		if country.ISO3 == nil || *country.ISO3 != "USA" || country.Numeric == nil || *country.Numeric != 840 {
			t.Fatalf("Country ISO fields lost: %s", body)
		}
		encoded, err := json.Marshal(country)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(encoded), `"iso_alpha3":"USA"`) || !strings.Contains(string(encoded), `"iso_numeric":840`) || strings.Contains(string(encoded), `"iso3":`) || strings.Contains(string(encoded), `"numeric":`) {
			t.Fatalf("Country wire aliases leaked: %s", encoded)
		}
		var deep CountryDeep
		if err = json.Unmarshal([]byte(body), &deep); err != nil || deep.ISO3 == nil || *deep.ISO3 != "USA" || deep.Numeric == nil || *deep.Numeric != 840 {
			t.Fatalf("Historical Country Deep lost: %s %v", body, err)
		}
	}
	for _, body := range []string{`{"iso_alpha3":"hrv"}`} {
		var value Language
		if err := json.Unmarshal([]byte(body), &value); err != nil || value.ISO3 == nil || *value.ISO3 != "hrv" {
			t.Fatalf("Language: %s %v", body, err)
		}
		encoded, _ := json.Marshal(value)
		if !strings.Contains(string(encoded), `"iso_alpha3":"hrv"`) || strings.Contains(string(encoded), `"iso3":`) {
			t.Fatalf("Language wire: %s", encoded)
		}
	}
	for _, body := range []string{`{"iso_code":"US-CA"}`, `{"iso_subdivision":"US-CA"}`, `{"iso":"US-CA"}`, `{"iso_3166_2":"US-CA"}`} {
		var value State
		if err := json.Unmarshal([]byte(body), &value); err != nil || value.ISO == nil || *value.ISO != "US-CA" {
			t.Fatalf("State: %s %v", body, err)
		}
		encoded, _ := json.Marshal(value)
		if !strings.Contains(string(encoded), `"iso_code":"US-CA"`) || strings.Contains(string(encoded), `"iso_subdivision":`) || strings.Contains(string(encoded), `"iso":`) || strings.Contains(string(encoded), `"iso_3166_2":`) {
			t.Fatalf("State wire: %s", encoded)
		}
	}
	for _, body := range []string{`{"numeric":0}`, `{"iso_numeric":0}`} {
		var core Currency
		if err := json.Unmarshal([]byte(body), &core); err != nil || core.ISONumeric == nil || *core.ISONumeric != 0 {
			t.Fatalf("Currency Core zero: %s %v", body, err)
		}
		for _, value := range []any{core} {
			encoded, _ := json.Marshal(value)
			if !strings.Contains(string(encoded), `"iso_numeric":0`) || strings.Contains(string(encoded), `"numeric":`) {
				t.Fatalf("Currency wire: %s", encoded)
			}
		}
	}
}

func TestISOCandidatesRespectExplicitCanonicalNull(t *testing.T) {
	for _, body := range []string{`{"iso3":"USA","numeric":840,"iso_alpha3":null,"iso_numeric":null}`, `{"iso_alpha3":null,"iso_numeric":null,"iso3":"USA","numeric":840}`} {
		var value Country
		var deep CountryDeep
		if err := json.Unmarshal([]byte(body), &deep); err != nil || deep.ISO3 != nil || deep.Numeric != nil {
			t.Fatalf("Country detail explicit null: %s %v", body, err)
		}
		if err := json.Unmarshal([]byte(body), &value); err != nil || value.ISO3 != nil || value.Numeric != nil {
			t.Fatalf("Country explicit null: %s %v", body, err)
		}
	}
	for _, body := range []string{`{"iso_alpha3":null,"iso3":"hrv"}`, `{"iso3":"hrv","iso_alpha3":null}`} {
		var value Language
		if err := json.Unmarshal([]byte(body), &value); err != nil || value.ISO3 != nil {
			t.Fatalf("Language explicit null: %s %v", body, err)
		}
	}
	for _, body := range []string{`{"iso_subdivision":null,"iso":"US-CA","iso_3166_2":"US-TX"}`, `{"iso":"US-CA","iso_3166_2":"US-TX","iso_subdivision":null}`} {
		var value State
		if err := json.Unmarshal([]byte(body), &value); err != nil || value.ISO != nil {
			t.Fatalf("State explicit null: %s %v", body, err)
		}
	}
	for _, body := range []string{`{"iso_numeric":null,"numeric":840}`, `{"numeric":840,"iso_numeric":null}`} {
		var value Currency
		if err := json.Unmarshal([]byte(body), &value); err != nil || value.ISONumeric != nil {
			t.Fatalf("Currency Core explicit null: %s %v", body, err)
		}
	}
}

func TestHistoricalDeepReadMembersRemainAvailable(t *testing.T) {
	var language LanguageDeep
	if err := json.Unmarshal([]byte(`{"iso3":"eng","countries":["US"]}`), &language); err != nil || language.ISO3 == nil || *language.ISO3 != "eng" || len(language.Countries) != 1 {
		t.Fatalf("Language Deep: %#v %v", language, err)
	}
	var state StateDeep
	if err := json.Unmarshal([]byte(`{"fips":"06","capital":"Sacramento","area_codes":["916"],"tax":"Sales tax","tax_rate":0}`), &state); err != nil || state.FIPS == nil || *state.FIPS != "06" || state.Capital == nil || *state.Capital != "Sacramento" || len(state.AreaCodes) != 1 || state.TaxRate == nil || *state.TaxRate != 0 || state.Tax == nil || state.Tax.Name == nil || *state.Tax.Name != "Sales tax" {
		t.Fatalf("State Deep: %#v %v", state, err)
	}
	body, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"fips":`, `"capital":`, `"area_codes":`, `"tax_rate":`} {
		if strings.Contains(string(body), key) {
			t.Fatalf("Historical Deep alias leaked: %s", body)
		}
	}
}

func TestCountryCoordinatesKeepUnknownNameAndZero(t *testing.T) {
	var country Country
	if err := json.Unmarshal([]byte(`{"country":"US","iso_alpha3":"USA","capital":{"name":null,"latitude":0,"longitude":null}}`), &country); err != nil {
		t.Fatal(err)
	}
	if country.Capital == nil || country.Capital.Latitude == nil || *country.Capital.Latitude != 0 || country.Capital.Longitude != nil || country.Capital.Name != nil {
		t.Fatal("Capital null/zero changed")
	}
}

func TestStateCountyISOCodePreservesExactPlaceAndCanonicalNull(t *testing.T) {
	for _, body := range []string{`{"iso_code":null,"iso_subdivision":"US-CA","iso":"US-TX","iso_3166_2":"US-NY"}`, `{"iso_subdivision":"US-CA","iso":"US-TX","iso_3166_2":"US-NY","iso_code":null}`} {
		var value State
		if err := json.Unmarshal([]byte(body), &value); err != nil {
			t.Fatal(err)
		}
		if value.ISOCode != nil || value.ISO != nil || value.ISO31662 != nil {
			t.Fatal("canonical null lost")
		}
		encoded, _ := json.Marshal(value)
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &raw); err != nil {
			t.Fatal(err)
		}
		if string(raw["iso_code"]) != "null" || raw["iso_subdivision"] != nil || raw["iso"] != nil || raw["iso_3166_2"] != nil {
			t.Fatalf("duplicate ISO fact: %s", encoded)
		}
	}
	var feature struct {
		Properties County `json:"properties"`
	}
	if err := json.Unmarshal([]byte(`{"type":"Feature","properties":{"county":"E09000033","iso_code":"GB-WSM","type":"district"},"geometry":null}`), &feature); err != nil {
		t.Fatal(err)
	}
	if feature.Properties.ISOCode == nil || *feature.Properties.ISOCode != "GB-WSM" || (feature.Properties.County == nil || *feature.Properties.County != "E09000033") || feature.Properties.Type == nil || *feature.Properties.Type != "district" {
		t.Fatal("County ISO or national identity lost")
	}
	var list StateCounties
	if err := json.Unmarshal([]byte(`{"counties":[{"county":"29","iso_code":"FR-29"},{"county":"08031","iso_code":null},{"county":"old"}]}`), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Counties) != 3 || list.Counties[0].ISOCode == nil || *list.Counties[0].ISOCode != "FR-29" || list.Counties[1].ISOCode != nil || list.Counties[2].ISOCode != nil {
		t.Fatal("County list ISO or null lost")
	}
}
