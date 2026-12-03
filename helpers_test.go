package phone_test

import (
	"context"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	phone "github.com/f4llenz/laravel-phone-go"
)

// newApp boots an application with pkg installed and the test routes under /api.
func newApp(t testing.TB, pkg *phone.Package, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
			route.Post("/phone", storePhone)
			route.Post("/typed", storeTyped[phone.Number])
			route.Post("/typed-ptr", storeTyped[*phone.Number])
			route.Post("/items", func(r *web.Request) *web.Response {
				if _, err := r.Validate[itemsForm](); err != nil {
					return web.Fail(err)
				}
				return web.JSON(map[string]any{})
			})
		}},
	}, with...)
}

// defaults returns the package with countries as its default countries.
func defaults(countries ...string) *phone.Package {
	return phone.New(func(cfg *phone.Config) { cfg.DefaultCountries = countries })
}

// route is what a request to the test routes validates with: the phone rule, after rule.Required
// when required is set. The rule's country field, if any, is the form's country.
type route struct {
	rule     func(country *string) phone.Rule
	required bool
}

type routeKey struct{}

// withRoute returns a copy of client whose requests validate with rt.
func withRoute(client *laraveltest.Client, rt route) *laraveltest.Client {
	return client.WithContext(func(ctx context.Context) context.Context {
		return context.WithValue(ctx, routeKey{}, rt)
	})
}

func (rt route) rules(country *string) []validation.Rule {
	if rt.required {
		return []validation.Rule{rule.Required, rt.rule(country)}
	}
	return []validation.Rule{rt.rule(country)}
}

// phoneForm is the request of the optional handler in the README: text input and a country field.
type phoneForm struct {
	Phone   string `json:"phone"`
	Country string `json:"country"`
}

func (f *phoneForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Phone, r.Value(routeKey{}).(route).rules(&f.Country)...)), nil
}

// storePhone validates a phoneForm and returns the number Rule.Parse normalises it to, or null
// when the phone is blank.
func storePhone(r *web.Request) *web.Response {
	form, err := r.Validate[phoneForm]()
	if err != nil {
		return web.Fail(err)
	}
	var number phone.Number
	if strings.TrimSpace(form.Phone) != "" {
		number, err = r.Value(routeKey{}).(route).rule(&form.Country).Parse(r.Context(), form.Phone, form.Country)
		if err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{"phone": number})
}

// typedForm holds an already normalised number in a typed field.
type typedForm[T phone.Number | *phone.Number] struct {
	Phone T `json:"phone"`
}

func (f *typedForm[T]) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Phone, r.Value(routeKey{}).(route).rules(nil)...)), nil
}

func storeTyped[T phone.Number | *phone.Number](r *web.Request) *web.Response {
	form, err := r.Validate[typedForm[T]]()
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"phone": form.Phone})
}

// itemsForm holds a list of nested forms, each with its own Rules.
type itemsForm struct {
	Items []item `json:"items"`
}

type item struct {
	Phone   string `json:"phone"`
	Country string `json:"country"`
}

func (f *item) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, phone.Rule{}.Country("BE", "FR").CountryField(&f.Country)))
}
