package moderation

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var leetMap = map[rune]rune{
	'0': 'o', '1': 'i', '2': 'z', '3': 'e', '4': 'a', '5': 's',
	'6': 'g', '7': 't', '8': 'b', '9': 'g',
	'@': 'a', '$': 's', '!': 'i', '+': 't',
}

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9 ]+`)
var multipleSpaces = regexp.MustCompile(`\s+`)
var repeatedChars = regexp.MustCompile(`(.)\1+`)

// Normalize cleans diacritics, maps leetspeak, and removes non-alphanumeric chars
func Normalize(text string) string {
	t := strings.ToLower(text)

	// Strip diacritics
	t, _, _ = transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), t)

	// Translate leetspeak mappings
	var sb strings.Builder
	for _, r := range t {
		if mapped, ok := leetMap[r]; ok {
			sb.WriteRune(mapped)
		} else {
			sb.WriteRune(r)
		}
	}
	t = sb.String()

	// Clean non-alphanumeric symbols & collapse extra whitespaces
	t = nonAlphanumeric.ReplaceAllString(t, " ")
	t = multipleSpaces.ReplaceAllString(t, " ")
	return strings.TrimSpace(t)
}

// Squash reduces repeated characters and strips spaces (e.g. "aanjjiing" -> "anjing")
func Squash(text string) string {
	t := strings.ReplaceAll(Normalize(text), " ", "")
	return repeatedChars.ReplaceAllString(t, "$1")
}
