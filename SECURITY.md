# Security

## Report a problem

Please [report it privately on GitHub](https://github.com/alfredo/palabreria-cli/security/advisories/new). Do not open a public issue.

Only the latest release gets security fixes.

## What to inspect

- `palabreria.go` picks the words. It uses Go's `crypto/rand`, and `rand.Int` gives every word the same chance.
- `cmd/palabreria` is the command-line tool. It prints the password and does not open files or network connections.
- `cmd/wasm` is the same generator for the browser. The website runs it on the visitor's device.
- `go.mod` has no dependencies. Only Go's standard library is used.

## What protects a release

- GitHub builds the files from the tagged source. Nobody uploads them by hand.
- Every file has a signed record of the commit and workflow that built it.
- Tests, CodeQL, `gosec`, `zizmor`, `govulncheck` and OpenSSF Scorecard run on every change and every week.
- Workflows use exact commits of other people's actions, not version names that can change.

## What it does not protect against

A strong password does not help if you reuse it, type it into a fake website, or have malware on your device. Passwords printed in a terminal stay in its scrollback, so clear it on a shared computer.
