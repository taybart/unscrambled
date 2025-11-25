package main

import (
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"
)

//go:embed words_alpha.txt
var words string

// create lookup hashmap
func newLookup() (map[string][]string, error) {
	lookup := make(map[string][]string)

	for word := range strings.SplitSeq(words, "\n") {
		word = strings.TrimSpace(word)
		if word == "" {
			continue
		}
		sorted := []rune(word)
		slices.Sort(sorted)
		key := string(sorted)
		lookup[key] = append(lookup[key], word)
	}
	return lookup, nil
}

func main() {
	lookup, err := newLookup()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	newREPL(func(check string) error {
		input := []rune(strings.TrimSpace(check))
		slices.Sort(input)
		// for {
		res := lookup[string(input)]
		if len(res) > 0 {
			fmt.Printf("\n\rlen(%d) %s", len(input), res)
			// break
		}
		// FIXME: this should probably try all letters missing instead of just shortening the key
		// 	input = input[:len(input)-1]
		// }
		return nil
	})
}
