// Package names compares province, district and ward names (README 2.2.1).
// Every name, from the data or from an order, goes through Normalize once,
// and the engine compares only normalised names.
package names

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

// prefixes are the administrative prefixes of README 2.2.1, normalised the same
// way as names. Their order does not matter (I-05): a prefix counts only when a
// dot or a space follows it, and no prefix followed by a dot or a space is the
// start of a longer prefix.
var prefixes = func() []string {
	raw := []string{"Tỉnh", "Thành phố", "TP", "Quận", "Q", "Huyện", "H", "Thị xã", "TX", "Phường", "P", "Xã", "X", "Thị trấn", "TT"}
	out := make([]string, len(raw))
	for i, p := range raw {
		out[i] = strings.ToLower(norm.NFC.String(p))
	}
	return out
}()

// Normalize applies README 2.2.1 in order: Unicode NFC; trim and turn every run
// of spaces into one space; ignore case; drop one leading prefix that is
// followed by a dot, a space, or both (I-04).
func Normalize(name string) string {
	s := norm.NFC.String(name)
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ToLower(s)
	for _, p := range prefixes {
		if len(s) > len(p) && strings.HasPrefix(s, p) && (s[len(p)] == '.' || s[len(p)] == ' ') {
			return strings.TrimLeft(s[len(p):], ". ")
		}
	}
	return s
}
