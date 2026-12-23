package types

import (
	"encoding/json"
	"strconv"
	"strings"
)

// FlexInt64 accepts both JSON numbers and numeric strings. Catalog console
// payloads follow protojson conventions where int64 fields can be strings.
type FlexInt64 int64

func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		*f = 0
		return nil
	}
	if strings.HasPrefix(raw, "\"") {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		value = strings.TrimSpace(value)
		if value == "" {
			*f = 0
			return nil
		}
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		*f = FlexInt64(parsed)
		return nil
	}
	var parsed int64
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}
	*f = FlexInt64(parsed)
	return nil
}

func (f FlexInt64) Int64() int64 { return int64(f) }

// FlexString accepts JSON strings and scalar numbers as strings.
type FlexString string

func (f *FlexString) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		*f = ""
		return nil
	}
	if strings.HasPrefix(raw, "\"") {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		*f = FlexString(value)
		return nil
	}
	*f = FlexString(raw)
	return nil
}

func (f FlexString) String() string { return string(f) }
