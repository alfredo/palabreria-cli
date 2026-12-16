# Palabrería

[![Checks](https://github.com/alfredo/palabreria-cli/actions/workflows/checks.yml/badge.svg)](https://github.com/alfredo/palabreria-cli/actions/workflows/checks.yml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/alfredo/palabreria-cli/badge)](https://scorecard.dev/viewer/?uri=github.com/alfredo/palabreria-cli)

Makes strong passwords from Spanish, Mexican Spanish, Italian, English and Japanese onomatopoeia. Most generators that build passwords from words only use English ones, and that is annoying.

```
$ palabreria -words 5
pegajosa-nazione-kirakira-papalote-dinamico
```

It also runs [on the web](https://palabreria.madewithbytes.com).

## Install

On a Mac or Linux, use [Homebrew](https://brew.sh):

```
brew install alfredo/tap/palabreria
```

Or download it from the [latest release](https://github.com/alfredo/palabreria-cli/releases/latest), or use Go 1.25 or later:

```
go install github.com/alfredo/palabreria-cli/cmd/palabreria@latest
```

| Option | Values | Default |
| --- | --- | --- |
| `-words` | 5 to 8 | 6 |
| `-separator` | `-`, `.`, `_` or a space | `-` |
| `-languages` | `es`, `mx`, `it`, `en`, `ja`, separated by commas | all five |

Every password has at least 60 bits of strength. Short lists need more words to get there, so the tool adds them and tells you. `mx` alone uses at least 7 words, and `ja` alone uses 8.

## Check it before you trust it

Confirm that GitHub built your download from this source:

```
gh attestation verify palabreria-mac-apple.tar.gz --repo alfredo/palabreria-cli
```

Or build it yourself and compare. With the Go version in `go.mod`, `make release` gives the same programs as the release. Compare the checksums of the programs, not of the `.tar.gz` files, because an archive also records when it was made.

These run on every change and every week. The [results are public](https://github.com/alfredo/palabreria-cli/actions).

| | |
| --- | --- |
| [<img src="https://securego.io/img/gosec.png" alt="" width="72"><br>gosec](https://github.com/securego/gosec) | looks for risky Go code, such as a weak source of randomness. |
| [![zizmor](https://img.shields.io/badge/%F0%9F%8C%88-zizmor-white?labelColor=white)](https://zizmor.sh/) | looks for unsafe steps in the workflows that build the releases. |
| [![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/alfredo/palabreria-cli/badge)](https://scorecard.dev/viewer/?uri=github.com/alfredo/palabreria-cli) | scores how the repository is run. |
| [CodeQL](https://codeql.github.com/) | looks for security mistakes in the code and the workflows. |
| [govulncheck](https://go.dev/doc/security/vuln/) | looks for known vulnerabilities in Go itself. |

A test also makes 20,000 passwords and fails if some words come up more often than chance allows.

[SECURITY.md](SECURITY.md) says what to inspect and how to report a problem.

## Why passwords have no accents

`canción` becomes `cancion` in the password. Devices can store the same accented letter as different bytes, and some keyboards cannot type it. Either one can lock a person out.

Passwords only contain a to z and the separator. They are never longer than 71 bytes, because bcrypt, which many websites use, accepts 72.

## Use it from Go

```go
import palabreria "github.com/alfredo/palabreria-cli"

p, err := palabreria.Generate(palabreria.Options{
	Words:     6,
	Separator: "-",
	Languages: []string{"es", "it"},
})
// p.Text is the password, p.Words has the accents, p.Bits is the strength.
// p.Words can have more words than you asked for if the lists are short.
```

## Licence

The code is under the [MIT licence](LICENSE). The word lists have [their own licences](words/README.md).
