package cookie

import (
	"net/http"
	"strings"
	"unicode"
)

// ToValidCookieName converts an arbitrary string into an RFC 6265 valid cookie name.
// Replaces disallowed characters with replacement (default '_').
// It guarantees [http.Cookie.Valid] passes for the returned name.
func ToValidCookieName(name string, replacement ...byte) string {
	repl := byte('_')
	if len(replacement) > 0 && isTokenChar(replacement[0]) {
		repl = replacement[0]
	}

	var b strings.Builder
	b.Grow(len(name))

	for i := 0; i < len(name); i++ {
		c := name[i]
		if isTokenChar(c) {
			b.WriteByte(c)
		} else {
			b.WriteByte(repl)
		}
	}

	out := strings.Trim(b.String(), "_")
	if out == "" {
		out = "cookie"
	}

	if err := (&http.Cookie{Name: out, Value: "1"}).Valid(); err != nil {
		panic("produced invalid cookie name") // should not happen
	}
	return out
}

func isTokenChar(c byte) bool {
	if c <= unicode.MaxASCII && (isAlphaNum(c) || isTokenSymbol(c)) {
		return true
	}
	return false
}

func isAlphaNum(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

func isTokenSymbol(c byte) bool {
	switch c {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	default:
		return false
	}
}
