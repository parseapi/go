package parseapi

import (
	"encoding/json"
	"testing"
)

func TestRelations25(t *testing.T) {
	var profile CompanyProfile
	if err := json.Unmarshal([]byte(`{"company":"co_23456789abc4","name":"Example Subsidiary","country":"US","website":null,"listings":[],"address":null,"parent":{"company":"co_23456789abc5"}}`), &profile); err != nil {
		t.Fatal(err)
	}
	if profile.Parent.Company != "co_23456789abc5" {
		t.Fatal("profile")
	}
	var point Point
	if err := json.Unmarshal([]byte(`{"latitude":39.77,"longitude":-104.9,"county":"08031","county_name":"Denver","state":"CO","state_name":"Colorado","country":"US","country_name":"United States","timezone":"America/Denver","elevation":1610,"elevation_ft":5282,"nearest":{"name":"Denver","name_local":null,"type":"city","state":"CO","state_name":"Colorado","country":"US","country_name":"United States","latitude":39.76185,"longitude":-104.881105,"distance":1.85,"distance_mi":1.15,"city":"city_ccvrzq54e65m"},"electoral":{"code":"0801","name":"Congressional District 1","congress":119}}`), &point); err != nil {
		t.Fatal(err)
	}
	if *point.Nearest.City != "city_ccvrzq54e65m" {
		t.Fatal("point")
	}
	var location TimeLocation
	if err := json.Unmarshal([]byte(`{"city":"city_ccvrzq54e65m","status":"resolved","name":"Denver","state":"CO","country":"US","latitude":39.76185,"longitude":-104.881105}`), &location); err != nil {
		t.Fatal(err)
	}
	if *location.City != "city_ccvrzq54e65m" {
		t.Fatal("location")
	}
	var carrier Carrier
	if err := json.Unmarshal([]byte(`{"phone":"+14153755556","valid":true,"country":"US","national":null,"international":null,"type":"mobile","carrier":"T-Mobile US","burner":false,"city":"city_4zmfcrw4prz6","state":"CA","state_name":"California","city_name":"San Francisco"}`), &carrier); err != nil {
		t.Fatal(err)
	}
	if *carrier.CityName != "San Francisco" {
		t.Fatal("carrier")
	}

	var legacy CompanyProfile
	if err := json.Unmarshal([]byte(`{"id":"co_23456789abc4","name":"Legacy","listings":[],"parent":"co_23456789abc5"}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.Company != "co_23456789abc4" || legacy.Parent.Company != "co_23456789abc5" {
		t.Fatal(legacy)
	}
	var page CityRelations
	if err := json.Unmarshal([]byte(`{"city_id":"city_ccvrzq54e65m","parent_id":"city_4zmfcrw4prz6","relationship":"siblings","coverage":"partial","cities":[]}`), &page); err != nil {
		t.Fatal(err)
	}
	if *page.City != "city_ccvrzq54e65m" || page.Parent.City != "city_4zmfcrw4prz6" {
		t.Fatal(page)
	}
}
