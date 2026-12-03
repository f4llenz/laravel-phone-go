package phone

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/validation"
)

// Rule validates a phone number field. It accepts numbers of the countries given to Country, or
// else of Config.DefaultCountries, or else of the country that the CountryField holds. With none
// of these it accepts any valid number in international format. International accepts every
// valid number: the countries and the country field then only say how to read a national number.
type Rule struct {
	countries     []string
	field         any    // the CountryField pointer
	path          string // the CountryField path, set by ResolveField
	international bool
	lenient       bool
	types         []Type
	notTypes      []Type
}

var _ validation.Rule = Rule{}

// Country adds countries the number must belong to, ISO 3166-1 alpha-2 in any case. They replace
// Config.DefaultCountries. An unknown code makes Validate and Parse return an error wrapping
// ErrUnknownCountry.
func (r Rule) Country(codes ...string) Rule {
	r.countries = slices.Concat(r.countries, codes)
	return r
}

// CountryField names the sibling field that holds the country of a national number. Inside the
// countries of the rule it picks the country to read the number in first; outside them it fails
// the field. With no countries it is the country the number must belong to.
func (r Rule) CountryField[F ~string](field *F) Rule {
	r.field, r.path = field, ""
	return r
}

// International accepts any valid number. The countries and the country field only say how to
// read a national number.
func (r Rule) International() Rule {
	r.international = true
	return r
}

// Lenient accepts a number whose length is possible (libphonenumber's IsPossibleNumber) instead
// of requiring it to be valid.
func (r Rule) Lenient() Rule {
	r.lenient = true
	return r
}

// Type requires the number to be of one of types. A TypeFixedLineOrMobile number counts as both
// TypeFixedLine and TypeMobile.
func (r Rule) Type(types ...Type) Rule {
	r.types = slices.Concat(r.types, types)
	return r
}

// NotType requires the number to be of none of types. A TypeFixedLineOrMobile number counts as
// both TypeFixedLine and TypeMobile.
func (r Rule) NotType(types ...Type) Rule {
	r.notTypes = slices.Concat(r.notTypes, types)
	return r
}

// Mobile is Type(TypeMobile).
func (r Rule) Mobile() Rule { return r.Type(TypeMobile) }

// FixedLine is Type(TypeFixedLine).
func (r Rule) FixedLine() Rule { return r.Type(TypeFixedLine) }

// Validate implements validation.Rule.
func (r Rule) Validate(ctx context.Context, field validation.Field) error {
	var country string
	if r.field != nil {
		if r.path == "" {
			panic("validation: phone.Rule.CountryField must be used inside validation.For")
		}
		country = text(field.Other(r.path))
	}
	cfg := From(ctx)
	_, err := r.check(cfg, text(field), country)
	if errors.Is(err, ErrInvalid) {
		return &validation.Failure{Rule: "phone", Message: cfg.Message}
	}
	return err
}

// Parse checks number as Validate does and returns it normalised. Use it in a handler after
// validation. country is the value of the rule's country field; a rule without CountryField
// ignores it. For text that the framework runs the rule on, Parse returns ErrInvalid exactly
// where Validate fails the field. The framework skips the rule on blank text and Parse does not:
// it returns ErrInvalid, so a handler checks an optional field for blank text first.
func (r Rule) Parse(ctx context.Context, number, country string) (Number, error) {
	if r.field == nil {
		country = ""
	}
	return r.check(From(ctx), number, country)
}

// ResolveField resolves the CountryField pointer during validation.For.
func (r Rule) ResolveField(resolve func(ptr any) string) validation.Rule {
	if r.field != nil {
		r.path = resolve(r.field)
	}
	return r
}

// text returns the string a handler passes to Parse: the bound value (Bound unwraps pointers), or
// else the input value, when it is a string kind, so that a named string type's MarshalText cannot
// change it; Field.String otherwise, as for a phone.Number field.
func text(f validation.Field) string {
	v := f.Value
	if bound, ok := f.Bound(); ok {
		v = bound
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.String {
		return rv.String()
	}
	return f.String()
}

// check returns the number when it passes the rule, ErrInvalid when it does not, and another
// error when the rule lists an unknown country.
func (r Rule) check(cfg Config, number, country string) (Number, error) {
	allow := cfg.DefaultCountries
	if len(r.countries) > 0 {
		allow = make([]string, len(r.countries))
		for i, c := range r.countries {
			code := strings.ToUpper(strings.TrimSpace(c))
			if !IsValidCountry(code) {
				return Number{}, fmt.Errorf("%w %q", ErrUnknownCountry, c)
			}
			allow[i] = code
		}
	}

	hints := allow
	switch code := strings.ToUpper(strings.TrimSpace(country)); {
	case code == "":
	case r.international:
		if IsValidCountry(code) {
			hints = append([]string{code}, allow...)
		}
	case !IsValidCountry(code):
		return Number{}, ErrInvalid
	case len(allow) == 0:
		allow, hints = []string{code}, []string{code}
	case !slices.Contains(allow, code):
		return Number{}, ErrInvalid
	default:
		hints = append([]string{code}, allow...)
	}

	n, got, err := resolve(number, hints, r.lenient)
	if err != nil {
		return Number{}, ErrInvalid
	}
	if !r.international && len(allow) > 0 && !slices.Contains(allow, got) {
		return Number{}, ErrInvalid
	}
	if len(r.types) > 0 && !n.IsOfType(r.types...) || n.IsOfType(r.notTypes...) {
		return Number{}, ErrInvalid
	}
	return n, nil
}
