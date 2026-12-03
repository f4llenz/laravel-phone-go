// Package phone validates, normalises and stores phone numbers in a Laravel Go application.
package phone

import (
	"context"
	"fmt"
	"slices"
	"strings"

	laravel "go.laravel.com"
)

// DefaultMessage is the failure message unless Config.Message replaces it.
const DefaultMessage = "The :attribute field must be a valid number."

// Config is the package's settings.
type Config struct {
	// DefaultCountries are the countries a Rule without Country allows.
	// PHONE_DEFAULT_COUNTRIES sets them, separated by commas. Empty unless set.
	DefaultCountries []string
	// Message is the failure message template. It may use :attribute.
	Message string
}

// Package is the value to list in laravel.Options.Packages.
type Package struct{ configure []func(cfg *Config) }

// settings is the service the package registers; its type is the package's own, so
// laravel.ServicesOf finds it.
type settings struct{ cfg Config }

// New returns the package. Each configure function changes the settings read from the environment.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register implements laravel.Package.
func (p *Package) Register(app *laravel.Registrar) error {
	draft := Config{DefaultCountries: app.Env().List("PHONE_DEFAULT_COUNTRIES"), Message: DefaultMessage}
	for _, configure := range p.configure {
		configure(&draft)
	}
	cfg := draft
	cfg.DefaultCountries = slices.Clone(draft.DefaultCountries)
	for i, code := range cfg.DefaultCountries {
		code = strings.ToUpper(strings.TrimSpace(code))
		if !IsValidCountry(code) {
			return fmt.Errorf("the default country %q isn't a country code libphonenumber knows: use ISO 3166-1 alpha-2, such as GB", code)
		}
		cfg.DefaultCountries[i] = code
	}
	if cfg.Message == "" {
		cfg.Message = DefaultMessage
	}
	app.Services(&settings{cfg: cfg})
	return nil
}

// From returns the settings of the package that ctx's application installed.
// It panics if the application did not list the package.
func From(ctx context.Context) Config {
	cfg := laravel.ServicesOf[*settings](ctx).cfg
	cfg.DefaultCountries = slices.Clone(cfg.DefaultCountries)
	return cfg
}

var _ laravel.Package = (*Package)(nil)
