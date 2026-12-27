# Changelog

All notable changes will be documented here.

## v0.3.0 - 2026-12-27

- Requires Laravel Go `go.laravel.com v0.7.0` (was `v0.4.0`). No API change in this package. On Laravel Go
  `v0.4.0` to `v0.6.0`, stay on v0.2.0.
- The framework now translates validation messages, so your application's `lang` files can translate
  `Config.Message` and the field's label.
- Requires `github.com/nyaruka/phonenumbers/v2` v2.1.3 (was v2.1.2), with libphonenumber metadata 9.0.46
  (was 9.0.45). Changes you may notice:
  - Guadeloupe, Saint Barthélemy and Saint Martin: every `+590 590` landline now has the country `GP`.
    Some had `BL` or `MF`, so `Country("BL")` and `Country("MF")` no longer accept them. Add `"GP"` to
    those rules to accept landlines.
  - Turkey: mobile numbers that start with `0572 0` to `0572 3`, `0575 4`, `0575 5` and `0575 7` are no
    longer valid.
  - Germany: some numbers in the `0490x` area codes, most of them longer ones, are no longer valid.
  - Isle of Man: mobile numbers that start with `07620` are now valid.
  - Taiwan: toll-free numbers that start with `00801` are now valid.
  - Norway: mobile numbers are formatted as `40 00 12 34` (was `400 01 234`).
  - Monaco: `International()` no longer groups the digits of numbers that start with `8`.
  - Austria, Brazil, Germany, Iran, Pakistan and Taiwan: some numbers typed with the country code and a
    leading `0` but no `+` are read differently. With `DE`, `490691234567` is now `+49691234567` (was
    `+49490691234567`). With `AT`, `430316123456` is now `+43316123456` (was invalid).

  Stored numbers still load.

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
