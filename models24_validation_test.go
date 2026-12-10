package parseapi

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestResponseModels24(t *testing.T) {
	data, err := os.ReadFile("testdata/models24-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Model, Mode string
		Body        json.RawMessage
		Checks      map[string]any
	}
	if err = json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		t.Run(row.Model+"/"+row.Mode, func(t *testing.T) {
			var model any
			switch row.Model {
			case "Industry":
				model = new(NAICS)
			case "IndustrySearch":
				model = new(NAICSSearch)
			case "Asn":
				model = new(ASN)
			case "Ip":
				model = new(IP)
			case "Continent":
				model = new(Continent)
			case "ContinentCountries":
				model = new(ContinentCountries)
			case "Country":
				model = new(Country)
			case "CountryStates":
				model = new(CountryStates)
			case "State":
				model = new(State)
			case "StateCounties":
				model = new(StateCounties)
			case "County":
				model = new(County)
			case "City":
				model = new(City)
			case "CitySearch":
				model = new(CitySearch)
			case "CityNearest":
				model = new(CityNearest)
			case "CityList":
				model = new(CityList)
			case "CityNearbyCoords":
				model = new(CityNearbyCoords)
			case "CityNearby":
				model = new(CityNearby)
			case "Postal":
				model = new(Postal)
			case "PostalNearby":
				model = new(PostalNearby)
			case "PostalDistance":
				model = new(PostalDistance)
			case "Address":
				model = new(Address)
			case "AddressSearch":
				model = new(AddressSearch)
			case "Email":
				model = new(Email)
			case "Card":
				model = new(Card)
			case "Phone":
				model = new(Phone)
			case "Carrier":
				model = new(Carrier)
			case "Caller":
				model = new(Caller)
			case "Hlr":
				model = new(HLR)
			case "CompanySearch":
				model = new(CompanySearch)
			case "CompanyProfile":
				model = new(CompanyProfile)
			case "Domain":
				model = new(Domain)
				var alternate DomainResult
				if err := json.Unmarshal(row.Body, &alternate); err != nil {
					t.Fatal(err)
				}
				var registered any
				if alternate.Registered != nil {
					registered = *alternate.Registered
				}
				if registered != row.Checks["registered"] {
					t.Fatalf("DomainResult.Registered = %v, want %v", registered, row.Checks["registered"])
				}
			case "Dns":
				model = new(DNS)
			case "Mx":
				model = new(MX)
			case "Useragent":
				model = new(UserAgent)
			case "Currency":
				model = new(Currency)
			case "CurrencyRate":
				model = new(CurrencyRate)
			case "Language":
				model = new(Language)
			case "TimeZones":
				model = new(TimeZones)
			case "Time":
				model = new(Timezone)
			case "Timezone":
				model = new(Timezone)
			case "DateInfo":
				model = new(DateInfo)
			case "Elevation":
				model = new(Elevation)
			case "Point":
				model = new(Point)
			case "Weather":
				model = new(Weather)
			case "Emoji":
				model = new(Emoji)
			case "EmojiSearch":
				model = new(EmojiSearch)
			case "EmojiBrowse":
				model = new(EmojiBrowse)
			case "EmojiCategories":
				model = new(EmojiCategories)
			case "EmojiCatalog":
				model = new(EmojiCatalog)
			case "EmojiConversion":
				model = new(EmojiConversion)
			case "EmojiParse":
				model = new(EmojiParse)
			case "HolidayYear":
				model = new(HolidayYear)
			case "HolidayDate":
				model = new(HolidayDate)
			case "CityRelations":
				model = new(CityRelations)
			case "CityDistance":
				model = new(CityDistance)
			case "Name":
				model = new(Name)
			case "Stack":
				model = new(Stack)
			case "Company":
				model = new(Company)
			default:
				t.Fatalf("unknown response model %q", row.Model)
			}
			if err := json.Unmarshal(row.Body, model); err != nil {
				t.Fatal(err)
			}
			if len(row.Checks) == 0 {
				return
			}
			encoded, err := json.Marshal(model)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]any
			if err = json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			for field, want := range row.Checks {
				if got := fields[field]; !reflect.DeepEqual(got, want) {
					t.Errorf("%s: got %#v, want %#v", field, got, want)
				}
			}
		})
	}
}
