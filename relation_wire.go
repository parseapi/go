package parseapi

import (
	"bytes"
	"encoding/json"
)

// Older versions represented these roles as strings.
func (r *CompanyReference) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, &r.Company)
	}
	type wire CompanyReference
	return json.Unmarshal(data, (*wire)(r))
}
func (s *CountySeat) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		s.City = nil
		return json.Unmarshal(data, &s.Name)
	}
	type wire CountySeat
	return json.Unmarshal(data, (*wire)(s))
}

// Read the old wire spelling only when the canonical field is absent.
// A present null is authoritative, including on partially known records.
func relationWire(data []byte, old, current string) ([]byte, error) {
	if !bytes.Contains(data, []byte(`"`+old+`"`)) && !(old == "city_id" && bytes.Contains(data, []byte(`"parent_id"`))) {
		return data, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	if _, present := fields[current]; !present && fields[old] != nil {
		fields[current] = fields[old]
		delete(fields, old)
	}
	if old == "city_id" && fields["parent"] == nil && fields["parent_id"] != nil {
		var parent *string
		if err := json.Unmarshal(fields["parent_id"], &parent); err != nil {
			return nil, err
		}
		if parent != nil {
			fields["parent"], _ = json.Marshal(CityReference{City: *parent})
		}
	}
	return json.Marshal(fields)
}

func (value *CityParent) UnmarshalJSON(data []byte) error {
	data, err := relationWire(data, "id", "city")
	if err != nil {
		return err
	}
	type wire CityParent
	return json.Unmarshal(data, (*wire)(value))
}

func (value *TimeLocation) UnmarshalJSON(data []byte) error {
	data, err := relationWire(data, "id", "city")
	if err != nil {
		return err
	}
	type wire TimeLocation
	return json.Unmarshal(data, (*wire)(value))
}

func (value *TimeLocationCandidate) UnmarshalJSON(data []byte) error {
	data, err := relationWire(data, "id", "city")
	if err != nil {
		return err
	}
	type wire TimeLocationCandidate
	return json.Unmarshal(data, (*wire)(value))
}

func (value *PointCity) UnmarshalJSON(data []byte) error {
	data, err := relationWire(data, "id", "city")
	if err != nil {
		return err
	}
	type wire PointCity
	return json.Unmarshal(data, (*wire)(value))
}

func (value *CompanyCandidate) UnmarshalJSON(data []byte) error {
	data, err := relationWire(data, "id", "company")
	if err != nil {
		return err
	}
	type wire CompanyCandidate
	return json.Unmarshal(data, (*wire)(value))
}

func (value *CompanyProfile) UnmarshalJSON(data []byte) error {
	data, err := relationWire(data, "id", "company")
	if err != nil {
		return err
	}
	type wire CompanyProfile
	return json.Unmarshal(data, (*wire)(value))
}

func (value *CityRelations) UnmarshalJSON(data []byte) error {
	data, err := relationWire(data, "city_id", "city")
	if err != nil {
		return err
	}
	type wire CityRelations
	return json.Unmarshal(data, (*wire)(value))
}

func (value *PointDeep) UnmarshalJSON(data []byte) error {
	data, err := relationWire(data, "city", "nearest")
	if err != nil {
		return err
	}
	type wire PointDeep
	return json.Unmarshal(data, (*wire)(value))
}
