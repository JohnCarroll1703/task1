package obrabotchik

import (
	"unicode"
)

func Tokenize(text string) []string {
	var tokens []string
	var current []rune

	for i := 0; i < len(text); i++ {
		ch := rune(text[i])
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			current = append(current, ch)
			continue
		}

		if len(current) > 0 {
			tokens = append(tokens, string(current))
			current = nil
		}

		if unicode.IsSpace(ch) {
			continue
		}

		if ch == '(' {
			j := i
			for j < len(text) && text[j] != ')' {
				j++
			}
			if j < len(text) {
				tokens = append(tokens, text[i:j+1])
				i = j
			}
			continue
		}

		if isPunctuation(ch) {
			tokens = append(tokens, string(ch))
			continue
		}

		if ch == '\'' {
			tokens = append(tokens, string(ch))
			continue
		}

	}

	if len(current) > 0 {
		tokens = append(tokens, string(current))
	}

	return tokens
}

func isPunctuation(ch rune) bool {
	switch ch {
	case '.', ',', '!', '?', ':', ';':
		return true
	}
	return false
}
