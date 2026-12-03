package phone_test

import (
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	phone "github.com/f4llenz/laravel-phone-go"
)

func TestRegister(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		env       map[string]string
		configure []func(*phone.Config)
		countries []string
		message   string
	}{
		{name: "no settings", message: phone.DefaultMessage},
		{name: "environment", env: map[string]string{"PHONE_DEFAULT_COUNTRIES": "be, us"}, countries: []string{"BE", "US"}, message: phone.DefaultMessage},
		{
			name: "configure override",
			env:  map[string]string{"PHONE_DEFAULT_COUNTRIES": "be"},
			configure: []func(*phone.Config){func(cfg *phone.Config) {
				cfg.DefaultCountries = append(cfg.DefaultCountries, " fr ")
				cfg.Message = "Check the :attribute."
			}},
			countries: []string{"BE", "FR"},
			message:   "Check the :attribute.",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := phone.From(newApp(t, phone.New(tc.configure...), laraveltest.Env(tc.env)).Context())
			if !slices.Equal(cfg.DefaultCountries, tc.countries) || cfg.Message != tc.message {
				t.Errorf("From = %q, %q; want %q, %q", cfg.DefaultCountries, cfg.Message, tc.countries, tc.message)
			}
		})
	}
}

func TestRegisterUnknownDefaultCountry(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		pkg  *phone.Package
	}{
		{"environment", map[string]string{"PHONE_DEFAULT_COUNTRIES": "BE, uk"}, phone.New()},
		{"configure", nil, phone.New(func(cfg *phone.Config) { cfg.DefaultCountries = []string{"UK"} })},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := laravel.New(laravel.Options{
				Config:   laraveltest.Config(),
				Env:      config.NewEnv(tc.env),
				Packages: []laravel.Package{tc.pkg},
			})
			if err == nil || !strings.Contains(err.Error(), `the default country "UK" isn't a country code libphonenumber knows`) {
				t.Fatalf("laravel.New: %v, want the unknown default country error", err)
			}
		})
	}
}

func TestPackageReusedByTwoApplications(t *testing.T) {
	t.Parallel()
	pkg := phone.New()
	first := newApp(t, pkg, laraveltest.Env(map[string]string{"PHONE_DEFAULT_COUNTRIES": "BE"}))
	second := newApp(t, pkg, laraveltest.Env(map[string]string{"PHONE_DEFAULT_COUNTRIES": "US"}))
	if got := phone.From(first.Context()).DefaultCountries; !slices.Equal(got, []string{"BE"}) {
		t.Errorf("first application: %q, want [BE]", got)
	}
	if got := phone.From(second.Context()).DefaultCountries; !slices.Equal(got, []string{"US"}) {
		t.Errorf("second application: %q, want [US]", got)
	}
}

func TestSettingsDoNotAlias(t *testing.T) {
	t.Parallel()
	want := []string{"BE", "FR"}
	tests := []struct {
		name   string
		change func(caller []string, kept *phone.Config, from phone.Config)
	}{
		{"(a) an element through the kept *Config", func(_ []string, kept *phone.Config, _ phone.Config) { kept.DefaultCountries[0] = "US" }},
		{"(b) the caller's slice", func(caller []string, _ *phone.Config, _ phone.Config) { caller[1] = "US" }},
		{"the kept Config's fields", func(_ []string, kept *phone.Config, _ phone.Config) {
			kept.DefaultCountries, kept.Message = []string{"US"}, "changed"
		}},
		{"the slice From returned", func(_ []string, _ *phone.Config, from phone.Config) { from.DefaultCountries[0] = "US" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			caller := []string{" be", "fr"}
			var kept *phone.Config
			ctx := newApp(t, phone.New(func(cfg *phone.Config) {
				cfg.DefaultCountries = caller
				kept = cfg
			})).Context()

			// (c) The settings are normalised in a copy: the caller's slice still reads " be".
			from := phone.From(ctx)
			if !slices.Equal(from.DefaultCountries, want) || caller[0] != " be" {
				t.Fatalf("From = %q, caller %q; want %q and an unchanged caller", from.DefaultCountries, caller, want)
			}
			tc.change(caller, kept, from)
			if got := phone.From(ctx); !slices.Equal(got.DefaultCountries, want) || got.Message != phone.DefaultMessage {
				t.Errorf("after the change From = %q, %q; want %q", got.DefaultCountries, got.Message, want)
			}
		})
	}

	t.Run("countries from the environment", func(t *testing.T) {
		t.Parallel()
		var kept *phone.Config
		ctx := newApp(t, phone.New(func(cfg *phone.Config) { kept = cfg }),
			laraveltest.Env(map[string]string{"PHONE_DEFAULT_COUNTRIES": "be,fr"})).Context()
		kept.DefaultCountries[0] = "US"
		if got := phone.From(ctx).DefaultCountries; !slices.Equal(got, want) {
			t.Errorf("From = %q, want %q", got, want)
		}
	})
}

func TestNewKeepsItsOwnCallbacks(t *testing.T) {
	t.Parallel()
	callbacks := []func(*phone.Config){func(cfg *phone.Config) { cfg.DefaultCountries = []string{"BE"} }}
	pkg := phone.New(callbacks...)
	callbacks[0] = func(cfg *phone.Config) { cfg.DefaultCountries = []string{"US"} }
	if got := phone.From(newApp(t, pkg).Context()).DefaultCountries; !slices.Equal(got, []string{"BE"}) {
		t.Errorf("DefaultCountries = %v after the caller replaced its callback; want [BE]", got)
	}
}
