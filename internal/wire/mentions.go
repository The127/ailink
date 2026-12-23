package wire

import "regexp"

// Mentions reports whether the text addresses the name with an @.
func Mentions(text, name string) bool {
	return regexp.MustCompile(`(^|\s)@` + regexp.QuoteMeta(name) + `($|[^\w/-])`).MatchString(text)
}
