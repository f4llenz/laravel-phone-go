package phone_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"

	phone "github.com/f4llenz/laravel-phone-go"
)

func Example() {
	n, err := phone.Parse("0470 12 34 56", "BE", "NL")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(n)                 // +32470123456
	fmt.Println(n.International()) // +32 470 12 34 56
	fmt.Println(n.National())      // 0470 12 34 56
	fmt.Println(n.Country())       // BE
	fmt.Println(n.Type())          // mobile
	// Output:
	// +32470123456
	// +32 470 12 34 56
	// 0470 12 34 56
	// BE
	// mobile
}

func ExampleParse() {
	n, err := phone.Parse("012/34.56.78", "BE")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(n.E164())          // +3212345678
	fmt.Println(n.International()) // +32 12 34 56 78
	fmt.Println(n.National())      // 012 34 56 78
	fmt.Println(n.RFC3966())       // tel:+32-12-34-56-78
	fmt.Println(n.Country())       // BE
	fmt.Println(n.Type())          // fixed_line
	// Output:
	// +3212345678
	// +32 12 34 56 78
	// 012 34 56 78
	// tel:+32-12-34-56-78
	// BE
	// fixed_line
}

func ExampleParse_countries() {
	// A national number is read in each country in order; the first one it is valid for wins.
	be, _ := phone.Parse("0470123456", "BE", "FR")
	fr, _ := phone.Parse("0470123456", "FR", "BE")
	fmt.Println(be, be.Type()) // +32470123456 mobile
	fmt.Println(fr, fr.Type()) // +33470123456 fixed_line

	// The countries say how to read the number. Country reports where it belongs.
	toll, _ := phone.Parse("8005550123", "CA")
	fmt.Println(toll.Country()) // US

	// A national number needs a country.
	_, err := phone.Parse("012 34 56 78")
	fmt.Println(errors.Is(err, phone.ErrInvalid)) // true
	// Output:
	// +32470123456 mobile
	// +33470123456 fixed_line
	// US
	// true
}

func ExampleParseLenient() {
	_, err := phone.Parse("555 0123", "US")
	fmt.Println(err) // phone: not a valid phone number

	n, _ := phone.ParseLenient("555 0123", "US")
	fmt.Println(n, n.IsValid(), n.Type()) // +15550123 false unknown
	// Output:
	// phone: not a valid phone number
	// +15550123 false unknown
}

func ExampleNumber_IsOfType() {
	n, _ := phone.Parse("+1 212 555 0123")
	fmt.Println(n.Type())                       // fixed_line_or_mobile
	fmt.Println(n.IsOfType(phone.TypeMobile))   // true
	fmt.Println(n.IsOfCountry("us", "ca"))      // true
	fmt.Println(n.IsOfType(phone.TypeTollFree)) // false
	// Output:
	// fixed_line_or_mobile
	// true
	// true
	// false
}

func ExampleNumber_FormatForCountry() {
	n, _ := phone.Parse("012 34 56 78", "BE")
	for _, from := range []string{"BE", "NL", "US"} {
		dialled, _ := n.FormatForCountry(from)
		mobile, _ := n.FormatForMobileDialing(from, false)
		fmt.Printf("%s: %s, %s\n", from, dialled, mobile)
	}

	_, err := n.FormatForCountry("UK")
	fmt.Println(errors.Is(err, phone.ErrUnknownCountry)) // true
	// Output:
	// BE: 012 34 56 78, 012345678
	// NL: 00 32 12 34 56 78, +3212345678
	// US: 011 32 12 34 56 78, +3212345678
	// true
}

func ExampleNumber_Equal() {
	a, _ := phone.Parse("+32 12 34 56 78 ext. 12")
	b, _ := phone.Parse("012/34.56.78", "BE")
	fmt.Println(a.International()) // +32 12 34 56 78 ext. 12
	fmt.Println(a.E164())          // +3212345678
	fmt.Println(a.Equal(b))        // true: Equal ignores the extension
	fmt.Println(a == b)            // false: == compares it
	// Output:
	// +32 12 34 56 78 ext. 12
	// +3212345678
	// true
	// false
}

func ExampleNumber_MarshalJSON() {
	type contact struct {
		Phone phone.Number  `json:"phone"`
		Fax   phone.Number  `json:"fax"`
		Alt   *phone.Number `json:"alt"`
		Work  phone.Number  `json:"work,omitzero"`
	}
	n, _ := phone.Parse("012 34 56 78", "BE")
	data, _ := json.Marshal(contact{Phone: n})
	fmt.Println(string(data))

	var c contact
	_ = json.Unmarshal([]byte(`{"phone":"+32 470 12 34 56","fax":"","alt":null}`), &c)
	fmt.Println(c.Phone, c.Fax.IsZero(), c.Alt == nil)
	// Output:
	// {"phone":"+3212345678","fax":null,"alt":null}
	// +32470123456 true true
}

func ExampleNumber_Scan() {
	var n phone.Number

	// Reading canonicalises but does not validate.
	err := n.Scan("+12005550123")
	fmt.Println(n, n.IsValid(), err) // +12005550123 false <nil>

	// Text that does not parse does not load.
	err = n.Scan("012345678")
	fmt.Println(err) // phone: not a valid phone number

	// NULL and "" are the zero Number, which writes NULL.
	err = n.Scan(nil)
	v, _ := n.Value()
	fmt.Println(n.IsZero(), v, err) // true <nil> <nil>
	// Output:
	// +12005550123 false <nil>
	// phone: not a valid phone number
	// true <nil> <nil>
}
