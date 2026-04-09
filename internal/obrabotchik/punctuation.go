package obrabotchik

import "strings"

func Punctuation(txt string) string {
	replacer := strings.NewReplacer(
		" ,", ",",
		" .", ".",
		" !", "!",
		" ?", "?",
		" :", ":",
		" ;", ";",
	)

	return replacer.Replace(txt)
}
