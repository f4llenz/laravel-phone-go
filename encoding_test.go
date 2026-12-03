package phone_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"strings"
	"testing"

	phone "github.com/f4llenz/laravel-phone-go"
)

var (
	_ sql.Scanner              = (*phone.Number)(nil)
	_ driver.Valuer            = phone.Number{}
	_ encoding.TextMarshaler   = phone.Number{}
	_ encoding.TextUnmarshaler = (*phone.Number)(nil)
	_ json.Marshaler           = phone.Number{}
	_ json.Unmarshaler         = (*phone.Number)(nil)
)

func TestRead(t *testing.T) {
	t.Parallel()
	readers := []struct {
		name string
		read func(n *phone.Number, s string) error
	}{
		{"Scan string", func(n *phone.Number, s string) error { return n.Scan(s) }},
		{"Scan []byte", func(n *phone.Number, s string) error { return n.Scan([]byte(s)) }},
		{"UnmarshalText", func(n *phone.Number, s string) error { return n.UnmarshalText([]byte(s)) }},
		{"UnmarshalJSON", func(n *phone.Number, s string) error {
			data, err := json.Marshal(s)
			if err != nil {
				return err
			}
			return n.UnmarshalJSON(data)
		}},
	}
	tests := []struct {
		in    string
		want  string // E.164; "" means the zero Number
		err   bool
		valid bool
	}{
		{in: "", want: ""},
		{in: "+3212345678", want: "+3212345678", valid: true},
		{in: "+32 12 34 56 78", want: "+3212345678", valid: true},
		{in: "tel:+32-12-34-56-78", want: "+3212345678", valid: true},
		{in: "tel:+32-12-34-56-78;ext=12", want: "+3212345678", valid: true},
		{in: "+5706012345678", want: "+576012345678", valid: true},
		{in: "012345678", err: true},
		{in: "+999123456", err: true},
		{in: "nope", err: true},
		{in: "+320012345678", err: true},
		{in: "+12005550123", want: "+12005550123", valid: false},
	}
	prior := parse(t, "+31612345678")
	for _, r := range readers {
		for _, tt := range tests {
			n := prior
			err := r.read(&n, tt.in)
			switch {
			case tt.err:
				if err == nil || n != prior {
					t.Errorf("%s(%q) = %q, %v; want an error and no change", r.name, tt.in, n, err)
				}
			case err != nil:
				t.Errorf("%s(%q): %v", r.name, tt.in, err)
			case n.E164() != tt.want || strings.Contains(n.RFC3966(), ";ext=") ||
				n.IsValid() != tt.valid || n.IsZero() != (tt.want == ""):
				t.Errorf("%s(%q) = %q, valid %t; want %q, %t", r.name, tt.in, n, n.IsValid(), tt.want, tt.valid)
			}
		}
	}
}

func TestReadNonText(t *testing.T) {
	t.Parallel()
	prior := parse(t, "+31612345678")

	n := prior
	if err := n.Scan(nil); err != nil || !n.IsZero() {
		t.Errorf("Scan(nil) = %q, %v; want zero", n, err)
	}
	n = prior
	if err := n.UnmarshalJSON([]byte("null")); err != nil || !n.IsZero() {
		t.Errorf("UnmarshalJSON(null) = %q, %v; want zero", n, err)
	}
	for _, src := range []any{int64(3212345678), 3.2, true} {
		n = prior
		if err := n.Scan(src); err == nil || n != prior {
			t.Errorf("Scan(%T) = %q, %v; want an error", src, n, err)
		}
	}
	for _, data := range []string{`3212345678`, `{}`, `["+3212345678"]`, `true`} {
		n = prior
		if err := n.UnmarshalJSON([]byte(data)); err == nil || n != prior {
			t.Errorf("UnmarshalJSON(%s) = %q, %v; want an error", data, n, err)
		}
	}
}

func TestWrite(t *testing.T) {
	t.Parallel()
	var stored phone.Number
	if err := stored.Scan("+12005550123"); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		n     phone.Number
		value driver.Value
		text  string
		json  string
	}{
		{"zero", phone.Number{}, nil, "", "null"},
		{"valid", parse(t, "012 34 56 78", "BE"), "+3212345678", "+3212345678", `"+3212345678"`},
		{"extension", parse(t, "+32 12 34 56 78 ext. 12"), "+3212345678", "+3212345678", `"+3212345678"`},
		{"invalid read", stored, "+12005550123", "+12005550123", `"+12005550123"`},
	}
	for _, tt := range tests {
		if v, err := tt.n.Value(); v != tt.value || err != nil {
			t.Errorf("%s: Value() = %#v, %v; want %#v", tt.name, v, err, tt.value)
		}
		if b, err := tt.n.MarshalText(); string(b) != tt.text || err != nil {
			t.Errorf("%s: MarshalText() = %q, %v; want %q", tt.name, b, err, tt.text)
		}
		if b, err := tt.n.MarshalJSON(); string(b) != tt.json || err != nil {
			t.Errorf("%s: MarshalJSON() = %s, %v; want %s", tt.name, b, err, tt.json)
		}
	}
}

type contact struct {
	Phone phone.Number  `json:"phone"`
	Alt   *phone.Number `json:"alt"`
	Work  phone.Number  `json:"work,omitzero"`
}

func TestJSONRoundTrip(t *testing.T) {
	t.Parallel()
	codecs := []struct {
		name      string
		marshal   func(any) ([]byte, error)
		unmarshal func([]byte, any) error
	}{
		{"encoding/json", json.Marshal, json.Unmarshal},
		{"encoding/json/v2", func(v any) ([]byte, error) { return jsonv2.Marshal(v) },
			func(b []byte, v any) error { return jsonv2.Unmarshal(b, v) }},
	}
	alt := parse(t, "+31612345678")
	tests := []struct {
		in   contact
		want string
	}{
		{contact{Phone: parse(t, "+3212345678"), Alt: &alt, Work: parse(t, "+12125550123")},
			`{"phone":"+3212345678","alt":"+31612345678","work":"+12125550123"}`},
		{contact{}, `{"phone":null,"alt":null}`},
	}
	for _, c := range codecs {
		for _, tt := range tests {
			b, err := c.marshal(tt.in)
			if err != nil || string(b) != tt.want {
				t.Errorf("%s: Marshal = %s, %v; want %s", c.name, b, err, tt.want)
				continue
			}
			other := parse(t, "+12125550123")
			got := contact{Phone: alt, Alt: &other, Work: alt}
			if tt.in.Work.IsZero() {
				got.Work = phone.Number{}
			}
			if err := c.unmarshal(b, &got); err != nil {
				t.Errorf("%s: Unmarshal(%s): %v", c.name, b, err)
				continue
			}
			if got.Phone != tt.in.Phone || got.Work != tt.in.Work || (got.Alt == nil) != (tt.in.Alt == nil) ||
				got.Alt != nil && *got.Alt != *tt.in.Alt {
				t.Errorf("%s: Unmarshal(%s) = %+v, want %+v", c.name, b, got, tt.in)
			}
		}
		var got contact
		for _, data := range []string{`{"phone":""}`, `{"phone":"0123"}`, `{"phone":12}`} {
			err := c.unmarshal([]byte(data), &got)
			if (err == nil) != (data == `{"phone":""}`) || !got.Phone.IsZero() {
				t.Errorf("%s: Unmarshal(%s) = %+v, %v", c.name, data, got, err)
			}
		}
	}
}
