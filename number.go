package phone

import (
	"errors"
	"fmt"
	"strings"

	"github.com/nyaruka/phonenumbers/v2"
)

// A Number is a phone number. The zero Number is no number. Compare with Equal: == also compares
// the extension.
// A Number is not proof of validity: one read from storage or JSON may be invalid (see IsValid).
type Number struct{ e164, ext string }

var (
	// ErrInvalid: the text is not a valid phone number in the given countries.
	ErrInvalid = errors.New("phone: not a valid phone number")
	// ErrUnknownCountry: the country code is not one libphonenumber knows.
	ErrUnknownCountry = errors.New("phone: unknown country code")
)

// Parse reads number and returns it when it is valid. A number in international format
// ("+32 12 34 56 78") is read as written; only when that fails (as for "+0032 12 34 56 78") is it
// read with the countries, like a national number. A national number is read in each country in order; the
// first country it is valid for wins. The countries only say how to read the number: Country
// reports the region the number belongs to, which can differ ("8005550123" read with "CA" is a
// US number). Country codes are libphonenumber region codes (ISO 3166-1 alpha-2, plus a few such
// as AC, TA and XK) in any case; unknown codes are ignored.
func Parse(number string, countries ...string) (Number, error) {
	n, _, err := resolve(number, knownCountries(countries), false)
	return n, err
}

// ParseLenient is Parse, but only the length must be possible (libphonenumber's IsPossibleNumber),
// which includes local-only lengths such as US "5550123". A country the number is valid for
// still wins over one where it is only possible.
func ParseLenient(number string, countries ...string) (Number, error) {
	n, _, err := resolve(number, knownCountries(countries), true)
	return n, err
}

// IsValidCountry reports whether code is a region libphonenumber supports, in any case.
func IsValidCountry(code string) bool {
	return phonenumbers.GetSupportedRegions()[strings.ToUpper(strings.TrimSpace(code))]
}

func knownCountries(countries []string) []string {
	var known []string
	for _, c := range countries {
		if c = strings.ToUpper(strings.TrimSpace(c)); IsValidCountry(c) {
			known = append(known, c)
		}
	}
	return known
}

// resolve returns the number and the country the rule checks. hints are known, upper-case codes.
func resolve(number string, hints []string, lenient bool) (n Number, country string, err error) {
	accept := func(p, c *phonenumbers.PhoneNumber, e164 string) (Number, string, error) {
		country := phonenumbers.GetRegionCodeForNumber(c)
		if country == "" {
			for _, h := range hints {
				if phonenumbers.GetCountryCodeForRegion(h) == int(c.GetCountryCode()) {
					country = h
					break
				}
			}
		}
		return Number{e164: e164, ext: p.GetExtension()}, country, nil
	}

	if p, err := phonenumbers.Parse(number, ""); err == nil {
		c, e164, ok := canonical(p)
		if ok && (lenient && phonenumbers.IsPossibleNumber(c) || !lenient && phonenumbers.IsValidNumber(c)) {
			return accept(p, c, e164)
		}
		return Number{}, "", ErrInvalid
	}
	for _, h := range hints {
		p, err := phonenumbers.Parse(number, h)
		if err != nil {
			continue
		}
		if c, e164, ok := canonical(p); ok && phonenumbers.IsValidNumberForRegion(c, h) {
			return accept(p, c, e164)
		}
	}
	if lenient {
		for _, h := range hints {
			p, err := phonenumbers.Parse(number, h)
			if err != nil {
				continue
			}
			c, e164, ok := canonical(p)
			if ok && int(c.GetCountryCode()) == phonenumbers.GetCountryCodeForRegion(h) && phonenumbers.IsPossibleNumber(c) {
				return accept(p, c, e164)
			}
		}
	}
	return Number{}, "", ErrInvalid
}

// canonical formats n as E.164 and parses that text again with no region.
// ok is false when the re-parsed number does not format to the same text.
func canonical(n *phonenumbers.PhoneNumber) (c *phonenumbers.PhoneNumber, e164 string, ok bool) {
	e164 = phonenumbers.Format(n, phonenumbers.E164)
	c, err := phonenumbers.Parse(e164, "")
	if err != nil {
		return nil, "", false
	}
	return c, e164, phonenumbers.Format(c, phonenumbers.E164) == e164
}

// parsed returns the stored number with its extension, or nil for the zero Number.
func (n Number) parsed() *phonenumbers.PhoneNumber {
	if n.e164 == "" {
		return nil
	}
	p, _ := phonenumbers.Parse(n.e164, "")
	if n.ext != "" {
		ext := n.ext
		p.Extension = &ext
	}
	return p
}

// IsZero reports whether n is the zero Number, which is no number.
func (n Number) IsZero() bool { return n.e164 == "" }

// IsValid reports whether n is valid under the metadata in this build.
func (n Number) IsValid() bool {
	p := n.parsed()
	return p != nil && phonenumbers.IsValidNumber(p)
}

// Country returns the region the metadata detects for n, such as "BE". It is "" for the zero
// Number, for non-geographic numbers (+800) and when no region is detected.
func (n Number) Country() string {
	p := n.parsed()
	if p == nil {
		return ""
	}
	if r := phonenumbers.GetRegionCodeForNumber(p); r != phonenumbers.REGION_CODE_FOR_NON_GEO_ENTITY {
		return r
	}
	return ""
}

// IsOfCountry reports whether Country is one of countries, in any case.
func (n Number) IsOfCountry(countries ...string) bool {
	country := n.Country()
	if country == "" {
		return false
	}
	for _, c := range countries {
		if strings.ToUpper(strings.TrimSpace(c)) == country {
			return true
		}
	}
	return false
}

// Type returns the kind of line n belongs to; TypeUnknown for the zero Number.
func (n Number) Type() Type {
	p := n.parsed()
	if p == nil {
		return TypeUnknown
	}
	return Type(phonenumbers.GetNumberType(p))
}

// IsOfType reports whether n's type is one of types. A TypeFixedLineOrMobile number counts as
// both TypeFixedLine and TypeMobile.
func (n Number) IsOfType(types ...Type) bool {
	t := n.Type()
	for _, want := range types {
		if want == t || t == TypeFixedLineOrMobile && (want == TypeFixedLine || want == TypeMobile) {
			return true
		}
	}
	return false
}

// Equal reports whether n and other have the same E.164; the extension is ignored, as in PHP.
func (n Number) Equal(other Number) bool { return n.e164 == other.e164 }

// String returns the E.164 form, so fmt and templates print it.
func (n Number) String() string { return n.e164 }

// E164 returns the E.164 form, such as "+3212345678".
func (n Number) E164() string { return n.e164 }

// International returns the international format, such as "+32 12 34 56 78".
func (n Number) International() string { return n.format(phonenumbers.INTERNATIONAL) }

// National returns the national format, such as "012 34 56 78".
func (n Number) National() string { return n.format(phonenumbers.NATIONAL) }

// RFC3966 returns the RFC 3966 form, such as "tel:+32-12-34-56-78".
func (n Number) RFC3966() string { return n.format(phonenumbers.RFC3966) }

func (n Number) format(f phonenumbers.PhoneNumberFormat) string {
	p := n.parsed()
	if p == nil {
		return ""
	}
	return phonenumbers.Format(p, f)
}

// FormatForCountry returns n as dialled from country, such as "00 32 12 34 56 78" from "NL".
// An unknown country returns an error wrapping ErrUnknownCountry.
func (n Number) FormatForCountry(country string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(country))
	if !IsValidCountry(code) {
		return "", fmt.Errorf("%w %q", ErrUnknownCountry, country)
	}
	p := n.parsed()
	if p == nil {
		return "", nil
	}
	return phonenumbers.FormatOutOfCountryCallingNumber(p, code), nil
}

// FormatForMobileDialing returns n as dialled from a mobile phone in country, or "" when it
// cannot be dialled from there. An unknown country returns an error wrapping ErrUnknownCountry.
func (n Number) FormatForMobileDialing(country string, withFormatting bool) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(country))
	if !IsValidCountry(code) {
		return "", fmt.Errorf("%w %q", ErrUnknownCountry, country)
	}
	p := n.parsed()
	if p == nil {
		return "", nil
	}
	return phonenumbers.FormatNumberForMobileDialing(p, code, withFormatting), nil
}
