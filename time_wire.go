package parseapi

import "encoding/json"

// decodeClock retains older saved clock responses while writing the current shape.
func decodeClock(data []byte, result any, destinations bool) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if _, current := fields["datetime"]; !current {
		if old, ok := fields["at"]; ok {
			fields["datetime"] = old
		}
	}
	if dest := fields["to"]; destinations && len(dest) > 0 && dest[0] == '{' {
		converted, err := json.Marshal([]json.RawMessage{dest})
		if err != nil {
			return err
		}
		fields["to"] = converted
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return json.Unmarshal(normalized, result)
}

func (value *Timezone) UnmarshalJSON(data []byte) error {
	type wire Timezone
	var result wire
	if err := decodeClock(data, &result, true); err != nil {
		return err
	}
	*value = Timezone(result)
	value.At = value.Datetime
	return nil
}

func (value *TimezoneNextDST) UnmarshalJSON(data []byte) error {
	type wire TimezoneNextDST
	var result wire
	if err := decodeClock(data, &result, false); err != nil {
		return err
	}
	*value = TimezoneNextDST(result)
	if value.Datetime != nil {
		value.At = *value.Datetime
	}
	return nil
}

func (value *TimeZones) UnmarshalJSON(data []byte) error {
	type wire TimeZones
	var result wire
	if err := decodeClock(data, &result, false); err != nil {
		return err
	}
	*value = TimeZones(result)
	value.At = value.Datetime
	return nil
}

func (value *TimezoneConversionTarget) UnmarshalJSON(data []byte) error {
	type wire TimezoneConversionTarget
	var result wire
	if err := decodeClock(data, &result, false); err != nil {
		return err
	}
	*value = TimezoneConversionTarget(result)
	if value.Datetime != nil {
		value.At = *value.Datetime
	}
	return nil
}

func (value *TimeResolutionAlternative) UnmarshalJSON(data []byte) error {
	type wire TimeResolutionAlternative
	var result wire
	if err := decodeClock(data, &result, false); err != nil {
		return err
	}
	*value = TimeResolutionAlternative(result)
	value.At = value.Datetime
	return nil
}

func (value *TimeTransition) UnmarshalJSON(data []byte) error {
	type wire TimeTransition
	var result wire
	if err := decodeClock(data, &result, false); err != nil {
		return err
	}
	*value = TimeTransition(result)
	value.At = value.Datetime
	return nil
}

func (value *TimeTransitionState) UnmarshalJSON(data []byte) error {
	type wire TimeTransitionState
	var result wire
	if err := decodeClock(data, &result, false); err != nil {
		return err
	}
	*value = TimeTransitionState(result)
	value.At = value.Datetime
	return nil
}
