package database

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// TinyBool maps PostgreSQL smallint/int2 (0/1) columns migrated from MySQL TINYINT(1)
// to a Go boolean that marshals as JSON true/false.
type TinyBool bool

func (b *TinyBool) Scan(src any) error {
	if src == nil {
		*b = false
		return nil
	}
	switch v := src.(type) {
	case bool:
		*b = TinyBool(v)
		return nil
	case int64:
		*b = TinyBool(v != 0)
		return nil
	case int32:
		*b = TinyBool(v != 0)
		return nil
	case int16:
		*b = TinyBool(v != 0)
		return nil
	case uint8:
		*b = TinyBool(v != 0)
		return nil
	case []byte:
		s := string(v)
		*b = TinyBool(s == "1" || s == "true" || s == "t")
		return nil
	case string:
		*b = TinyBool(v == "1" || v == "true" || v == "t")
		return nil
	default:
		return fmt.Errorf("cannot scan %T into TinyBool", src)
	}
}

func (b TinyBool) Value() (driver.Value, error) {
	if b {
		return int64(1), nil
	}
	return int64(0), nil
}

func (b TinyBool) Bool() bool {
	return bool(b)
}

func (b TinyBool) MarshalJSON() ([]byte, error) {
	return json.Marshal(bool(b))
}

func (b *TinyBool) UnmarshalJSON(data []byte) error {
	var v bool
	if err := json.Unmarshal(data, &v); err == nil {
		*b = TinyBool(v)
		return nil
	}
	var num int64
	if err := json.Unmarshal(data, &num); err == nil {
		*b = TinyBool(num != 0)
		return nil
	}
	return fmt.Errorf("invalid TinyBool JSON: %s", string(data))
}
