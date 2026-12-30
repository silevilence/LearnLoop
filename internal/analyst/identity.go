package analyst

import (
	"regexp"
	"strings"
	"unicode"
)

// Keep numbers that are part of the problem, such as decimals and IPv4 addresses.
var numbering = regexp.MustCompile(`^(?:(?:第|试题)\s*[0-9一二三四五六七八九十]+\s*(?:题)?[.．、:： ]*|[0-9]+(?:[、．]|\.\s+)|[（(][0-9]+[）)])`)

// StemKey deliberately ignores option order. A disagreeing answer to the same
// stem must be reviewed rather than counted as another independent item.
func StemKey(kind, material, prompt string) string {
	normalize := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return unicode.ToLower(r)
		}, s)
	}
	return kind + "\n" + normalize(material) + "\n" + normalize(numbering.ReplaceAllString(strings.TrimSpace(prompt), ""))
}
