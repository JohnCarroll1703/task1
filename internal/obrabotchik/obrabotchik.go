package obrabotchik

import "strings"

func Obrabotchik(text string) string {
	tokens := Tokenize(text)

	tokens = HandleCommands(tokens)
	tokens = Articles(tokens)

	res := Joiner(tokens)
	res = Punctuation(res)

	return res
}

func Joiner(tokens []string) string {
	var res strings.Builder
	inQuote := false

	for i, token := range tokens {
		if token == "'" {
			if inQuote {
				res.WriteString("'")
			} else {
				if i > 0 {
					res.WriteString(" ")
				}
				res.WriteString("'")
				inQuote = true
			}
			continue
		}

		if isPunctuationToken(token) {
			res.WriteString(token)
			continue
		}

		if i > 0 && !inQuote {
			prev := tokens[i-1]
			if prev != "'" {
				res.WriteString(" ")
			}
		}

		res.WriteString(token)
	}

	return res.String()
}

func isPunctuationToken(token string) bool {
	switch token {
	case ".", ",", "!", "?", ":", ";":
		return true
	}
	return false
}
