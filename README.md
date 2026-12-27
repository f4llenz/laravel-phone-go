# Laravel Phone for Go

[![Latest version](https://img.shields.io/github/v/release/f4llenz/laravel-phone-go?style=flat-square)](https://github.com/f4llenz/laravel-phone-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/f4llenz/laravel-phone-go/ci.yml?branch=main&label=tests&style=flat-square)](https://github.com/f4llenz/laravel-phone-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/f4llenz/laravel-phone-go.svg)](https://pkg.go.dev/github.com/f4llenz/laravel-phone-go)

Phone number validation, E.164 normalisation and a model field type for
[Laravel Go](https://laravel.com/go). A community port of
[propaganistas/laravel-phone](https://github.com/Propaganistas/Laravel-Phone) 6.1.0, built on
[nyaruka/phonenumbers/v2](https://github.com/nyaruka/phonenumbers), the Go port of Google's
libphonenumber.

This is a v0 release, and so is Laravel Go: the API can change before v1.0.

A rule for a form field:

```go
// A Belgian or Dutch mobile number.
rule.Field(&f.Phone, rule.Required, phone.Rule{}.Country("BE", "NL").Mobile())
```

A value to store and format:

```go
n, err := phone.Parse("0470 12 34 56", "BE", "NL")
if err != nil {
	log.Fatal(err)
}
fmt.Println(n)                 // +32470123456
fmt.Println(n.International()) // +32 470 12 34 56
fmt.Println(n.National())      // 0470 12 34 56
fmt.Println(n.Country())       // BE
fmt.Println(n.Type())          // mobile
```

[Installation](#installation) · [Validation](#validation) · [Normalising in a handler](#normalising-in-a-handler) ·
[The value type](#the-value-type) · [Model field](#model-field) · [Typed request fields](#typed-request-fields) ·
[From PHP to Go](#from-php-to-go) · [Differences from PHP](#differences-from-php) · [Metadata](#metadata)

## Installation

Requires Go 1.27 or newer. Built and tested with Laravel Go `go.laravel.com v0.7.0`.

```sh
go get github.com/f4llenz/laravel-phone-go
```

On Laravel Go `v0.1.2`, use v0.1.0: `go get github.com/f4llenz/laravel-phone-go@v0.1.0`. On Laravel
Go `v0.2.0`, use v0.1.1: `go get github.com/f4llenz/laravel-phone-go@v0.1.1`. On Laravel Go `v0.4.0`
to `v0.6.0`, use v0.2.0: `go get github.com/f4llenz/laravel-phone-go@v0.2.0`. Later versions require
`go.laravel.com v0.7.0`.

The package name is `phone`. Install it in `bootstrap/app.go`:

```go
import (
	phone "github.com/f4llenz/laravel-phone-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{phone.New()},
	}
}
```

The package has two settings, in `phone.Config`:

| Field | Environment | Default | Meaning |
| --- | --- | --- | --- |
| `DefaultCountries` | `PHONE_DEFAULT_COUNTRIES=BE,NL` | none | The countries a `Rule` without `Country` allows. |
| `Message` | none | `The :attribute field must be a valid number.` | The failure message. It may use `:attribute`. |

To change them in code, pass a function to `New`. It runs after the environment is read:

```go
Packages: []laravel.Package{
	phone.New(func(cfg *phone.Config) {
		cfg.DefaultCountries = []string{"BE", "NL"}
		cfg.Message = "Enter a valid :attribute."
	}),
},
```

Country codes are libphonenumber region codes, in any case: ISO 3166-1 alpha-2, plus a few such as
`AC`, `TA` and `XK`. A default country that libphonenumber does not
know stops the application at startup with an error that names it. `phone.From(ctx)` returns the
settings of the running application.

The rule and `Rule.Parse` need the package: without it they panic with the framework's message that
says to add it. `phone.Parse`, `phone.Number` and the model field work without it.

## Validation

There is no string rule such as `phone:US,BE`. The rule is a Go value, `phone.Rule`, built with
methods. Each method returns a copy.

| Go | PHP |
| --- | --- |
| `phone.Rule{}` | `phone`, `new Phone` |
| `phone.Rule{}.Country("US", "BE")` | `phone:US,BE`, `->country(['US', 'BE'])` |
| `phone.Rule{}.CountryField(&f.Country)` | `phone:custom_country_field`, `->countryField('custom_country_field')` |
| `phone.Rule{}.International()` | `phone:INTERNATIONAL`, `->international()` |
| `phone.Rule{}.Lenient()` | `phone:LENIENT`, `->lenient()` |
| `phone.Rule{}.Type(phone.TypeMobile)` | `phone:mobile`, `->type('mobile')` |
| `phone.Rule{}.NotType(phone.TypeMobile)` | `phone:!mobile`, `->notType('mobile')` |
| `phone.Rule{}.Mobile()` | `->mobile()` |
| `phone.Rule{}.FixedLine()` | `->fixed_line()` |

What the rule accepts:

- The countries given to `Country`, or else `Config.DefaultCountries`, are an allowlist: the number
  must belong to one of them. A national number is read in each country in order, and the first
  country it is valid for wins.
- With no countries and no country field, it accepts any valid number in international format.
- `International()` accepts any valid number. The countries and the country field then only say how
  to read a national number.
- `Lenient()` checks only that the length is possible (libphonenumber's `IsPossibleNumber`), not
  that the number is valid.
- `Type` requires one of the types and `NotType` none of them. A `TypeFixedLineOrMobile` number
  counts as both `TypeFixedLine` and `TypeMobile`. `Type` and `NotType` on one rule both apply.
- An unknown code in `Country`, such as `UK`, is a programming error, not a failed field:
  validation returns an error that wraps `phone.ErrUnknownCountry` and names the code, and the
  request ends with a server error.

For a rule with no country field:

| Rule | `+32 12 34 56 78` | `012 34 56 78` | `+1 212 555 0123` |
| --- | --- | --- | --- |
| `Rule{}` (no default countries) | pass | fail, no country to read it in | pass |
| `Rule{}.Country("BE")` | pass | pass | fail, not Belgian |
| `Rule{}.Country("BE").International()` | pass | pass | pass |
| `Rule{}.Country("US")` | fail | fail | pass |

A country field holds the country of a national number. `CountryField` takes a pointer to a
sibling string field, as the framework's own rules do (`rule.Same(&f.Other)`), so the rule must be
used inside `validation.For`. Its value is trimmed and read in any case:

- Blank: the rule behaves as if it had no country field.
- Inside the allowlist: it is the first country to read a national number in.
- Outside the allowlist, or a code libphonenumber does not know (`ZZ`): the field fails.
- With no allowlist: the number must belong to that country.
- With `International()`: it is only the first country to read a national number in. It never
  fails the field, and an unknown code is ignored.

The failure message is `Config.Message`. The framework fills in `:attribute` from the field name or
its `Label`. For one field, wrap the rule: `rule.Message(phone.Rule{}, "Give a real :attribute.")`.
To translate the message or a label, add its English text as a key in your application's `lang` files,
such as `lang/es.json`, and register the files with `Translations` in `laravel.Options`.

## Normalising in a handler

Validation does not change the field. To store the number, call `Rule.Parse` with the same rule
after validation. It runs the same checks with the same countries, default countries, country
field and `Lenient`, and returns the number:

```go
type StoreContact struct {
	Phone   string `json:"phone"`
	Country string `json:"country"`
}

func (f *StoreContact) phoneRule() phone.Rule {
	return phone.Rule{}.CountryField(&f.Country).Mobile()
}

func (f *StoreContact) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, f.phoneRule())) // optional: no rule.Required
}

func storeContact(r *web.Request) *web.Response {
	form, err := r.Validate[StoreContact]()
	if err != nil {
		return web.Fail(err)
	}
	var number phone.Number // stays zero, and stores NULL, when the phone was left blank
	if strings.TrimSpace(form.Phone) != "" {
		number, err = form.phoneRule().Parse(r.Context(), form.Phone, form.Country)
		if err != nil {
			return web.Fail(err)
		}
	}
	// ...
}
```

The framework skips a rule when the field is missing, `null` or blank, so an optional field reaches
the handler blank. `Rule.Parse` is not skipped: it returns `phone.ErrInvalid` for blank text, so
check for it first, as above. With `rule.Required` the field is never blank in the handler.

`Rule.Parse`'s last argument is the country field's value. A rule without `CountryField` ignores
it.

`phone.Parse(form.Phone, form.Country)` is not the same call: it knows nothing of the rule's
countries, the default countries or `Lenient`. With default country `BE` and a blank country field,
`0470 12 34 56` passes the rule, `phone.Parse` returns `ErrInvalid`, and `Rule.Parse` returns
`+32470123456`.

## The value type

`phone.Number` is an immutable value that holds a number in E.164 and its extension. The zero
`Number` is no number. `phone.Parse` returns a valid number or `phone.ErrInvalid`:

```go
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
```

A number in international format is read as written, and the countries are not used. Only when
that read fails, as for `+0032 12 34 56 78`, is the text read with the countries like a national
number (with `BE` it is `+3212345678`). A national number needs at least one country. Unknown
country codes are ignored:

```go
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
```

`Country()` is the region libphonenumber detects. It is `""` for the zero `Number`, for
non-geographic numbers such as `+800 1234 5678`, and when no region is detected.

`phone.ParseLenient` checks only that the length is possible, like `Rule.Lenient()`:

```go
_, err := phone.Parse("555 0123", "US")
fmt.Println(err) // phone: not a valid phone number

n, _ := phone.ParseLenient("555 0123", "US")
fmt.Println(n, n.IsValid(), n.Type()) // +15550123 false unknown
```

Type and country checks:

```go
n, _ := phone.Parse("+1 212 555 0123")
fmt.Println(n.Type())                       // fixed_line_or_mobile
fmt.Println(n.IsOfType(phone.TypeMobile))   // true
fmt.Println(n.IsOfCountry("us", "ca"))      // true
fmt.Println(n.IsOfType(phone.TypeTollFree)) // false
```

`phone.Type` has the libphonenumber types, from `TypeFixedLine` to `TypeUnknown`. Its `String`
method returns the name PHP accepts, such as `fixed_line`.

### Formatting

`String` and `E164` return E.164, so `fmt` and templates print it. `International`, `National` and
`RFC3966` include the extension. On the zero `Number` every format is `""`.

`FormatForCountry` formats the number to be dialled from a country, and `FormatForMobileDialing`
to be dialled from a mobile phone there, with or without formatting. Both return an error wrapping
`phone.ErrUnknownCountry` for a country libphonenumber does not know:

```go
n, _ := phone.Parse("012 34 56 78", "BE")
for _, from := range []string{"BE", "NL", "US"} {
	dialled, _ := n.FormatForCountry(from)
	mobile, _ := n.FormatForMobileDialing(from, false)
	fmt.Printf("%s: %s, %s\n", from, dialled, mobile)
}

_, err := n.FormatForCountry("UK")
fmt.Println(errors.Is(err, phone.ErrUnknownCountry)) // true
```

Output:

```text
BE: 012 34 56 78, 012345678
NL: 00 32 12 34 56 78, +3212345678
US: 011 32 12 34 56 78, +3212345678
true
```

### Equality

Compare numbers with `Equal`. It compares E.164 and ignores the extension, as PHP's `equals`
does. `==` also compares the extension:

```go
a, _ := phone.Parse("+32 12 34 56 78 ext. 12")
b, _ := phone.Parse("012/34.56.78", "BE")
fmt.Println(a.International()) // +32 12 34 56 78 ext. 12
fmt.Println(a.E164())          // +3212345678
fmt.Println(a.Equal(b))        // true: Equal ignores the extension
fmt.Println(a == b)            // false: == compares it
```

## Model field

`phone.Number` implements `sql.Scanner` and `driver.Valuer`, so it is a model field with nothing to
register. The column holds the number as text, in libphonenumber's E.164 format. A lenient parse
or a stored value can be longer than E.164's 15 digits (`ParseLenient("+6421123456711111")`
succeeds and is 17 characters), so do not size the column to 16 characters:

```go
type Contact struct {
	ID    int64         `json:"id"`
	Phone phone.Number  `json:"phone"` // table.String("phone")
	Alt   *phone.Number `json:"alt"`   // table.String("alt").Nullable(); nil for NULL
}
```

The zero `Number` writes `NULL`, so on a `NOT NULL` column it fails in the database. `NULL` and `''`
read as the zero `Number`, and a `*phone.Number` reads `NULL` as `nil`. The extension is not
stored.

`WhereEq("phone", phone.Number{})` binds `NULL`, and `phone = NULL` matches no row. Find the rows
without a number with `WhereNull`:

```go
model.Query[Contact]().WhereEq("phone", number).Get(ctx)
model.Query[Contact]().WhereNull("phone").Get(ctx)
```

Reading a column, JSON or text parses and canonicalises the number but does not validate it. A
number stored while it was valid still loads, and saves unchanged, after a metadata update makes it
invalid. Validate at the input boundary, with the rule, `Rule.Parse` or `phone.Parse`:

```go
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
```

JSON is the E.164 string, and `null` for the zero `Number`. `""` and `null` read as zero, and
`omitzero` leaves a zero `Number` out:

```go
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
```

Output:

```text
{"phone":"+3212345678","fax":null,"alt":null}
+32470123456 true true
```

To show users the number as they typed it, keep two plain `string` columns, such as `phone` and
`phone_country`, and call `phone.Parse(c.Phone, c.PhoneCountry)` when you need the number.

## Typed request fields

Request fields that take user input are `string`, validated with the rule and normalised with
`Rule.Parse`. A field typed `phone.Number` is for a value that is already normalised. The
framework binds it through `UnmarshalText` before any rule runs, so national input such as
`0470 12 34 56` fails with the framework's "The phone field is invalid." The rule still runs on a
bound field, on its E.164 text.

Empty typed fields:

| Field | HTTP input missing, `null` or `""` | `validation.Validate` on a struct holding the zero value |
| --- | --- | --- |
| `phone.Number` | passes; the rule is skipped | fails with the phone message |
| `phone.Number` with `rule.Required` | "is required" | fails with the phone message |
| `*phone.Number` | passes | `nil` passes; the rule is skipped |
| `*phone.Number` with `rule.Required` | "is required" | `nil` fails with "is required" |

The framework does not see a zero `Number` as blank in direct struct validation, so the rule gets
empty text and fails it. Use `*phone.Number` for an optional typed field.

## From PHP to Go

| PHP | Go |
| --- | --- |
| `composer require`, the service provider | `go get`, `phone.New()` in `Packages` |
| `Phone::setDefaultCountry(['BE', 'US'])` | `PHONE_DEFAULT_COUNTRIES=BE,US` or `Config.DefaultCountries` |
| The `validation.phone` language line | `Config.Message`, translated in `lang/*.json`; `rule.Message` for one field |
| The `phone` rule and the `Phone` rule class | `phone.Rule`, see [Validation](#validation) |
| The implicit `{field}_country` field | Not ported; use `CountryField` |
| `new PhoneNumber($number, $country)`, `phone($number, $country)` | `phone.Parse(number, countries...)` |
| `(new PhoneNumber(...))->lenient()` | `phone.ParseLenient(number, countries...)` |
| `formatE164()`, `formatInternational()`, `formatNational()`, `formatRFC3966()` | `E164()`, `International()`, `National()`, `RFC3966()` |
| `format($format)` | The four methods above |
| `formatForCountry($country)` | `FormatForCountry(country)` |
| `formatForMobileDialingInCountry($country, $withFormatting)` | `FormatForMobileDialing(country, withFormatting)` |
| `getCountry()`, `isOfCountry(...)` | `Country()`, `IsOfCountry(...)` |
| `getType()`, `isOfType(...)` | `Type()`, `IsOfType(...)` |
| `isValid()` | `IsValid()` |
| `equals($other)`, `notEquals($other)` | `a.Equal(b)`, `!a.Equal(b)` |
| `(string) $phone`, `jsonSerialize()` | `String()`, `MarshalJSON()` |
| `E164PhoneNumberCast` | A `phone.Number` or `*phone.Number` model field |
| `RawPhoneNumberCast` | Not ported; two `string` columns |
| `getRawNumber()` | Not ported; the raw text is not kept |
| `toLibPhoneObject()`, `Macroable` | Not ported |

## Differences from PHP

These are deliberate.

- **Unknown rule country.** PHP's string rule drops an unknown code: `phone:UK` uses the default
  countries, or with none accepts any valid international number. `->country('UK')` fails every
  number. Here `Rule{}.Country("UK")` is an error that names the code, with or without default
  countries or `International()`.
- **Country field.** In PHP the field's value is put in front of the rule's countries, so a request
  widens the list, and an unknown value such as `ZZ` is ignored next to a list. Here, without
  `International()`, the value must be inside the allowlist, and `ZZ` fails the field so the user
  sees the wrong choice. With `International()` the value is only a hint, as in PHP.
- **No implicit `{field}_country`.** Only an explicit `CountryField`.
- **Detected region in lenient mode.** PHP takes the country it read the number in as the number's
  country when the length is possible: `2125550123` passes `phone:CA,LENIENT`. `+12005550123` fails
  `phone:US,LENIENT` while `2005550123` passes. Here the detected region wins, so the first fails,
  and a number with no detected region is treated alike in both spellings, so both of the others
  pass.
- **Lenient reading order.** PHP's lenient mode reads a national number in the first country where
  its length is possible: `0612345678` with `BE,NL` is `+32612345678`. Here a country the number is
  valid for comes first: `+31612345678`. For the same reason `012345678` with `NL,BE` is
  `+3112345678` of unknown type in PHP and fails `notType('unknown')`; here it is `+3212345678`, a
  fixed line, and passes `NotType(TypeUnknown)`.
- **Numbers that do not read back.** PHP's lenient mode accepts `006012345678` with `CO` and formats
  it as `+5706012345678`, which reads back as another number. Here every number is checked to read
  back as itself, and this one is rejected in both modes.
- **Dial-out prefixes.** `0031612345678` with `BE`: PHP's strict mode rejects it and lenient mode
  accepts it as `+31612345678`. Here both modes reject it: in lenient mode the country must have the
  number's calling code.
- **Raw cast.** `RawPhoneNumberCast` is not ported; the column is E.164.
- **Reading stored numbers.** PHP's E.164 cast throws on read when no country is detected
  (`+12005550123`). Here the row loads with `IsValid()` false and saves again.
- **Empty values.** PHP's casts map every falsy value to `null` in both directions. Here the zero
  `Number` is no number: it writes `NULL` and JSON `null`, and `NULL`, `''` and `null` read as zero.
  On a `NOT NULL` column a zero `Number` fails in the database. Use `*phone.Number` for a nullable
  column if you prefer `nil`.
- **`Type` with `NotType`.** PHP throws `LogicException`. Here both apply.
- **Package and messages.** The PHP rule works without the service provider, and its message is
  translated. Here the rule needs the package, and there is one English message template, which your
  application's `lang` files can translate.
- **Unknown format country.** `FormatForCountry` and `FormatForMobileDialing` return
  `ErrUnknownCountry` where PHP throws.

## Metadata

Which numbers are valid, and their types and regions, come from the libphonenumber metadata in the
`nyaruka/phonenumbers/v2` version your `go.mod` selects. This package's `go.mod` sets the minimum
version: v2.1.3, with metadata 9.0.46. Your application can select a newer one:

```sh
go get -u github.com/nyaruka/phonenumbers/v2
```

Reads do not validate, so a change in which numbers are valid cannot make a stored number
unreadable or unsaveable. Two kinds of metadata change can: one that removes a number's calling
code, and one that changes a national-prefix rule so that the stored text no longer reads back as
itself. Such a row fails to load.

## Contributing

See [CONTRIBUTING](CONTRIBUTING.md). To report a vulnerability, see [SECURITY](SECURITY.md).

## Changelog

See [CHANGELOG](CHANGELOG.md).

## Credits

- [Propaganistas](https://github.com/Propaganistas) wrote [Laravel Phone](https://github.com/Propaganistas/Laravel-Phone), which this package ports.
- [nyaruka/phonenumbers](https://github.com/nyaruka/phonenumbers) and Google's [libphonenumber](https://github.com/google/libphonenumber) read the numbers and hold the metadata.
- For Rust, see [laravel-phone-rust](https://github.com/mischasigtermans/laravel-phone-rust).

## License

MIT. See [License File](LICENSE.md).
