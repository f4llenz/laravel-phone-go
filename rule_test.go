package phone_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	phone "github.com/f4llenz/laravel-phone-go"
)

const phoneMessage = "The phone field must be a valid number."

// fixed is a rule without a country field.
func fixed(r phone.Rule) func(*string) phone.Rule {
	return func(*string) phone.Rule { return r }
}

// field is r with the form's country as its country field.
func field(r phone.Rule) func(*string) phone.Rule {
	return func(country *string) phone.Rule { return r.CountryField(country) }
}

// A ruleCase is one input to a rule. want is the E.164 the number normalises to, or "" when the
// field fails.
type ruleCase struct {
	name     string
	defaults []string
	rule     func(country *string) phone.Rule
	phone    string
	country  string
	want     string
}

// runRules checks every case through validation.Validate, Rule.Parse and an HTTP request, in an
// application of its own.
func runRules(t *testing.T, tests []ruleCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := newApp(t, defaults(tc.defaults...))
			ctx := client.Context()

			form := phoneForm{Phone: tc.phone, Country: tc.country}
			failed, err := validation.Validate(ctx, &form, rule.Field(&form.Phone, tc.rule(&form.Country)))
			if err != nil {
				t.Fatalf("Validate: %v", err)
			}
			n, parseErr := tc.rule(new(string)).Parse(ctx, tc.phone, tc.country)
			res := withRoute(client, route{rule: tc.rule}).
				PostJSON("/api/phone", map[string]string{"phone": tc.phone, "country": tc.country})

			if tc.want == "" {
				if got := failed.Messages("phone"); len(got) != 1 || got[0] != phoneMessage {
					t.Errorf("Validate: messages %q, want %q", got, phoneMessage)
				}
				if !errors.Is(parseErr, phone.ErrInvalid) {
					t.Errorf("Parse = %v, %v; want ErrInvalid", n, parseErr)
				}
				res.AssertStatus(422).AssertInvalid("phone").AssertInvalidMessage("phone", phoneMessage)
				return
			}
			if len(failed) != 0 {
				t.Errorf("Validate failed: %q", failed.Messages("phone"))
			}
			if parseErr != nil || n.E164() != tc.want {
				t.Errorf("Parse = %v, %v; want %s", n, parseErr, tc.want)
			}
			res.AssertOK().AssertJSONPath("phone", tc.want)
		})
	}
}

func TestRuleModes(t *testing.T) {
	t.Parallel()
	numbers := []string{"+32 12 34 56 78", "012 34 56 78", "+1 212 555 0123"}
	rows := []struct {
		name     string
		defaults []string
		rule     phone.Rule
		want     [3]string
	}{
		{"no countries", nil, phone.Rule{}, [3]string{"+3212345678", "", "+12125550123"}},
		{"Country BE", nil, phone.Rule{}.Country("BE"), [3]string{"+3212345678", "+3212345678", ""}},
		{"Country BE International", nil, phone.Rule{}.Country("BE").International(), [3]string{"+3212345678", "+3212345678", "+12125550123"}},
		{"Country US", nil, phone.Rule{}.Country("US"), [3]string{"", "", "+12125550123"}},
		{"default BE", []string{"BE"}, phone.Rule{}, [3]string{"+3212345678", "+3212345678", ""}},
		{"default BE, Country US", []string{"BE"}, phone.Rule{}.Country("US"), [3]string{"", "", "+12125550123"}},
		{"default BE, International", []string{"BE"}, phone.Rule{}.International(), [3]string{"+3212345678", "+3212345678", "+12125550123"}},
		{"Country be in lower case", nil, phone.Rule{}.Country(" be "), [3]string{"+3212345678", "+3212345678", ""}},
	}
	var tests []ruleCase
	for _, row := range rows {
		for i, number := range numbers {
			tests = append(tests, ruleCase{row.name + "/" + number, row.defaults, fixed(row.rule), number, "", row.want[i]})
		}
	}
	runRules(t, tests)
}

func TestRuleCountryField(t *testing.T) {
	t.Parallel()
	be, befr := []string{"BE"}, []string{"BE", "FR"}
	// Each row runs once with the list as Country and once with it as the default countries.
	lists := []struct {
		list          []string
		international bool
		country       string
		phone         string
		want          string
	}{
		{befr, false, "", "0470123456", "+32470123456"},
		{befr, false, "fr", "0470123456", "+33470123456"},
		{befr, false, "fr", "+32470123456", "+32470123456"},
		{befr, false, "US", "+32470123456", ""},
		{befr, false, "ZZ", "0470123456", ""},
		{be, false, "US", "+12125550123", ""},
		{be, false, "US", "2125550123", ""},
		{be, true, "US", "+12125550123", "+12125550123"},
		{be, true, "US", "2125550123", "+12125550123"},
		{be, true, "ZZ", "012 34 56 78", "+3212345678"},
	}
	var tests []ruleCase
	for _, row := range lists {
		name := strings.Join(row.list, ",") + "/" + row.country + "/" + row.phone
		inList := phone.Rule{}.Country(row.list...)
		inDefaults := phone.Rule{}
		if row.international {
			name = "International/" + name
			inList, inDefaults = inList.International(), inDefaults.International()
		}
		tests = append(tests,
			ruleCase{"Country/" + name, nil, field(inList), row.phone, row.country, row.want},
			ruleCase{"defaults/" + name, row.list, field(inDefaults), row.phone, row.country, row.want},
		)
	}
	noList := field(phone.Rule{})
	international := field(phone.Rule{}.International())
	tests = append(tests, []ruleCase{
		{"no list/fr", nil, noList, "0470123456", "fr", "+33470123456"},
		{"no list/US national", nil, noList, "2125550123", "US", "+12125550123"},
		{"no list/US with a Belgian national number", nil, noList, "0470123456", "US", ""},
		{"no list/US with a Belgian number", nil, noList, "+32470123456", "US", ""},
		{"no list/blank international", nil, noList, "+32470123456", "", "+32470123456"},
		{"no list/blank national", nil, noList, "0470123456", "", ""},
		{"no list/ZZ international", nil, noList, "+32470123456", "ZZ", ""},
		{"no list/ZZ national", nil, noList, "0470123456", "ZZ", ""},
		{"no list/001 non-geographic", nil, noList, "+80012345678", "001", ""},
		{"no list/International/US with a Belgian number", nil, international, "+3212345678", "US", "+3212345678"},
		{"no list/International/US national", nil, international, "2125550123", "US", "+12125550123"},
	}...)
	runRules(t, tests)

	t.Run("nested struct", func(t *testing.T) {
		t.Parallel()
		client := newApp(t, phone.New())
		input := []item{{"0470123456", "fr"}, {"+32470123456", "US"}}
		form := itemsForm{Items: input}
		failed, err := validation.Validate(client.Context(), &form)
		if err != nil {
			t.Fatal(err)
		}
		if got := failed.Messages("items.0.phone"); len(got) != 0 {
			t.Errorf("items.0.phone: %q, want no message", got)
		}
		if got := failed.Messages("items.1.phone"); len(got) != 1 {
			t.Errorf("items.1.phone: %q, want one message", got)
		}
		r := phone.Rule{}.Country("BE", "FR").CountryField(new(string))
		if n, err := r.Parse(client.Context(), input[0].Phone, input[0].Country); err != nil || n.E164() != "+33470123456" {
			t.Errorf("Parse(items.0) = %v, %v; want +33470123456", n, err)
		}
		if _, err := r.Parse(client.Context(), input[1].Phone, input[1].Country); !errors.Is(err, phone.ErrInvalid) {
			t.Errorf("Parse(items.1) = %v, want ErrInvalid", err)
		}
		client.PostJSON("/api/items", form).AssertStatus(422).AssertValid("items.0.phone").AssertInvalid("items.1.phone")
	})

	t.Run("rule.Each", func(t *testing.T) {
		t.Parallel()
		ctx := newApp(t, phone.New()).Context()
		type eachForm struct {
			Phones  []string `json:"phones"`
			Country string   `json:"country"`
		}
		for _, tc := range []struct {
			country string
			want    []string // E.164 per phone; "" fails
		}{
			{"fr", []string{"+33470123456", ""}},
			{"US", []string{"", ""}},
			{"", []string{"+32470123456", ""}},
		} {
			form := eachForm{Phones: []string{"0470123456", "+12125550123"}, Country: tc.country}
			r := phone.Rule{}.Country("BE", "FR").CountryField(&form.Country)
			failed, err := validation.Validate(ctx, &form, rule.Field(&form.Phones, rule.Each(r)))
			if err != nil {
				t.Fatal(err)
			}
			for i, number := range form.Phones {
				path := "phones." + strconv.Itoa(i)
				n, err := r.Parse(ctx, number, tc.country)
				if got := failed.Messages(path); (len(got) == 0) != (tc.want[i] != "") {
					t.Errorf("country %q, %s: messages %q, want E.164 %q", tc.country, path, got, tc.want[i])
				}
				if tc.want[i] == "" && !errors.Is(err, phone.ErrInvalid) || tc.want[i] != "" && n.E164() != tc.want[i] {
					t.Errorf("country %q: Parse(%q) = %v, %v; want %q", tc.country, number, n, err, tc.want[i])
				}
			}
		}
	})
}

func TestRuleUnknownCountry(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		defaults []string
		rule     phone.Rule
	}{
		{"no defaults", nil, phone.Rule{}.Country("UK")},
		{"default BE", []string{"BE"}, phone.Rule{}.Country("UK")},
		{"International", nil, phone.Rule{}.Country("UK").International()},
		{"with a known country", nil, phone.Rule{}.Country("BE", "UK")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := newApp(t, defaults(tc.defaults...))
			isUnknown := func(err error) bool {
				var failure *validation.Failure
				return errors.Is(err, phone.ErrUnknownCountry) && !errors.As(err, &failure) && strings.Contains(err.Error(), `"UK"`)
			}

			form := phoneForm{Phone: "+3212345678"}
			if _, err := validation.Validate(client.Context(), &form, rule.Field(&form.Phone, tc.rule)); !isUnknown(err) {
				t.Errorf("Validate: %v, want an error wrapping ErrUnknownCountry that names UK", err)
			}
			if _, err := tc.rule.Parse(client.Context(), "+3212345678", ""); !isUnknown(err) {
				t.Errorf("Parse: %v, want an error wrapping ErrUnknownCountry that names UK", err)
			}
			withRoute(client, route{rule: fixed(tc.rule)}).
				PostJSON("/api/phone", map[string]string{"phone": "+3212345678"}).AssertStatus(500)
		})
	}
}

func TestRuleDetectedRegion(t *testing.T) {
	t.Parallel()
	ca, us, caus := phone.Rule{}.Country("CA"), phone.Rule{}.Country("US"), phone.Rule{}.Country("CA", "US")
	runRules(t, []ruleCase{
		{"800 national/CA", nil, fixed(ca), "8005550123", "", ""},
		{"800 international/CA", nil, fixed(ca), "+18005550123", "", ""},
		{"800 national/US", nil, fixed(us), "8005550123", "", "+18005550123"},
		{"800 international/US", nil, fixed(us), "+18005550123", "", "+18005550123"},
		{"800 national/CA,US", nil, fixed(caus), "8005550123", "", "+18005550123"},
		{"800 international/CA,US", nil, fixed(caus), "+18005550123", "", "+18005550123"},
		{"212 national/CA", nil, fixed(ca), "2125550123", "", ""},
		{"212 international/CA", nil, fixed(ca), "+12125550123", "", ""},
		{"212 national/CA lenient", nil, fixed(ca.Lenient()), "2125550123", "", ""},
		{"212 international/CA lenient", nil, fixed(ca.Lenient()), "+12125550123", "", ""},
		{"200 national/US lenient", nil, fixed(us.Lenient()), "2005550123", "", "+12005550123"},
		{"200 international/US lenient", nil, fixed(us.Lenient()), "+12005550123", "", "+12005550123"},
		{"local-only/US lenient", nil, fixed(us.Lenient()), "5550123", "", "+15550123"},
		{"200 national/BE lenient", nil, fixed(phone.Rule{}.Country("BE").Lenient()), "2005550123", "", ""},
		{"200 international/BE lenient", nil, fixed(phone.Rule{}.Country("BE").Lenient()), "+12005550123", "", ""},
		{"local-only/BE lenient", nil, fixed(phone.Rule{}.Country("BE").Lenient()), "5550123", "", ""},
		{"242/BS lenient", nil, fixed(phone.Rule{}.Country("BS").Lenient()), "+12420000000", "", "+12420000000"},
		{"242/US lenient", nil, fixed(us.Lenient()), "+12420000000", "", ""},
	})
}

func TestRuleDialOutPrefix(t *testing.T) {
	t.Parallel()
	be := phone.Rule{}.Country("BE")
	runRules(t, []ruleCase{
		{"0031/BE", nil, fixed(be), "0031612345678", "", ""},
		{"0031/BE lenient", nil, fixed(be.Lenient()), "0031612345678", "", ""},
		{"+0032/BE", nil, fixed(be), "+0032 12 34 56 78", "", "+3212345678"},
		{"+0032/NL", nil, fixed(phone.Rule{}.Country("NL")), "+0032 12 34 56 78", "", ""},
		{"+0032/no country", nil, fixed(phone.Rule{}), "+0032 12 34 56 78", "", ""},
	})
}

func TestRuleLenientFirstValidCountry(t *testing.T) {
	t.Parallel()
	runRules(t, []ruleCase{
		{"BE,NL", nil, fixed(phone.Rule{}.Country("BE", "NL").Lenient()), "0612345678", "", "+31612345678"},
	})
}

func TestRuleLenientNotTypeUnknown(t *testing.T) {
	t.Parallel()
	runRules(t, []ruleCase{
		{"NL,BE", nil, fixed(phone.Rule{}.Country("NL", "BE").Lenient().NotType(phone.TypeUnknown)), "012345678", "", "+3212345678"},
	})
}

func TestRuleLenientCanonical(t *testing.T) {
	t.Parallel()
	runRules(t, []ruleCase{
		{"CO lenient", nil, fixed(phone.Rule{}.Country("CO").Lenient()), "006012345678", "", ""},
		{"CO", nil, fixed(phone.Rule{}.Country("CO")), "006012345678", "", ""},
	})
}

func TestRuleShortCodes(t *testing.T) {
	t.Parallel()
	be, de, us := phone.Rule{}.Country("BE"), phone.Rule{}.Country("DE"), phone.Rule{}.Country("US")
	runRules(t, []ruleCase{
		{"112/BE", nil, fixed(be), "112", "", ""},
		{"112/BE lenient", nil, fixed(be.Lenient()), "112", "", ""},
		{"911/US", nil, fixed(us), "911", "", ""},
		{"911/US lenient", nil, fixed(us.Lenient()), "911", "", ""},
		{"112/DE", nil, fixed(de), "112", "", ""},
		{"112/DE lenient", nil, fixed(de.Lenient()), "112", "", "+49112"},
	})
}

func TestRuleTypeAndNotType(t *testing.T) {
	t.Parallel()
	be, us := phone.Rule{}.Country("BE"), phone.Rule{}.Country("US")
	const mobile, fixedLine, both, possible = "0470 12 34 56", "012 34 56 78", "+1 212 555 0123", "2005550123"
	runRules(t, []ruleCase{
		{"Mobile/mobile", nil, fixed(be.Mobile()), mobile, "", "+32470123456"},
		{"Mobile/fixed line", nil, fixed(be.Mobile()), fixedLine, "", ""},
		{"FixedLine/fixed line", nil, fixed(be.FixedLine()), fixedLine, "", "+3212345678"},
		{"FixedLine/mobile", nil, fixed(be.FixedLine()), mobile, "", ""},
		{"Type list/fixed line", nil, fixed(be.Type(phone.TypeMobile, phone.TypeFixedLine)), fixedLine, "", "+3212345678"},
		{"NotType mobile/mobile", nil, fixed(be.NotType(phone.TypeMobile)), mobile, "", ""},
		{"NotType mobile/fixed line", nil, fixed(be.NotType(phone.TypeMobile)), fixedLine, "", "+3212345678"},
		{"both/mobile", nil, fixed(be.Type(phone.TypeMobile, phone.TypeFixedLine).NotType(phone.TypeMobile)), mobile, "", ""},
		{"both/fixed line", nil, fixed(be.Type(phone.TypeMobile, phone.TypeFixedLine).NotType(phone.TypeMobile)), fixedLine, "", "+3212345678"},
		{"FixedLineOrMobile/Mobile", nil, fixed(phone.Rule{}.Mobile()), both, "", "+12125550123"},
		{"FixedLineOrMobile/FixedLine", nil, fixed(phone.Rule{}.FixedLine()), both, "", "+12125550123"},
		{"FixedLineOrMobile/Type FixedLineOrMobile", nil, fixed(phone.Rule{}.Type(phone.TypeFixedLineOrMobile)), both, "", "+12125550123"},
		{"FixedLineOrMobile/NotType mobile", nil, fixed(phone.Rule{}.NotType(phone.TypeMobile)), both, "", ""},
		{"FixedLineOrMobile/NotType fixed line", nil, fixed(phone.Rule{}.NotType(phone.TypeFixedLine)), both, "", ""},
		{"TypeUnknown/strict", nil, fixed(us.Type(phone.TypeUnknown)), "2125550123", "", ""},
		{"TypeUnknown/lenient possible-only", nil, fixed(us.Lenient().Type(phone.TypeUnknown)), possible, "", "+12005550123"},
		{"TypeUnknown/lenient valid", nil, fixed(us.Lenient().Type(phone.TypeUnknown)), "2125550123", "", ""},
		{"Mobile/lenient possible-only", nil, fixed(us.Lenient().Mobile()), possible, "", ""},
		{"NotType unknown/lenient possible-only", nil, fixed(us.Lenient().NotType(phone.TypeUnknown)), possible, "", ""},
	})
}

func TestRuleBuildersCopy(t *testing.T) {
	t.Parallel()
	ctx := newApp(t, phone.New()).Context()
	// Three appends leave spare capacity, which a builder that appends in place would share.
	base := phone.Rule{}.Country("BE").Country("NL").Country("DE")
	fr, us := base.Country("FR"), base.Country("US")
	if _, err := fr.Parse(ctx, "+12125550123", ""); !errors.Is(err, phone.ErrInvalid) {
		t.Errorf("BE,NL,DE,FR accepts a US number after a sibling rule added US: %v", err)
	}
	if _, err := us.Parse(ctx, "+12125550123", ""); err != nil {
		t.Errorf("BE,NL,DE,US: %v", err)
	}

	types := phone.Rule{}.Type(phone.TypeTollFree).Type(phone.TypePager).Type(phone.TypeVoIP)
	mobile, _ := types.Type(phone.TypeMobile), types.Type(phone.TypeFixedLine)
	if _, err := mobile.Parse(ctx, "+32470123456", ""); err != nil {
		t.Errorf("Type(..., Mobile) after a sibling added FixedLine: %v", err)
	}
	notTypes := phone.Rule{}.NotType(phone.TypeTollFree).NotType(phone.TypePager).NotType(phone.TypeVoIP)
	notFixed, _ := notTypes.NotType(phone.TypeFixedLine), notTypes.NotType(phone.TypeMobile)
	if _, err := notFixed.Parse(ctx, "+32470123456", ""); err != nil {
		t.Errorf("NotType(..., FixedLine) after a sibling added Mobile: %v", err)
	}
}

type namedCountry string

// MarshalText returns other text than the string itself, as a named type may.
func (namedCountry) MarshalText() ([]byte, error) { return []byte("BE"), nil }

func TestRuleCountryFieldNamedString(t *testing.T) {
	t.Parallel()
	ctx := newApp(t, phone.New()).Context()
	f := struct {
		Phone   string       `json:"phone"`
		Country namedCountry `json:"country"`
	}{"+3212345678", "US"}
	r := phone.Rule{}.Country("BE").CountryField(&f.Country)
	failures, err := validation.Validate(ctx, &f, rule.Field(&f.Phone, r))
	if err != nil || len(failures) == 0 {
		t.Errorf("Validate with country US = %v, %v; want a failure", failures, err)
	}
	if _, err := r.Parse(ctx, f.Phone, string(f.Country)); !errors.Is(err, phone.ErrInvalid) {
		t.Errorf("Parse with country US = %v; want ErrInvalid", err)
	}
}

func TestRuleMessage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		pkg   *phone.Package
		field func(f *phoneForm) rule.FieldRules
		http  bool // the test route has the same rules
		want  string
	}{
		{"default", phone.New(), func(f *phoneForm) rule.FieldRules { return rule.Field(&f.Phone, phone.Rule{}) }, true, phoneMessage},
		{"Label", phone.New(), func(f *phoneForm) rule.FieldRules {
			return rule.Field(&f.Phone, phone.Rule{}).Label("mobile number")
		}, false, "The mobile number field must be a valid number."},
		{"Config.Message", phone.New(func(cfg *phone.Config) { cfg.Message = "Check the :attribute." }),
			func(f *phoneForm) rule.FieldRules { return rule.Field(&f.Phone, phone.Rule{}) }, true, "Check the phone."},
		{"empty Config.Message", phone.New(func(cfg *phone.Config) { cfg.Message = "" }),
			func(f *phoneForm) rule.FieldRules { return rule.Field(&f.Phone, phone.Rule{}) }, true, phoneMessage},
		{"rule.Message", phone.New(), func(f *phoneForm) rule.FieldRules {
			return rule.Field(&f.Phone, rule.Message(phone.Rule{}, "Give a real :attribute."))
		}, false, "Give a real phone."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := newApp(t, tc.pkg)
			form := phoneForm{Phone: "nope"}
			failed, err := validation.Validate(client.Context(), &form, tc.field(&form))
			if err != nil {
				t.Fatal(err)
			}
			if got := failed.Messages("phone"); len(got) != 1 || got[0] != tc.want {
				t.Errorf("messages %q, want %q", got, tc.want)
			}
			if tc.http {
				withRoute(client, route{rule: fixed(phone.Rule{})}).PostJSON("/api/phone", map[string]string{"phone": "nope"}).
					AssertStatus(422).AssertInvalidMessage("phone", tc.want)
			}
		})
	}
}

// The framework translates the message template and the label by their English text.
func TestRuleMessageTranslated(t *testing.T) {
	t.Parallel()
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{phone.New()},
		Translations: fstest.MapFS{"es.json": {Data: []byte(`{
			"The :attribute field must be a valid number.": "El campo :attribute debe ser un número válido.",
			"mobile number": "móvil"
		}`)}},
	}, laraveltest.Env(map[string]string{"APP_LOCALE": "es"}))
	form := phoneForm{Phone: "nope"}
	failed, err := validation.Validate(client.Context(), &form, rule.Field(&form.Phone, phone.Rule{}).Label("mobile number"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := failed.Messages("phone"), "El campo móvil debe ser un número válido."; len(got) != 1 || got[0] != want {
		t.Errorf("messages %q, want %q", got, want)
	}
}

func TestRuleNeedsPackage(t *testing.T) {
	t.Parallel()
	panicMessage := func(f func()) (msg string) {
		defer func() { msg, _ = recover().(string) }()
		f()
		return ""
	}
	withoutPackage := laraveltest.New(t, laravel.Options{}).Context()
	withPackage := newApp(t, phone.New()).Context()
	country := ""
	tests := []struct {
		name string
		call func()
		want string
	}{
		{"Validate without the package", func() {
			form := phoneForm{Phone: "+3212345678"}
			_, _ = validation.Validate(withoutPackage, &form, rule.Field(&form.Phone, phone.Rule{}))
		}, "install the package that registers them in laravel.Options.Packages"},
		{"Parse without the package", func() {
			_, _ = phone.Rule{}.Parse(withoutPackage, "+3212345678", "")
		}, "install the package that registers them in laravel.Options.Packages"},
		{"unresolved CountryField", func() {
			_ = phone.Rule{}.CountryField(&country).Validate(withPackage, validation.Field{Path: "phone", Value: "+3212345678", Present: true})
		}, "validation: phone.Rule.CountryField must be used inside validation.For"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := panicMessage(tc.call); !strings.Contains(got, tc.want) {
				t.Errorf("panic %q, want one containing %q", got, tc.want)
			}
		})
	}
	if _, err := (phone.Rule{}).CountryField(&country).Parse(withPackage, "+3212345678", "BE"); err != nil {
		t.Errorf("Parse with an unresolved CountryField: %v", err)
	}
}

func TestRuleTypedField(t *testing.T) {
	t.Parallel()
	const required = "The phone field is required."
	plain := fixed(phone.Rule{})
	blank := []map[string]any{{}, {"phone": nil}, {"phone": ""}}
	tests := []struct {
		name     string
		path     string
		required bool
		validate func(t *testing.T, client *laraveltest.Client, rules []validation.Rule) validation.Errors
		http     string // "" passes with a null phone; otherwise the message
		direct   string // "" passes; otherwise the message
	}{
		{"Number", "/api/typed", false, validateZero[phone.Number], "", phoneMessage},
		{"Number required", "/api/typed", true, validateZero[phone.Number], required, phoneMessage},
		{"*Number", "/api/typed-ptr", false, validateZero[*phone.Number], "", ""},
		{"*Number required", "/api/typed-ptr", true, validateZero[*phone.Number], required, required},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := newApp(t, phone.New())
			rt := route{rule: plain, required: tc.required}

			for _, body := range blank {
				res := withRoute(client, rt).PostJSON(tc.path, body)
				if tc.http == "" {
					res.AssertOK().AssertJSONPath("phone", nil)
				} else {
					res.AssertStatus(422).AssertInvalidMessage("phone", tc.http)
				}
			}

			got := tc.validate(t, client, rt.rules(nil)).Messages("phone")
			if tc.direct == "" && len(got) != 0 || tc.direct != "" && (len(got) != 1 || got[0] != tc.direct) {
				t.Errorf("Validate on the zero value: messages %q, want %q", got, tc.direct)
			}

			withRoute(client, rt).PostJSON(tc.path, map[string]any{"phone": "+32 470 12 34 56"}).
				AssertOK().AssertJSONPath("phone", "+32470123456")
			withRoute(client, rt).PostJSON(tc.path, map[string]any{"phone": "0470 12 34 56"}).
				AssertStatus(422).AssertInvalidMessage("phone", "The phone field is invalid.")
			withRoute(client, rt).PostJSON(tc.path, map[string]any{"phone": "+12005550123"}).
				AssertStatus(422).AssertInvalidMessage("phone", phoneMessage)
		})
	}
}

// validateZero runs rules through validation.Validate on a typed field that holds its zero value.
func validateZero[T phone.Number | *phone.Number](t *testing.T, client *laraveltest.Client, rules []validation.Rule) validation.Errors {
	t.Helper()
	var form typedForm[T]
	failed, err := validation.Validate(client.Context(), &form, rule.Field(&form.Phone, rules...))
	if err != nil {
		t.Fatal(err)
	}
	return failed
}

func TestRuleParse(t *testing.T) {
	t.Parallel()
	runRules(t, []ruleCase{
		{"country argument without CountryField", nil, fixed(phone.Rule{}.Country("BE")), "+3212345678", "US", "+3212345678"},
		{"default BE, blank country", []string{"BE"}, field(phone.Rule{}), "0470 12 34 56", "", "+32470123456"},
	})

	t.Run("blank", func(t *testing.T) {
		t.Parallel()
		client := newApp(t, defaults("BE"))
		bodies := []map[string]any{{"country": ""}, {"phone": nil}, {"phone": ""}, {"phone": "   "}}
		for _, body := range bodies {
			withRoute(client, route{rule: field(phone.Rule{})}).PostJSON("/api/phone", body).
				AssertOK().AssertJSONPath("phone", nil)
			withRoute(client, route{rule: field(phone.Rule{}), required: true}).PostJSON("/api/phone", body).
				AssertStatus(422).AssertInvalidMessage("phone", "The phone field is required.")
		}
		for _, text := range []string{"", "   "} {
			if _, err := (phone.Rule{}).Parse(client.Context(), text, ""); !errors.Is(err, phone.ErrInvalid) {
				t.Errorf("Parse(%q) = %v, want ErrInvalid", text, err)
			}
		}
	})
}

type namedPhone string

// MarshalText returns other text than the string itself, as a named type may.
func (namedPhone) MarshalText() ([]byte, error) { return []byte("+3212345678"), nil }

func TestRuleNamedPhone(t *testing.T) {
	t.Parallel()
	ctx := newApp(t, phone.New()).Context()
	f := struct {
		Phone *namedPhone `json:"phone"`
	}{new(namedPhone("bad"))}
	r := phone.Rule{}.Country("BE")
	failures, err := validation.Validate(ctx, &f, rule.Field(&f.Phone, r))
	if err != nil || len(failures) == 0 {
		t.Errorf("Validate of %q = %v, %v; want a failure", *f.Phone, failures, err)
	}
	if _, err := r.Parse(ctx, string(*f.Phone), ""); !errors.Is(err, phone.ErrInvalid) {
		t.Errorf("Parse of %q = %v; want ErrInvalid", *f.Phone, err)
	}
}

// boundCountry binds blank text to US, so its bound value differs from the input.
type boundCountry string

func (c *boundCountry) UnmarshalText(b []byte) error {
	if *c = boundCountry(strings.TrimSpace(string(b))); *c == "" {
		*c = "US"
	}
	return nil
}

type boundForm struct {
	Phone   string       `json:"phone"`
	Country boundCountry `json:"country"`
}

func (f *boundForm) phoneRule() phone.Rule {
	return phone.Rule{}.Country("BE").CountryField(&f.Country)
}

func (f *boundForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, f.phoneRule()))
}

func TestRuleBoundCountry(t *testing.T) {
	t.Parallel()
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{phone.New()},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Remove(middleware.ConvertEmptyStrings{}) // so "" reaches the binder
		},
		Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
			route.Post("/bound", func(r *web.Request) *web.Response {
				f, err := r.Validate[boundForm]()
				if err != nil {
					return web.Fail(err)
				}
				if _, err := f.phoneRule().Parse(r.Context(), f.Phone, string(f.Country)); err != nil {
					return web.Fail(err)
				}
				return web.JSON(map[string]string{"country": string(f.Country)})
			})
		}},
	})
	client.PostJSON("/api/bound", map[string]string{"phone": "+3212345678", "country": "BE"}).AssertStatus(200)
	client.PostJSON("/api/bound", map[string]string{"phone": "+3212345678", "country": ""}).
		AssertStatus(422).AssertInvalid("phone")
}
