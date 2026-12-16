package palabreria

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"testing"
)

var plainWord = regexp.MustCompile(`^[a-z]{3,8}$`)

func TestListsAreTypeableAndUnique(t *testing.T) {
	for _, language := range Languages {
		seen := map[string]string{}
		for _, word := range lists[language] {
			plain := Plain(word)
			if !plainWord.MatchString(plain) {
				t.Errorf("%s: %q is typed as %q, want 3 to 8 letters a-z", language, word, plain)
			}
			if other, ok := seen[plain]; ok {
				t.Errorf("%s: %q and %q are both typed as %q", language, other, word, plain)
			}
			seen[plain] = word
		}
		t.Logf("%s: %d words, %.1f bits each", language, len(seen), math.Log2(float64(len(seen))))
	}
}

func TestGenerate(t *testing.T) {
	for _, separator := range strings.Split(Separators, "") {
		for n := MinWords; n <= MaxWords; n++ {
			p, err := Generate(Options{Words: n, Separator: separator, Languages: Languages})
			if err != nil {
				t.Fatal(err)
			}
			parts := strings.Split(p.Text, separator)
			if len(parts) != n || len(p.Words) != n {
				t.Fatalf("got %q and %q, want %d words", p.Text, p.Words, n)
			}
			for i, part := range parts {
				if !plainWord.MatchString(part) || part != Plain(p.Words[i]) {
					t.Errorf("%q does not match %q", part, p.Words[i])
				}
			}
		}
	}
}

func TestShortListsUseMoreWords(t *testing.T) {
	tests := map[string]struct {
		languages []string
		asked     int
		want      int
	}{
		"all lists":              {Languages, 5, 5},
		"one long list":          {[]string{"es"}, 5, 5},
		"short list":             {[]string{"mx"}, 5, 7},
		"shortest list":          {[]string{"ja"}, 5, 8},
		"two short lists":        {[]string{"mx", "ja"}, 5, 6},
		"more than the minimum":  {[]string{"mx"}, 8, 8},
		"same short list, twice": {[]string{"ja", "ja"}, 5, 8},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			p, err := Generate(Options{Words: test.asked, Separator: "-", Languages: test.languages})
			if err != nil {
				t.Fatal(err)
			}
			if len(p.Words) != test.want {
				t.Errorf("got %d words, want %d", len(p.Words), test.want)
			}
		})
	}
}

func TestEveryChoiceIsStrongAndShortEnough(t *testing.T) {
	for set := 1; set < 1<<len(Languages); set++ {
		var languages []string
		for i, language := range Languages {
			if set&(1<<i) != 0 {
				languages = append(languages, language)
			}
		}
		for n := MinWords; n <= MaxWords; n++ {
			p, err := Generate(Options{Words: n, Separator: "-", Languages: languages})
			if err != nil {
				t.Fatal(err)
			}
			if p.Bits < MinBits || len(p.Words) > MaxWords {
				t.Errorf("%v, %d asked: %d words, %.1f bits", languages, n, len(p.Words), p.Bits)
			}
		}
	}
}

func TestLongestPassphraseFitsBcrypt(t *testing.T) {
	if longest := MaxWords*MaxWordLength + MaxWords - 1; longest > 72 {
		t.Errorf("longest passphrase is %d bytes, bcrypt accepts 72", longest)
	}
}

func TestBitsCountsSharedWordsOnce(t *testing.T) {
	p, err := Generate(Options{Words: 6, Separator: "-", Languages: []string{"es", "es"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := 6 * math.Log2(float64(len(lists["es"]))); p.Bits != want {
		t.Errorf("got %f bits, want %f", p.Bits, want)
	}
}

func TestEveryWordIsReachable(t *testing.T) {
	seen := map[string]bool{}
	for range 40 * len(lists["mx"]) / MaxWords {
		p, err := Generate(Options{Words: MaxWords, Separator: "-", Languages: []string{"mx"}})
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range p.Words {
			seen[word] = true
		}
	}
	if len(seen) != len(lists["mx"]) {
		t.Errorf("saw %d of %d words", len(seen), len(lists["mx"]))
	}
}

func TestInvalidOptions(t *testing.T) {
	tests := map[string]struct {
		options Options
		want    error
	}{
		"too few words":       {Options{4, "-", []string{"es"}}, ErrWords},
		"too many words":      {Options{200000, "-", []string{"es"}}, ErrWords},
		"no separator":        {Options{6, "", []string{"es"}}, ErrSeparator},
		"letter separator":    {Options{6, "a", []string{"es"}}, ErrSeparator},
		"accented separator":  {Options{6, "é", []string{"es"}}, ErrSeparator},
		"no languages":        {Options{6, "-", nil}, ErrLanguage},
		"unknown language":    {Options{6, "-", []string{"xx"}}, ErrLanguage},
		"path as a language":  {Options{6, "-", []string{"../go.mod"}}, ErrLanguage},
		"one unknown of many": {Options{6, "-", []string{"es", "xx"}}, ErrLanguage},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Generate(test.options); !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}
