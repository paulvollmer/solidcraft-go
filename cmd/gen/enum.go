package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

func enumFromSchema(raw json.RawMessage, defs map[string]json.RawMessage) (genEnum, bool) {
	leaf, name, desc, notes, ok := enumLeaf(raw, defs, 0)
	if !ok {
		return genEnum{}, false
	}
	var p propSchema
	if err := json.Unmarshal(leaf, &p); err != nil {
		return genEnum{}, false
	}
	spec, ok := enumFromList(p.Enum, notes, integerSchema(p))
	if !ok {
		return genEnum{}, false
	}
	if name != "" {
		spec.Name = toPascalCase(name)
		// The description belongs to the $def. An inline enum's sentence
		// stays on the field, so the type comment does not repeat it.
		spec.Desc = cleanComment(desc)
	}
	return spec, true
}

func enumFromLegacy(p ParamDef) (genEnum, bool) {
	integer := false
	if s, ok := p.Type.(string); ok {
		integer = strings.EqualFold(s, "integer") || strings.EqualFold(s, "int")
	}
	return enumFromList(p.Enum, nil, integer)
}

func enumFromList(values []any, notes []string, integer bool) (genEnum, bool) {
	type item struct {
		value any
		note  string
	}
	kept := make([]item, 0, len(values))
	for i, v := range values {
		if v == nil {
			continue
		}
		kept = append(kept, item{value: v, note: noteAt(notes, i)})
	}
	if len(kept) == 0 {
		return genEnum{}, false
	}
	allText := true
	for _, it := range kept {
		if _, ok := it.value.(string); !ok {
			allText = false
			break
		}
	}
	if allText {
		wires := make([]string, 0, len(kept))
		keptNotes := make([]string, 0, len(kept))
		seen := map[string]bool{}
		hasEmpty := false
		for _, it := range kept {
			s := it.value.(string)
			if seen[s] {
				continue
			}
			seen[s] = true
			if s == "" {
				hasEmpty = true
			}
			wires = append(wires, s)
			keptNotes = append(keptNotes, it.note)
		}
		return genEnum{Underlying: "string", Wires: wires, HasEmpty: hasEmpty, Notes: keptNotes}, true
	}
	if integer {
		wires := make([]string, 0, len(kept))
		keptNotes := make([]string, 0, len(kept))
		seen := map[string]bool{}
		for _, it := range kept {
			wire, ok := wholeIntWire(it.value)
			if !ok {
				return genEnum{}, false
			}
			if seen[wire] {
				continue
			}
			seen[wire] = true
			wires = append(wires, wire)
			keptNotes = append(keptNotes, it.note)
		}
		if len(wires) == 0 {
			return genEnum{}, false
		}
		return genEnum{Underlying: "int", Wires: wires, Notes: keptNotes}, true
	}
	return genEnum{}, false
}

func noteAt(notes []string, i int) string {
	if i < 0 || i >= len(notes) {
		return ""
	}
	return notes[i]
}

// enumLeaf finds an enum schema. desc is the description of a named definition
// that owns the enum. notes lines up with the synthetic enum values when the
// schema is a oneOf or anyOf of consts. An inline enum returns an empty name,
// and its description stays off desc so the field comment is the only copy.
func enumLeaf(raw json.RawMessage, defs map[string]json.RawMessage, depth int) (json.RawMessage, string, string, []string, bool) {
	if depth > 8 {
		return nil, "", "", nil, false
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("true")) || bytes.Equal(raw, []byte("false")) {
		return nil, "", "", nil, false
	}
	var p propSchema
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, "", "", nil, false
	}
	if p.Ref != "" {
		def, ok := defs[refName(p.Ref)]
		if !ok {
			return nil, "", "", nil, false
		}
		leaf, name, desc, notes, ok := enumLeaf(def, defs, depth+1)
		if !ok {
			return nil, "", "", nil, false
		}
		if name == "" {
			name = refName(p.Ref)
		}
		return leaf, name, desc, notes, true
	}
	alts := p.AnyOf
	if len(alts) == 0 {
		alts = p.OneOf
	}
	if len(alts) > 0 {
		kept := make([]json.RawMessage, 0, len(alts))
		for _, alt := range alts {
			if isNullSchema(alt) {
				continue
			}
			kept = append(kept, alt)
		}
		if len(kept) == 1 {
			return enumLeaf(kept[0], defs, depth+1)
		}
		consts := make([]any, 0, len(kept))
		notes := make([]string, 0, len(kept))
		for _, alt := range kept {
			value, ok := branchConst(alt)
			if !ok {
				return nil, "", "", nil, false
			}
			consts = append(consts, value)
			notes = append(notes, branchNote(alt))
		}
		synthetic, ok := constEnumSchema(consts)
		if !ok {
			return nil, "", "", nil, false
		}
		return synthetic, "", p.Description, notes, true
	}
	if len(p.Enum) == 0 {
		return nil, "", "", nil, false
	}
	return raw, "", p.Description, nil, true
}

func branchNote(raw json.RawMessage) string {
	var p struct {
		Description string `json:"description"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return ""
	}
	return p.Description
}

// branchConst reads a oneOf/anyOf branch that is a single const or a one-value enum.
func branchConst(raw json.RawMessage) (any, bool) {
	var p struct {
		Const json.RawMessage `json:"const"`
		Enum  []any           `json:"enum"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, false
	}
	if len(bytes.TrimSpace(p.Const)) > 0 && !bytes.Equal(bytes.TrimSpace(p.Const), []byte("null")) {
		var value any
		if err := json.Unmarshal(p.Const, &value); err != nil || value == nil {
			return nil, false
		}
		return value, true
	}
	if len(p.Enum) == 1 && p.Enum[0] != nil {
		return p.Enum[0], true
	}
	return nil, false
}

func constEnumSchema(consts []any) (json.RawMessage, bool) {
	if len(consts) == 0 {
		return nil, false
	}
	kind := "string"
	if !allStrings(consts) {
		if _, ok := wholeIntWires(consts); !ok {
			return nil, false
		}
		kind = "integer"
	}
	raw, err := json.Marshal(struct {
		Type string `json:"type"`
		Enum []any  `json:"enum"`
	}{Type: kind, Enum: consts})
	if err != nil {
		return nil, false
	}
	return raw, true
}

func integerSchema(p propSchema) bool {
	types := withoutNull(schemaTypes(p.Type))
	return len(types) == 1 && (strings.EqualFold(types[0], "integer") || strings.EqualFold(types[0], "int"))
}

func wholeIntWires(values []any) ([]string, bool) {
	wires := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, v := range values {
		wire, ok := wholeIntWire(v)
		if !ok {
			return nil, false
		}
		if seen[wire] {
			continue
		}
		seen[wire] = true
		wires = append(wires, wire)
	}
	return wires, len(wires) > 0
}

func wholeIntWire(v any) (string, bool) {
	var n float64
	switch t := v.(type) {
	case float64:
		n = t
	case int:
		n = float64(t)
	case int64:
		n = float64(t)
	case json.Number:
		parsed, err := t.Float64()
		if err != nil {
			return "", false
		}
		n = parsed
	default:
		return "", false
	}
	if math.IsInf(n, 0) || math.IsNaN(n) || n != math.Trunc(n) {
		return "", false
	}
	if n > math.MaxInt64 || n < math.MinInt64 {
		return "", false
	}
	return strconv.FormatInt(int64(n), 10), true
}

func enumConsts(wires []string, notes []string) ([]genEnumConst, error) {
	preferred := make([]string, len(wires))
	for i, wire := range wires {
		suffix, err := enumSuffix(wire)
		if err != nil {
			return nil, err
		}
		preferred[i] = suffix
	}

	buckets := map[string][]int{}
	for i, suffix := range preferred {
		buckets[suffix] = append(buckets[suffix], i)
	}

	chosen := make([]string, len(wires))
	for suffix, idxs := range buckets {
		if len(idxs) == 1 {
			chosen[idxs[0]] = suffix
			continue
		}
		// side1 and side_1 both collapse to Side1. Keep the separator in that case.
		for _, i := range idxs {
			raw, err := enumSuffixRaw(wires[i])
			if err != nil {
				return nil, err
			}
			chosen[i] = raw
		}
	}

	seen := map[string]string{}
	consts := make([]genEnumConst, 0, len(wires))
	for i, suffix := range chosen {
		if prev, ok := seen[suffix]; ok {
			return nil, fmt.Errorf("values %q and %q share Go name %s", prev, wires[i], suffix)
		}
		seen[suffix] = wires[i]
		consts = append(consts, genEnumConst{Suffix: suffix, Wire: wires[i], Desc: cleanComment(noteAt(notes, i))})
	}
	return consts, nil
}

func enumSuffixRaw(wire string) (string, error) {
	if wire == "" {
		return "Empty", nil
	}
	neg := false
	body := wire
	if strings.HasPrefix(body, "-") {
		neg = true
		body = strings.TrimPrefix(body, "-")
	}
	var b strings.Builder
	for _, r := range body {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('_')
	}
	runes := []rune(b.String())
	if len(runes) == 0 {
		return "", fmt.Errorf("value %q has an empty Go name", wire)
	}
	if unicode.IsLetter(runes[0]) {
		runes[0] = unicode.ToUpper(runes[0])
	}
	suffix := string(runes)
	if unicode.IsDigit(runes[0]) {
		suffix = "Cmd" + suffix
	}
	if neg {
		suffix = "Neg" + suffix
	}
	if !validIdent(suffix) || !unicode.IsUpper([]rune(suffix)[0]) {
		return "", fmt.Errorf("value %q has an empty Go name", wire)
	}
	return suffix, nil
}

func enumSuffix(wire string) (string, error) {
	if wire == "" {
		return "Empty", nil
	}
	neg := false
	body := wire
	if strings.HasPrefix(body, "-") {
		neg = true
		body = strings.TrimPrefix(body, "-")
	}
	var cleaned strings.Builder
	for _, r := range body {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cleaned.WriteRune(r)
			continue
		}
		cleaned.WriteByte(' ')
	}
	suffix := toPascalCase(cleaned.String())
	if suffix == "" {
		return "", fmt.Errorf("value %q has an empty Go name", wire)
	}
	if neg {
		suffix = "Neg" + suffix
	}
	return suffix, nil
}
