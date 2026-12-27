package phone_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/nyaruka/phonenumbers/v2"

	phone "github.com/f4llenz/laravel-phone-go"
)

func parse(t *testing.T, in string, countries ...string) phone.Number {
	t.Helper()
	n, err := phone.Parse(in, countries...)
	if err != nil {
		t.Fatalf("Parse(%q, %q): %v", in, countries, err)
	}
	return n
}

func TestParse(t *testing.T) {
	t.Parallel()
	const (
		strict  = false
		lenient = true
	)
	tests := []struct {
		in        string
		countries []string
		lenient   bool
		want      string // E.164; "" means ErrInvalid
		country   string
		typ       phone.Type
		valid     bool
	}{
		{"012/34.56.78", []string{"BE"}, strict, "+3212345678", "BE", phone.TypeFixedLine, true},
		{"0470 12 34 56", []string{"BE"}, strict, "+32470123456", "BE", phone.TypeMobile, true},
		{"0470123456", []string{"BE", "FR"}, strict, "+32470123456", "BE", phone.TypeMobile, true},
		{"0470123456", []string{"FR", "BE"}, strict, "+33470123456", "FR", phone.TypeFixedLine, true},
		{"0612345678", []string{"BE", "NL"}, strict, "+31612345678", "NL", phone.TypeMobile, true},
		{"0612345678", []string{"BE", "NL"}, lenient, "+31612345678", "NL", phone.TypeMobile, true},
		{"012345678", []string{"NL", "BE"}, strict, "+3212345678", "BE", phone.TypeFixedLine, true},
		{"012345678", []string{"NL", "BE"}, lenient, "+3212345678", "BE", phone.TypeFixedLine, true},
		{"+1 212 555 0123", nil, strict, "+12125550123", "US", phone.TypeFixedLineOrMobile, true},
		{"+1 613 555 0123", nil, strict, "+16135550123", "CA", phone.TypeFixedLineOrMobile, true},
		{"613 555 0123", []string{"US"}, strict, "", "", 0, false},
		{"+39 02 36618300", nil, strict, "+390236618300", "IT", phone.TypeFixedLine, true},
		{"+800 1234 5678", nil, strict, "+80012345678", "", phone.TypeTollFree, true},
		{"+247501234", nil, strict, "+247501234", "AC", phone.TypeUAN, true},

		// Possible, not valid.
		{"+12005550123", nil, strict, "", "", 0, false},
		{"+12005550123", nil, lenient, "+12005550123", "", phone.TypeUnknown, false},
		{"2005550123", []string{"US"}, strict, "", "", 0, false},
		{"2005550123", []string{"US"}, lenient, "+12005550123", "", phone.TypeUnknown, false},
		{"0400 00 00 00", []string{"BE"}, strict, "", "", 0, false},
		{"0400 00 00 00", []string{"BE"}, lenient, "+32400000000", "BE", phone.TypeUnknown, false},
		{"5550123", []string{"US"}, strict, "", "", 0, false},
		{"5550123", []string{"US"}, lenient, "+15550123", "", phone.TypeUnknown, false},
		{"+12420000000", nil, strict, "", "", 0, false},
		{"+12420000000", nil, lenient, "+12420000000", "BS", phone.TypeUnknown, false},
		{"112", []string{"DE"}, strict, "", "", 0, false},
		{"112", []string{"DE"}, lenient, "+49112", "DE", phone.TypeUnknown, false},

		// The country is the detected region, not the hint.
		{"8005550123", []string{"CA"}, strict, "+18005550123", "US", phone.TypeTollFree, true},
		{"+18005550123", []string{"CA"}, strict, "+18005550123", "US", phone.TypeTollFree, true},
		{"8005550123", []string{"CA"}, lenient, "+18005550123", "US", phone.TypeTollFree, true},
		{"+18005550123", []string{"CA"}, lenient, "+18005550123", "US", phone.TypeTollFree, true},
		{"2125550123", []string{"CA"}, strict, "", "", 0, false},
		{"+12125550123", []string{"CA"}, strict, "+12125550123", "US", phone.TypeFixedLineOrMobile, true},
		{"2125550123", []string{"CA"}, lenient, "+12125550123", "US", phone.TypeFixedLineOrMobile, true},
		{"+12125550123", []string{"CA"}, lenient, "+12125550123", "US", phone.TypeFixedLineOrMobile, true},

		// Canonical E.164: a number whose E.164 text reads back as another number is rejected.
		{"006012345678", []string{"CO"}, strict, "", "", 0, false},
		{"006012345678", []string{"CO"}, lenient, "", "", 0, false},
		{"6012345678", []string{"CO"}, strict, "+576012345678", "CO", phone.TypeFixedLine, true},
		{"+320012345678", nil, lenient, "", "", 0, false},

		// Dial-out prefixes.
		{"0031612345678", []string{"BE"}, strict, "", "", 0, false},
		{"0031612345678", []string{"BE"}, lenient, "", "", 0, false},
		{"+0032 12 34 56 78", []string{"BE"}, strict, "+3212345678", "BE", phone.TypeFixedLine, true},
		{"+0032 12 34 56 78", []string{"BE"}, lenient, "+3212345678", "BE", phone.TypeFixedLine, true},
		{"+0032 12 34 56 78", []string{"NL"}, strict, "", "", 0, false},
		{"+0032 12 34 56 78", []string{"NL"}, lenient, "", "", 0, false},
		{"+0032 12 34 56 78", nil, strict, "", "", 0, false},
		{"+0032 12 34 56 78", nil, lenient, "", "", 0, false},

		// Short codes.
		{"112", []string{"BE"}, strict, "", "", 0, false},
		{"112", []string{"BE"}, lenient, "", "", 0, false},
		{"911", []string{"US"}, strict, "", "", 0, false},
		{"911", []string{"US"}, lenient, "", "", 0, false},

		// Invalid input.
		{"+999123456", nil, strict, "", "", 0, false},
		{"nope", nil, strict, "", "", 0, false},
		{"012345678", nil, strict, "", "", 0, false},
		{"012345678", nil, lenient, "", "", 0, false},
		{"", []string{"BE"}, strict, "", "", 0, false},
		{"+32" + strings.Repeat("1", 248), nil, lenient, "", "", 0, false},

		// Country codes: any case, spaces, unknown codes ignored.
		{"012345678", []string{"AQ", "BE"}, strict, "+3212345678", "BE", phone.TypeFixedLine, true},
		{"012345678", []string{"UK", "be"}, strict, "+3212345678", "BE", phone.TypeFixedLine, true},
		{"012345678", []string{" BE "}, strict, "+3212345678", "BE", phone.TypeFixedLine, true},

		// Text around the number is left to libphonenumber.
		{"invoice +31 6 12345678", nil, strict, "+31612345678", "NL", phone.TypeMobile, true},
		{"1-800-FLOWERS", []string{"US"}, strict, "+18003569377", "US", phone.TypeTollFree, true},
		{"tel:+31-20-123-4567;ext=12", nil, strict, "+31201234567", "NL", phone.TypeFixedLine, true},
		{"＋32 12 34 56 78", nil, strict, "+3212345678", "BE", phone.TypeFixedLine, true},
	}
	for _, tt := range tests {
		parseFunc, mode := phone.Parse, "Parse"
		if tt.lenient {
			parseFunc, mode = phone.ParseLenient, "ParseLenient"
		}
		n, err := parseFunc(tt.in, tt.countries...)
		if tt.want == "" {
			if !errors.Is(err, phone.ErrInvalid) || !n.IsZero() {
				t.Errorf("%s(%q, %q) = %q, %v; want ErrInvalid", mode, tt.in, tt.countries, n, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s(%q, %q): %v", mode, tt.in, tt.countries, err)
			continue
		}
		if n.E164() != tt.want || n.Country() != tt.country || n.Type() != tt.typ || n.IsValid() != tt.valid {
			t.Errorf("%s(%q, %q) = %s, country %q, %s, valid %t; want %s, %q, %s, %t", mode, tt.in, tt.countries,
				n, n.Country(), n.Type(), n.IsValid(), tt.want, tt.country, tt.typ, tt.valid)
		}
	}
}

func TestFormats(t *testing.T) {
	t.Parallel()
	be := parse(t, "012/34.56.78", "BE")
	it := parse(t, "+39 02 36618300")
	tests := []struct{ name, got, want string }{
		{"String", be.String(), "+3212345678"},
		{"E164", be.E164(), "+3212345678"},
		{"International", be.International(), "+32 12 34 56 78"},
		{"National", be.National(), "012 34 56 78"},
		{"RFC3966", be.RFC3966(), "tel:+32-12-34-56-78"},
		{"Italian National", it.National(), "02 3661 8300"},
		{"Italian E164", it.E164(), "+390236618300"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestFormatForCountry(t *testing.T) {
	t.Parallel()
	n := parse(t, "012/34.56.78", "BE")
	tests := []struct {
		from, country, mobile, mobilePlain string
	}{
		{"BE", "012 34 56 78", "012 34 56 78", "012345678"},
		{"nl", "00 32 12 34 56 78", "+32 12 34 56 78", "+3212345678"},
		{" US ", "011 32 12 34 56 78", "+32 12 34 56 78", "+3212345678"},
	}
	for _, tt := range tests {
		if got, err := n.FormatForCountry(tt.from); got != tt.country || err != nil {
			t.Errorf("FormatForCountry(%q) = %q, %v; want %q", tt.from, got, err, tt.country)
		}
		if got, err := n.FormatForMobileDialing(tt.from, true); got != tt.mobile || err != nil {
			t.Errorf("FormatForMobileDialing(%q, true) = %q, %v; want %q", tt.from, got, err, tt.mobile)
		}
		if got, err := n.FormatForMobileDialing(tt.from, false); got != tt.mobilePlain || err != nil {
			t.Errorf("FormatForMobileDialing(%q, false) = %q, %v; want %q", tt.from, got, err, tt.mobilePlain)
		}
	}

	for _, code := range []string{"XX", "UK", "001", ""} {
		for _, num := range []phone.Number{n, {}} {
			if got, err := num.FormatForCountry(code); got != "" || !errors.Is(err, phone.ErrUnknownCountry) {
				t.Errorf("%q.FormatForCountry(%q) = %q, %v; want ErrUnknownCountry", num, code, got, err)
			}
			if got, err := num.FormatForMobileDialing(code, true); got != "" || !errors.Is(err, phone.ErrUnknownCountry) {
				t.Errorf("%q.FormatForMobileDialing(%q) = %q, %v; want ErrUnknownCountry", num, code, got, err)
			}
		}
	}
	if _, err := n.FormatForCountry("XX"); !strings.Contains(err.Error(), `"XX"`) {
		t.Errorf("error %q does not name the code", err)
	}
}

func TestExtension(t *testing.T) {
	t.Parallel()
	n := parse(t, "+32 12 34 56 78 ext. 12")
	plain := parse(t, "+3212345678")
	if n.E164() != "+3212345678" || n.String() != "+3212345678" {
		t.Errorf("E164 = %q, String = %q; want +3212345678", n.E164(), n.String())
	}
	if !strings.HasSuffix(n.International(), " ext. 12") {
		t.Errorf("International = %q, want the suffix ext. 12", n.International())
	}
	if !strings.HasSuffix(n.National(), " ext. 12") {
		t.Errorf("National = %q, want the suffix ext. 12", n.National())
	}
	if n.RFC3966() != "tel:+32-12-34-56-78;ext=12" {
		t.Errorf("RFC3966 = %q", n.RFC3966())
	}
	if n.Equal(parse(t, "+32470123456")) {
		t.Errorf("%q Equal +32470123456", n)
	}
	if !n.Equal(plain) || n == plain {
		t.Errorf("Equal = %t, == %t; want true, false", n.Equal(plain), n == plain)
	}
	if !n.IsValid() || n.Type() != phone.TypeFixedLine || n.Country() != "BE" {
		t.Errorf("IsValid %t, Type %s, Country %q", n.IsValid(), n.Type(), n.Country())
	}
}

func TestIsOfCountryAndType(t *testing.T) {
	t.Parallel()
	us := parse(t, "+1 212 555 0123")
	mobile := parse(t, "0470 12 34 56", "BE")
	tollFree := parse(t, "8005550123", "CA")
	nonGeo := parse(t, "+800 1234 5678")
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{"US IsOfCountry(us)", us.IsOfCountry("us"), true},
		{"US IsOfCountry( US )", us.IsOfCountry(" US "), true},
		{"US IsOfCountry(CA)", us.IsOfCountry("CA"), false},
		{"US IsOfCountry(CA, US)", us.IsOfCountry("CA", "US"), true},
		{"US IsOfCountry()", us.IsOfCountry(), false},
		{"800 IsOfCountry(CA)", tollFree.IsOfCountry("CA"), false},
		{"800 IsOfCountry(CA, US)", tollFree.IsOfCountry("CA", "US"), true},
		{"+800 IsOfCountry()", nonGeo.IsOfCountry(""), false},
		{"+800 IsOfCountry(001)", nonGeo.IsOfCountry("001"), false},
		{"US IsOfType(FixedLine)", us.IsOfType(phone.TypeFixedLine), true},
		{"US IsOfType(Mobile)", us.IsOfType(phone.TypeMobile), true},
		{"US IsOfType(FixedLineOrMobile)", us.IsOfType(phone.TypeFixedLineOrMobile), true},
		{"US IsOfType(TollFree)", us.IsOfType(phone.TypeTollFree), false},
		{"US IsOfType()", us.IsOfType(), false},
		{"mobile IsOfType(Mobile)", mobile.IsOfType(phone.TypeMobile), true},
		{"mobile IsOfType(FixedLine)", mobile.IsOfType(phone.TypeFixedLine), false},
		{"mobile IsOfType(FixedLineOrMobile)", mobile.IsOfType(phone.TypeFixedLineOrMobile), false},
		{"mobile IsOfType(TollFree, Mobile)", mobile.IsOfType(phone.TypeTollFree, phone.TypeMobile), true},
		{"800 IsOfType(TollFree)", tollFree.IsOfType(phone.TypeTollFree), true},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s = %t, want %t", tt.name, tt.got, tt.want)
		}
	}
}

func TestZeroNumber(t *testing.T) {
	t.Parallel()
	var n phone.Number
	if !n.IsZero() || n.IsValid() || n.Country() != "" || n.Type() != phone.TypeUnknown {
		t.Errorf("zero: IsZero %t, IsValid %t, Country %q, Type %s", n.IsZero(), n.IsValid(), n.Country(), n.Type())
	}
	for name, got := range map[string]string{
		"String": n.String(), "E164": n.E164(), "International": n.International(),
		"National": n.National(), "RFC3966": n.RFC3966(),
	} {
		if got != "" {
			t.Errorf("zero %s = %q, want empty", name, got)
		}
	}
	if got, err := n.FormatForCountry("BE"); got != "" || err != nil {
		t.Errorf("zero FormatForCountry = %q, %v", got, err)
	}
	if got, err := n.FormatForMobileDialing("BE", true); got != "" || err != nil {
		t.Errorf("zero FormatForMobileDialing = %q, %v", got, err)
	}
	if n.IsOfCountry("BE") || n.IsOfType(phone.TypeFixedLine) {
		t.Error("zero is of a country or a fixed line")
	}
	if !n.Equal(phone.Number{}) || n.Equal(parse(t, "+3212345678")) || parse(t, "+3212345678").IsZero() {
		t.Error("zero Equal or IsZero is wrong")
	}
}

func TestIsValidCountry(t *testing.T) {
	t.Parallel()
	tests := []struct {
		code string
		want bool
	}{
		{"BE", true}, {"be", true}, {" Be ", true}, {"AC", true},
		{"UK", false}, {"ZZ", false}, {"001", false}, {"", false}, {"BEL", false},
	}
	for _, tt := range tests {
		if got := phone.IsValidCountry(tt.code); got != tt.want {
			t.Errorf("IsValidCountry(%q) = %t, want %t", tt.code, got, tt.want)
		}
	}
}

func TestAllRegionsRoundTrip(t *testing.T) {
	t.Parallel()
	regions := phonenumbers.GetSupportedRegions()
	if len(regions) < 200 {
		t.Fatalf("only %d supported regions", len(regions))
	}
	for region := range regions {
		example := phonenumbers.GetExampleNumber(region)
		if example == nil {
			t.Errorf("%s: no example number", region)
			continue
		}
		e164 := phonenumbers.Format(example, phonenumbers.E164)
		national := phonenumbers.Format(example, phonenumbers.NATIONAL)
		n, err := phone.Parse(e164)
		if err != nil {
			t.Errorf("%s: Parse(%q): %v", region, e164, err)
			continue
		}
		var stored phone.Number
		if err := stored.Scan(n.String()); err != nil || stored != n {
			t.Errorf("%s: Scan(%q) = %q, %v; want %q", region, n.String(), stored, err, n)
			continue
		}
		if stored.E164() != e164 || stored.National() != national {
			t.Errorf("%s: %q, national %q; want %q, %q", region, stored.E164(), stored.National(), e164, national)
		}
	}
}
