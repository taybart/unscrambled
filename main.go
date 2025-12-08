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

type lookup map[string][]string

func newLookup() lookup {
	l := make(map[string][]string)

	for word := range strings.SplitSeq(words, "\n") {
		word = strings.TrimSpace(word)
		if word == "" {
			continue
		}
		sorted := []rune(word)
		slices.Sort(sorted)
		key := string(sorted)
		l[key] = append(l[key], word)
	}
	return l
}

func (l lookup) check(input string) ([]string, error) {
	answers := []string{}

	x := []rune(strings.TrimSpace(input))
	slices.Sort(x)
	res := l[string(x)]
	if len(res) > 0 {
		answers = append(answers, fmt.Sprintf("len(%d) %s", len(input), res))
	}
	oneLess := []string{}
	for _, key := range l.oneLess(string(x)) {
		res := l[key]
		if len(res) > 0 {
			oneLess = append(oneLess, res...)
		}
	}

	if len(oneLess) > 0 {
		slices.Sort(oneLess)
		answers = append(answers, fmt.Sprintf("len(%d) %s", len(input)-1, slices.Compact(oneLess)))
	}
	return answers, nil
}

func (l lookup) oneLess(key string) []string {
	variations := make([]string, 0, len(key))
	for i := 0; i < len(key); i++ {
		variation := key[:i] + key[i+1:]
		variations = append(variations, variation)
	}
	return variations
}

func run() error {
	lookup := newLookup()

	if len(os.Args) > 1 {
		answers, err := lookup.check(os.Args[1])
		if err != nil {
			return err
		}
		for _, answer := range answers {
			fmt.Println(answer)
		}
		return nil
	}

	return newREPL(func(check string) error {
		answers, err := lookup.check(check)
		if err != nil {
			return err
		}
		for _, answer := range answers {
			fmt.Printf("\n\r%s", answer)
		}
		return nil
	})
}

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
