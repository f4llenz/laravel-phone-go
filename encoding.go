package phone

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/nyaruka/phonenumbers/v2"
)

// MarshalText implements encoding.TextMarshaler: the E.164 form, empty for the zero Number.
func (n Number) MarshalText() ([]byte, error) { return []byte(n.e164), nil }

// UnmarshalText implements encoding.TextUnmarshaler. Empty text is the zero Number. Text in
// international format is read and canonicalised but not validated (see IsValid).
func (n *Number) UnmarshalText(text []byte) error { return n.read(string(text)) }

// MarshalJSON implements json.Marshaler: the E.164 form as a string, null for the zero Number.
func (n Number) MarshalJSON() ([]byte, error) {
	if n.e164 == "" {
		return []byte("null"), nil
	}
	return json.Marshal(n.e164)
}

// UnmarshalJSON implements json.Unmarshaler. null and "" are the zero Number; any other string is
// read as UnmarshalText reads it.
func (n *Number) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*n = Number{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	return n.read(s)
}

// Value implements driver.Valuer: the E.164 form as a string, nil (NULL) for the zero Number.
func (n Number) Value() (driver.Value, error) {
	if n.e164 == "" {
		return nil, nil
	}
	return n.e164, nil
}

// Scan implements sql.Scanner. NULL and "" are the zero Number; a string or []byte is read as
// UnmarshalText reads it.
func (n *Number) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*n = Number{}
		return nil
	case string:
		return n.read(v)
	case []byte:
		return n.read(string(v))
	}
	return fmt.Errorf("phone: cannot scan %T into a Number", src)
}

// read parses stored text and canonicalises it without checking validity.
func (n *Number) read(text string) error {
	if text == "" {
		*n = Number{}
		return nil
	}
	p, err := phonenumbers.Parse(text, "")
	if err != nil {
		return ErrInvalid
	}
	_, e164, ok := canonical(p)
	if !ok {
		return ErrInvalid
	}
	*n = Number{e164: e164}
	return nil
}
