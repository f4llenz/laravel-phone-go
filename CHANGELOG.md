# Changelog

All notable changes will be documented here.

## v0.2.0 - 2026-12-18

- Requires Laravel Go `go.laravel.com v0.4.0` (was `v0.2.0`). No API change in this package.
- Requires `github.com/nyaruka/phonenumbers/v2` v2.1.2 (was v2.1.0), with libphonenumber metadata 9.0.45
  (was 9.0.44).
- Requires `golang.org/x/net` v0.64.0 (was v0.62.0) for GO-2026-7051 and GO-2026-7052.
- Documentation only: the README says which version to use on Laravel Go `v0.1.2`.

## v0.1.1 - 2026-12-04

- Requires Laravel Go `go.laravel.com v0.2.0` (was `v0.1.2`). No API change in this package.

## v0.1.0 - 2026-12-03

- First release: a port of propaganistas/laravel-phone 6.1.0 for Laravel Go `v0.1.2`, on
  `github.com/nyaruka/phonenumbers/v2` v2.1.0 (libphonenumber metadata 9.0.44). Adds `phone.Rule` with
  `Rule.Parse`, the `phone.Number` value type with `Parse`, `ParseLenient` and formatting, text, JSON and SQL
  encoding for model fields, and the package with `PHONE_DEFAULT_COUNTRIES` and `Config`.
