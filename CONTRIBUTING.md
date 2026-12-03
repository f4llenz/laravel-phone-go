# Contributing

Run the checks CI runs before you open a pull request: `test -z "$(gofmt -l .)"`, `go mod tidy -diff`,
`go vet ./...`, `go run honnef.co/go/tools/cmd/staticcheck@2026.2.2 ./...` and `go test ./... -race`. The
tests use in-memory SQLite and need no services.

- Each Go block in the README that runs on its own is also an `Example` in `example_test.go`. Change both.
- Behaviour that differs from propaganistas/laravel-phone goes under "Differences from PHP", with a test.
- Add a line to `CHANGELOG.md` under `## Unreleased`. Create that heading above the latest release if it is missing.
- A real number that is judged wrongly is usually a metadata error. Reproduce it with nyaruka/phonenumbers
  alone and report it to [google/libphonenumber](https://github.com/google/libphonenumber).
