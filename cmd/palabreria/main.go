// Command palabreria prints a passphrase.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/alfredo/palabreria-cli"
)

func main() {
	words := flag.Int("words", palabreria.DefaultWords, fmt.Sprintf("number of words, %d to %d", palabreria.MinWords, palabreria.MaxWords))
	separator := flag.String("separator", palabreria.DefaultSeparator, "one of: hyphen, full stop, underscore, space")
	languages := flag.String("languages", strings.Join(palabreria.Languages, ","), "comma-separated word lists")
	flag.Parse()

	p, err := palabreria.Generate(palabreria.Options{
		Words:     *words,
		Separator: *separator,
		Languages: strings.Split(*languages, ","),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "palabreria:", err)
		os.Exit(2)
	}
	fmt.Println(p.Text)
}
