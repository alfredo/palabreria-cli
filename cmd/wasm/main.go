//go:build js && wasm

// Command wasm makes the generator available to the website as
// palabreria(words, separator, languages).
package main

import (
	"strings"
	"syscall/js"

	"github.com/alfredo/palabreria-cli"
)

func main() {
	js.Global().Set("palabreria", js.FuncOf(generate))
	select {}
}

func generate(_ js.Value, args []js.Value) any {
	p, err := palabreria.Generate(palabreria.Options{
		Words:     args[0].Int(),
		Separator: args[1].String(),
		Languages: strings.Split(args[2].String(), ","),
	})
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	words := make([]any, len(p.Words))
	for i, word := range p.Words {
		words[i] = word
	}
	return map[string]any{"text": p.Text, "words": words, "bits": p.Bits, "minWords": p.MinWords}
}
