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
	leaf, ok := enumLeaf(raw, defs, 0)
	if !ok {
		return genEnum{}, false
	}
	var p propSchema
	if err := json.Unmarshal(leaf, &p); err != nil {
		return genEnum{}, false
	}
	return enumFromList(p.Enum, integerSchema(p))
}

func enumFromLegacy(p ParamDef) (genEnum, bool) {
	integer := false
	if s, ok := p.Type.(string); ok {
		integer = strings.EqualFold(s, "integer") || strings.EqualFold(s, "int")
	}
	return enumFromList(p.Enum, integer)
}

func enumFromList(values []any, integer bool) (genEnum, bool) {
	kept := make([]any, 0, len(values))
	for _, v := range values {
		if v == nil {
			continue
		}
		kept = append(kept, v)
	}
	if len(kept) == 0 {
		return genEnum{}, false
	}
	if allStrings(kept) {
		wires := make([]string, 0, len(kept))
		seen := map[string]bool{}
		hasEmpty := false
		for _, v := range kept {
			s := v.(string)
			if seen[s] {
				continue
			}
			seen[s] = true
			if s == "" {
				hasEmpty = true
			}
			wires = append(wires, s)
		}
		return genEnum{Underlying: "string", Wires: wires, HasEmpty: hasEmpty}, true
	}
	if integer {
		wires, ok := wholeIntWires(kept)
		if ok {
			return genEnum{Underlying: "int", Wires: wires}, true
		}
	}
	return genEnum{}, false
}

func enumLeaf(raw json.RawMessage, defs map[string]json.RawMessage, depth int) (json.RawMessage, bool) {
	if depth > 8 {
		return nil, false
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("true")) || bytes.Equal(raw, []byte("false")) {
		return nil, false
	}
	var p propSchema
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, false
	}
	if p.Ref != "" {
		def, ok := defs[refName(p.Ref)]
		if !ok {
			return nil, false
		}
		return enumLeaf(def, defs, depth+1)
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
		if len(kept) != 1 {
			return nil, false
		}
		return enumLeaf(kept[0], defs, depth+1)
	}
	if len(p.Enum) == 0 {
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

func enumConsts(wires []string) ([]genEnumConst, error) {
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
		consts = append(consts, genEnumConst{Suffix: suffix, Wire: wires[i]})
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
