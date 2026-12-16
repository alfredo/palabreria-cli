// Package palabreria generates passphrases from built-in word lists.
//
// Words keep their accents for display, but the passphrase itself only uses
// the letters a to z and one separator, so it can be typed on any keyboard and
// has the same bytes on every device.
package palabreria

import (
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

const (
	MinWords     = 5
	MaxWords     = 8
	DefaultWords = 6

	// MinBits is the least strength of any passphrase. Short lists need more
	// words to reach it.
	MinBits = 60

	// MaxWordLength and MaxWords keep every passphrase within 71 bytes.
	// bcrypt only accepts 72.
	MaxWordLength = 8

	// Separators lists the allowed separators.
	Separators       = "-._ "
	DefaultSeparator = "-"
)

// Languages lists the available word lists.
var Languages = []string{"es", "mx", "it", "en", "ja"}

var (
	ErrWords     = fmt.Errorf("words must be between %d and %d", MinWords, MaxWords)
	ErrSeparator = errors.New("separator must be one of: hyphen, full stop, underscore, space")
	ErrLanguage  = fmt.Errorf("languages must be one or more of: %s", strings.Join(Languages, ", "))
)

//go:embed words/*.txt
var files embed.FS

var lists = loadLists()

var unaccent = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
	"ā", "a", "ē", "e", "ī", "i", "ō", "o", "ū", "u",
)

// Options configures Generate.
type Options struct {
	// Words is the number of words. Generate uses more if the lists are too
	// short to reach MinBits.
	Words     int
	Separator string
	Languages []string
}

// Passphrase is a generated passphrase.
type Passphrase struct {
	// Text is the passphrase to type.
	Text string
	// Words are the chosen words with their accents.
	Words []string
	// Bits is the strength: log2 of the number of equally likely passphrases.
	Bits float64
	// MinWords is the fewest words that reach MinBits with the chosen lists.
	MinWords int
}

// Plain returns the word as it is typed in a passphrase, without accents.
func Plain(word string) string {
	return unaccent.Replace(word)
}

// Generate picks words at random with crypto/rand.
func Generate(o Options) (Passphrase, error) {
	if o.Words < MinWords || o.Words > MaxWords {
		return Passphrase{}, ErrWords
	}
	if len(o.Separator) != 1 || !strings.Contains(Separators, o.Separator) {
		return Passphrase{}, ErrSeparator
	}
	pool, err := poolFor(o.Languages)
	if err != nil {
		return Passphrase{}, err
	}

	wordBits := math.Log2(float64(len(pool)))
	minWords := max(MinWords, int(math.Ceil(MinBits/wordBits)))
	words := make([]string, max(o.Words, minWords))
	plain := make([]string, len(words))
	size := big.NewInt(int64(len(pool)))
	for i := range words {
		n, err := rand.Int(rand.Reader, size)
		if err != nil {
			return Passphrase{}, err
		}
		words[i] = pool[n.Int64()]
		plain[i] = Plain(words[i])
	}
	return Passphrase{
		Text:     strings.Join(plain, o.Separator),
		Words:    words,
		Bits:     float64(len(words)) * wordBits,
		MinWords: minWords,
	}, nil
}

// poolFor joins the lists, keeping one entry for words that are typed the same.
// Every entry is then equally likely, which is what makes Bits exact.
func poolFor(languages []string) ([]string, error) {
	if len(languages) == 0 {
		return nil, ErrLanguage
	}
	var pool []string
	seen := map[string]bool{}
	for _, language := range languages {
		list, ok := lists[language]
		if !ok {
			return nil, ErrLanguage
		}
		for _, word := range list {
			if plain := Plain(word); !seen[plain] {
				seen[plain] = true
				pool = append(pool, word)
			}
		}
	}
	return pool, nil
}

func loadLists() map[string][]string {
	lists := map[string][]string{}
	for _, language := range Languages {
		data, err := files.ReadFile("words/" + language + ".txt")
		if err != nil {
			panic(err)
		}
		lists[language] = strings.Fields(string(data))
	}
	return lists
}
