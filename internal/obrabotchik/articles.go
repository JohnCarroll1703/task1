package obrabotchik

import "strings"

func Articles(tokens []string) []string {
	vowels := "aeiouhAEIOUH"

	for i := 0; i < len(tokens)-1; i++ {
		if tokens[i] == "a" {
			next := tokens[i+1]
			if len(next) > 0 && strings.ContainsRune(vowels, rune(next[0])) {
				tokens[i] = "an"
			}
		}
	}

	return tokens
}
