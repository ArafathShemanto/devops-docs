package product

import "strings"

// Slugify makes a URL name from a product name:
//
//	"Rubik's Cube 3x3" -> "rubik-s-cube-3x3"
//
// Only a-z and 0-9 stay; every run of anything else becomes one hyphen. A
// name with no such letters (all Bangla, say) gives "", and the request
// then fails with "slug is required": send a slug yourself.
func Slugify(name string) string {
	var b strings.Builder
	gap := false
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if gap && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			gap = false
		} else {
			gap = true
		}
	}
	return b.String()
}
