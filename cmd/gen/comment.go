package main

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// borrowedDescription is the $def description for a property that does not
// write one of its own. A bare $ref uses the definition it names. An array
// uses the definition named by its items.
func borrowedDescription(raw json.RawMessage, defs map[string]json.RawMessage) string {
	if _, desc, ok := schemaDefName(raw, defs, 0); ok {
		return desc
	}
	elem, ok := arrayItems(raw)
	if !ok {
		return ""
	}
	_, desc, ok := schemaDefName(elem, defs, 0)
	if !ok {
		return ""
	}
	return desc
}

// composeFieldDoc appends a scalar default and real numeric bounds to a
// field description. A null, object, or array default is left out. A bound
// whose absolute value is at least 1e6 is a sentinel and is left out. A
// number or default that the description already states is left out.
func composeFieldDoc(desc string, raw json.RawMessage) string {
	desc = strings.TrimSpace(desc)
	deflt := defaultText(raw)
	search := desc
	if deflt != "" && !textMentioned(desc, deflt) {
		search = strings.TrimSpace(desc + " " + deflt)
	} else {
		deflt = ""
	}
	bounds := boundsText(raw, search)
	if deflt == "" && bounds == "" {
		return cleanComment(desc)
	}
	var b strings.Builder
	b.WriteString(desc)
	if desc != "" && !strings.HasSuffix(desc, ".") && !strings.HasSuffix(desc, "!") && !strings.HasSuffix(desc, "?") {
		b.WriteByte('.')
	}
	if deflt != "" {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString("Default: ")
		b.WriteString(deflt)
		b.WriteByte('.')
	}
	if bounds != "" {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(bounds)
	}
	return cleanComment(b.String())
}

// defaultText is the property's scalar default, formatted for a comment.
// An absent default, JSON null, an empty string, and an object or array
// return an empty string.
func defaultText(raw json.RawMessage) string {
	var probe struct {
		Default json.RawMessage `json:"default"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil || len(bytes.TrimSpace(probe.Default)) == 0 {
		return ""
	}
	body := bytes.TrimSpace(probe.Default)
	if bytes.Equal(body, []byte("null")) {
		return ""
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil || value == nil {
		return ""
	}
	switch v := value.(type) {
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return formatDocNumber(v)
	case string:
		if v == "" {
			return ""
		}
		return v
	default:
		return ""
	}
}

// boundsText phrases inclusive and exclusive numeric limits that are real
// domain bounds. Limits whose absolute value is at least 1e6 are sentinels.
func boundsText(raw json.RawMessage, desc string) string {
	specs := []struct {
		key    string
		phrase string
	}{
		{"exclusiveMinimum", "Greater than"},
		{"minimum", "At least"},
		{"exclusiveMaximum", "Less than"},
		{"maximum", "At most"},
	}
	parts := make([]string, 0, len(specs))
	for _, spec := range specs {
		n, ok := schemaNumber(raw, spec.key)
		if !ok || math.Abs(n) >= 1e6 {
			continue
		}
		num := formatDocNumber(n)
		if valueMentioned(desc, n, num) {
			continue
		}
		parts = append(parts, spec.phrase+" "+num+".")
	}
	return strings.Join(parts, " ")
}

func schemaNumber(raw json.RawMessage, key string) (float64, bool) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return 0, false
	}
	val, ok := obj[key]
	if !ok || len(bytes.TrimSpace(val)) == 0 {
		return 0, false
	}
	var n float64
	if err := json.Unmarshal(val, &n); err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return n, true
}

func formatDocNumber(n float64) string {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return ""
	}
	if n == math.Trunc(n) && n <= float64(math.MaxInt64) && n >= float64(math.MinInt64) {
		return strconv.FormatInt(int64(n), 10)
	}
	return strconv.FormatFloat(n, 'g', -1, 64)
}

// valueMentioned reports whether desc already states n, either as the
// comment's own spelling or as another spelling of the same value such as 1e-9.
func valueMentioned(desc string, n float64, spelled string) bool {
	if textMentioned(desc, spelled) {
		return true
	}
	return numericValueMentioned(desc, n)
}

// numericValueMentioned scans decimal and scientific tokens in desc.
func numericValueMentioned(desc string, want float64) bool {
	for i := 0; i < len(desc); {
		if !startsNumber(desc, i) {
			i++
			continue
		}
		j := scanNumber(desc, i)
		if j <= i {
			i++
			continue
		}
		before := i == 0 || !isIdentByte(desc[i-1])
		after := j == len(desc) || !isIdentByte(desc[j])
		if before && after {
			got, err := strconv.ParseFloat(desc[i:j], 64)
			if err == nil && got == want {
				return true
			}
		}
		i = j
	}
	return false
}

func startsNumber(s string, i int) bool {
	if s[i] >= '0' && s[i] <= '9' {
		return true
	}
	if s[i] == '.' && i+1 < len(s) && isDigitByte(s[i+1]) {
		return true
	}
	if (s[i] == '+' || s[i] == '-') && i+1 < len(s) {
		if isDigitByte(s[i+1]) {
			return true
		}
		if s[i+1] == '.' && i+2 < len(s) && isDigitByte(s[i+2]) {
			return true
		}
	}
	return false
}

func scanNumber(s string, i int) int {
	j := i
	if j < len(s) && (s[j] == '+' || s[j] == '-') {
		j++
	}
	sawDigit := false
	for j < len(s) && isDigitByte(s[j]) {
		sawDigit = true
		j++
	}
	if j < len(s) && s[j] == '.' {
		j++
		for j < len(s) && isDigitByte(s[j]) {
			sawDigit = true
			j++
		}
	}
	if !sawDigit {
		return i
	}
	if j < len(s) && (s[j] == 'e' || s[j] == 'E') {
		k := j + 1
		if k < len(s) && (s[k] == '+' || s[k] == '-') {
			k++
		}
		exp := k
		for exp < len(s) && isDigitByte(s[exp]) {
			exp++
		}
		if exp > k {
			j = exp
		}
	}
	return j
}

func isDigitByte(b byte) bool {
	return b >= '0' && b <= '9'
}

func isIdentByte(b byte) bool {
	return isDigitByte(b) || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

// textMentioned reports whether token occurs in desc as its own word.
// A letter, digit, or underscore on either side keeps "0" out of "10".
// A decimal point keeps "0" out of "0.1", while a sentence period still
// counts, so "90." mentions 90 and "endpoints." mentions endpoints.
// Matching ignores case.
func textMentioned(desc, token string) bool {
	if token == "" {
		return false
	}
	haystack := []rune(strings.ToLower(desc))
	needle := []rune(strings.ToLower(token))
	if len(needle) == 0 || len(needle) > len(haystack) {
		return false
	}
	numeric := isNumericToken(token)
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if string(haystack[i:i+len(needle)]) != string(needle) {
			continue
		}
		end := i + len(needle)
		if boundaryBefore(haystack, i, numeric) && boundaryAfter(haystack, end, numeric) {
			return true
		}
	}
	return false
}

func isNumericToken(token string) bool {
	if token == "" {
		return false
	}
	for _, r := range token {
		if r != '-' && r != '.' && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func boundaryBefore(rs []rune, i int, numeric bool) bool {
	if i == 0 {
		return true
	}
	prev := rs[i-1]
	if unicode.IsLetter(prev) || unicode.IsDigit(prev) || prev == '_' {
		return false
	}
	if numeric && prev == '-' {
		return false
	}
	if numeric && prev == '.' && i >= 2 && unicode.IsDigit(rs[i-2]) {
		return false
	}
	return true
}

func boundaryAfter(rs []rune, end int, numeric bool) bool {
	if end >= len(rs) {
		return true
	}
	next := rs[end]
	if unicode.IsLetter(next) || unicode.IsDigit(next) || next == '_' {
		return false
	}
	if numeric && next == '.' && end+1 < len(rs) && unicode.IsDigit(rs[end+1]) {
		return false
	}
	return true
}
