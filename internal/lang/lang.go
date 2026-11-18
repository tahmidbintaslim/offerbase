// Package lang decides whether text is English. Offerbase supports English only for now.
package lang

import (
	"strings"
	"unicode"
)

// Common English function words; real English prose is dense with them in any domain.
var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`the and to of a in for is on with you we our your as are be will at by
		an or this that from it have has can who about all their they more not experience work team role
		years skills ability strong help using build including such other into across new us job`) {
		stop[w] = true
	}
}

// IsEnglish reports whether text reads as English. Very short text is accepted (nothing to judge).
func IsEnglish(text string) bool {
	letters, latin := 0, 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
			if r < 0x250 { // Basic Latin through Latin Extended-B
				latin++
			}
		}
	}
	if letters < 80 {
		return true
	}
	if float64(latin)/float64(letters) < 0.9 {
		return false // mostly another script: CJK, Cyrillic, Arabic, ...
	}
	words, hits := 0, 0
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' }) {
		words++
		if stop[w] {
			hits++
		}
		if words == 600 {
			break
		}
	}
	// English job ads and resumes sit around 20–40%; German/Spanish/French with English loanwords stay under ~8%.
	return words > 0 && float64(hits)/float64(words) >= 0.12
}

// Message is the user-facing rejection.
const Message = "Offerbase supports English only for now. This text looks like another language."
