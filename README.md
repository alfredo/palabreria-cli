# Palabrería

Makes strong passwords from Spanish, Mexican Spanish, Italian, English and Japanese onomatopoeia. Most generators that build passwords from words only use English ones, and that is annoying.

```
$ palabreria -words 5
pegajosa-nazione-kirakira-papalote-dinamico
```

It also runs [on the web](https://palabreria.madewithbytes.com).

## Install

Download it from the [latest release](https://github.com/alfredo/palabreria-cli/releases/latest), or use Go 1.25 or later:

```
go install github.com/alfredo/palabreria-cli/cmd/palabreria@latest
```

| Option | Values | Default |
| --- | --- | --- |
| `-words` | 4 to 8 | 6 |
| `-separator` | `-`, `.`, `_` or a space | `-` |
| `-languages` | `es`, `mx`, `it`, `en`, `ja`, separated by commas | all five |

## Check it before you trust it

Confirm that GitHub built your download from this source:

```
gh attestation verify palabreria-mac-apple.tar.gz --repo alfredo/palabreria-cli
```

Or build it yourself and compare. With the Go version in `go.mod`, `make release` gives the same programs as the release. Compare the checksums of the programs, not of the `.tar.gz` files, because an archive also records when it was made.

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
```

## Licence

The code is under the [MIT licence](LICENSE). The word lists have [their own licences](words/README.md).
