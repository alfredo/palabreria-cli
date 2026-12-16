// Command wordlists rebuilds the files in words/ from their public sources.
//
//	go run ./tools/wordlists -cache tmp/sources -out words
//
// The first run streams about 2.3 GB of Wiktionary data from kaikki.org and
// keeps a small summary of it in the cache directory.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/alfredo/palabreria-cli"
)

const (
	effURL        = "https://www.eff.org/files/2016/07/18/eff_large_wordlist.txt"
	frequencyURL  = "https://raw.githubusercontent.com/hermitdave/FrequencyWords/master/content/2018/%[1]s/%[1]s_50k.txt"
	dictionaryURL = "https://kaikki.org/dictionary/%[1]s/kaikki.org-dictionary-%[1]s.jsonl"
)

var (
	typeable = regexp.MustCompile(fmt.Sprintf(`^[a-z]{3,%d}$`, palabreria.MaxWordLength))

	rudeCategory = regexp.MustCompile(`vulgarities|offensive terms|derogatory terms|slurs|swear words|:(Genitalia|Sex|Sexuality|Prostitution|Pornography|Feces|Urine)$`)
	rudeTags     = []string{"vulgar", "offensive", "derogatory", "slur", "ethnic"}
	oldTags      = []string{"obsolete", "archaic", "rare", "historical", "dated"}
	wordClasses  = []string{"noun", "verb", "adj", "adv"}
)

// entry is the part of a dictionary entry that decides if a word is used.
type entry struct {
	Word   string
	Romaji string
	Class  string
	// Current is true if a meaning is in use and is not just a form of another word.
	Current bool
	Rude    bool
	Mexican bool
	Sound   bool
}

func main() {
	cache := flag.String("cache", "tmp/sources", "directory for downloaded sources")
	out := flag.String("out", "words", "directory for the finished lists")
	blocklist := flag.String("block", "tools/wordlists/block.txt", "extra words to leave out")
	flag.Parse()
	check(os.MkdirAll(*cache, 0o755))

	var eff, spanishCounts, italianCounts []string
	var spanish, italian, japanese []entry
	var wait sync.WaitGroup
	wait.Go(func() { eff = cached(*cache, "eff", func() []string { return column(effURL, 1) }) })
	wait.Go(func() {
		spanishCounts = cached(*cache, "es-counts", func() []string { return column(fmt.Sprintf(frequencyURL, "es"), 0) })
	})
	wait.Go(func() {
		italianCounts = cached(*cache, "it-counts", func() []string { return column(fmt.Sprintf(frequencyURL, "it"), 0) })
	})
	wait.Go(func() { spanish = cached(*cache, "Spanish", func() []entry { return dictionary("Spanish") }) })
	wait.Go(func() { italian = cached(*cache, "Italian", func() []entry { return dictionary("Italian") }) })
	wait.Go(func() { japanese = cached(*cache, "Japanese", func() []entry { return dictionary("Japanese") }) })
	wait.Wait()

	extra, err := os.ReadFile(*blocklist)
	check(err)
	blocked := strings.Fields(string(extra))

	// build writes a list. It compares blocked words without accents, as they
	// appear in a password, which is what keeps out año.
	build := func(name string, candidates []string, dictionary []entry) {
		skip := map[string]bool{}
		for _, word := range blocked {
			skip[palabreria.Plain(word)] = true
		}
		for _, e := range dictionary {
			if e.Rude {
				skip[palabreria.Plain(strings.ToLower(e.Word))] = true
				skip[palabreria.Plain(e.Romaji)] = true
			}
		}
		var words []string
		for _, word := range candidates {
			if plain := palabreria.Plain(word); typeable.MatchString(plain) && !skip[plain] {
				skip[plain] = true
				words = append(words, word)
			}
		}
		slices.Sort(words)
		check(os.WriteFile(filepath.Join(*out, name+".txt"), []byte(strings.Join(words, "\n")+"\n"), 0o644))
		fmt.Printf("%s: %d words\n", name, len(words))
	}

	var mexican, sounds []string
	for _, e := range spanish {
		if e.Mexican && e.Current && slices.Contains(wordClasses, e.Class) {
			mexican = append(mexican, e.Word)
		}
	}
	for _, e := range japanese {
		if e.Sound && e.Current {
			sounds = append(sounds, e.Romaji)
		}
	}
	build("en", eff, nil)
	build("es", common(spanishCounts, spanish), spanish)
	build("it", common(italianCounts, italian), italian)
	build("mx", mexican, spanish)
	build("ja", sounds, japanese)
}

// common returns the frequent words that are dictionary words and not names.
func common(counts []string, dictionary []entry) []string {
	known := map[string]bool{}
	for _, e := range dictionary {
		if e.Current && slices.Contains(wordClasses, e.Class) {
			known[e.Word] = true
		}
	}
	for _, e := range dictionary {
		if e.Class == "name" {
			delete(known, strings.ToLower(e.Word))
		}
	}
	return slices.DeleteFunc(slices.Clone(counts), func(word string) bool { return !known[word] })
}

func dictionary(language string) []entry {
	body := open(fmt.Sprintf(dictionaryURL, language))
	defer body.Close()
	var entries []entry
	for decoder := json.NewDecoder(bufio.NewReaderSize(body, 1<<20)); ; {
		var raw struct {
			Word  string
			Pos   string
			Forms []struct {
				Form string
				Tags []string
			}
			Categories []struct{ Name string }
			Senses     []struct {
				Tags       []string
				Categories []struct{ Name string }
			}
		}
		if err := decoder.Decode(&raw); err == io.EOF {
			return entries
		} else {
			check(err)
		}
		e := entry{Word: raw.Word, Class: raw.Pos}
		for _, form := range raw.Forms {
			if e.Romaji == "" && slices.Contains(form.Tags, "romanization") {
				e.Romaji = form.Form
			}
		}
		categories := raw.Categories
		for _, sense := range raw.Senses {
			categories = append(categories, sense.Categories...)
			e.Rude = e.Rude || containsAny(sense.Tags, rudeTags)
			e.Mexican = e.Mexican || slices.Contains(sense.Tags, "Mexico")
			e.Current = e.Current || !containsAny(sense.Tags, append([]string{"form-of", "alt-of", "compound-of", "no-gloss"}, oldTags...))
		}
		for _, category := range categories {
			e.Rude = e.Rude || rudeCategory.MatchString(category.Name)
			e.Sound = e.Sound || category.Name == "Japanese onomatopoeias"
		}
		entries = append(entries, e)
	}
}

func cached[T any](directory, name string, fetch func() []T) []T {
	path := filepath.Join(directory, name+".json")
	var items []T
	if data, err := os.ReadFile(path); err == nil {
		check(json.Unmarshal(data, &items))
		return items
	}
	log.Println("downloading", name)
	items = fetch()
	data, err := json.Marshal(items)
	check(err)
	check(os.WriteFile(path, data, 0o644))
	log.Println("finished", name, len(items))
	return items
}

func column(url string, index int) []string {
	body := open(url)
	defer body.Close()
	var words []string
	for scanner := bufio.NewScanner(body); scanner.Scan(); {
		words = append(words, strings.Fields(scanner.Text())[index])
	}
	return words
}

func open(url string) io.ReadCloser {
	response, err := http.Get(url)
	check(err)
	if response.StatusCode != http.StatusOK {
		log.Fatal(url, ": ", response.Status)
	}
	return response.Body
}

func containsAny(values, wanted []string) bool {
	return slices.ContainsFunc(values, func(value string) bool { return slices.Contains(wanted, value) })
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
