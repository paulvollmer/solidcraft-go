package main

import (
	"strings"
	"unicode"
)

func toPascalCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '.' || r == '_' || r == '-' || unicode.IsSpace(r)
	})

	var b strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}

		upper := strings.ToUpper(part)
		if upper == "XY" || upper == "XZ" || upper == "YZ" || upper == "ID" || upper == "3D" || upper == "2D" {
			b.WriteString(upper)
			continue
		}

		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}

	res := b.String()
	if res != "" && unicode.IsDigit(rune(res[0])) {
		return "Cmd" + res
	}

	return res
}

func cleanComment(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func validIdent(s string) bool {
	if s == "" || s == "_" {
		return false
	}

	for i, r := range s {
		if i == 0 {
			if r != '_' && !unicode.IsLetter(r) {
				return false
			}
			continue
		}

		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}

	return true
}
