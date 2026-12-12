package main

import (
	"bytes"
	"encoding/json"
	"strings"
)

// schemaDoc is the subset of JSON Schema draft 2020-12 that the generator reads
// from a command's input or output document.
type schemaDoc struct {
	Schema      string                     `json:"$schema"`
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	Properties  map[string]json.RawMessage `json:"properties"`
	Required    []string                   `json:"required"`
	Defs        map[string]json.RawMessage `json:"$defs"`
}

type propSchema struct {
	Type        any               `json:"type"`
	Description string            `json:"description"`
	Enum        []any             `json:"enum"`
	Ref         string            `json:"$ref"`
	AnyOf       []json.RawMessage `json:"anyOf"`
	OneOf       []json.RawMessage `json:"oneOf"`
}

func propDescription(raw json.RawMessage) string {
	var p propSchema
	if err := json.Unmarshal(raw, &p); err != nil {
		return ""
	}

	return p.Description
}

func goTypeFromSchema(raw json.RawMessage, defs map[string]json.RawMessage, depth int) string {
	if depth > 8 {
		return "any"
	}

	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("true")) || bytes.Equal(raw, []byte("false")) {
		return "any"
	}

	var p propSchema
	if err := json.Unmarshal(raw, &p); err != nil {
		return "any"
	}

	types := withoutNull(schemaTypes(p.Type))
	if len(types) == 1 {
		return scalarGoType(types[0])
	}

	if len(types) > 1 {
		return "any"
	}

	if p.Ref != "" {
		def, ok := defs[refName(p.Ref)]
		if !ok {
			return "any"
		}
		return goTypeFromSchema(def, defs, depth+1)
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
			return goTypeFromSchema(kept[0], defs, depth+1)
		}

		return "any"
	}

	if len(p.Enum) > 0 && allStrings(p.Enum) {
		return "string"
	}

	return "any"
}

func schemaTypes(v any) []string {
	switch t := v.(type) {
	case string:
		if t == "" {
			return nil
		}
		return []string{t}

	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			s, ok := item.(string)
			if ok && s != "" {
				out = append(out, s)
			}
		}
		return out

	default:
		return nil
	}
}

func withoutNull(types []string) []string {
	out := make([]string, 0, len(types))
	for _, t := range types {
		if !strings.EqualFold(t, "null") {
			out = append(out, t)
		}
	}

	return out
}

func isNullSchema(raw json.RawMessage) bool {
	var p propSchema
	if err := json.Unmarshal(raw, &p); err != nil {
		return false
	}

	types := schemaTypes(p.Type)
	if len(types) == 1 && strings.EqualFold(types[0], "null") {
		return true
	}
	return len(p.Enum) == 1 && p.Enum[0] == nil
}

func scalarGoType(t string) string {
	switch strings.ToLower(t) {
	case "string":
		return "string"

	case "boolean", "bool":
		return "bool"

	case "integer", "int":
		return "*int"

	case "number", "float", "length", "angle", "expression":
		// Callers pass either a number (mm) or an expression string ("width / 2").
		return "any"

	case "array":
		return "[]any"

	case "object":
		return "map[string]any"

	default:
		return "any"
	}
}

// refObjectRaw follows $ref and a single non-null anyOf/oneOf branch until it
// finds a schema with properties. The name is the $defs entry that owns it.
func refObjectRaw(raw json.RawMessage, defs map[string]json.RawMessage) (json.RawMessage, string, bool) {
	return findObject(raw, defs, "", 0)
}

func findObject(raw json.RawMessage, defs map[string]json.RawMessage, name string, depth int) (json.RawMessage, string, bool) {
	if depth > 8 {
		return nil, "", false
	}
	var p struct {
		Ref        string                     `json:"$ref"`
		Properties map[string]json.RawMessage `json:"properties"`
		AnyOf      []json.RawMessage          `json:"anyOf"`
		OneOf      []json.RawMessage          `json:"oneOf"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, "", false
	}
	if p.Ref != "" && len(p.Properties) == 0 {
		def, refName, ok := resolveRef(p.Ref, defs, 0)
		if !ok {
			return nil, "", false
		}
		if name == "" {
			name = refName
		}
		return findObject(def, defs, name, depth+1)
	}
	if len(p.Properties) > 0 {
		return raw, name, true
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
			return findObject(kept[0], defs, name, depth+1)
		}
	}
	return nil, "", false
}

// schemaDefName returns the $defs name of a ref, or of the single non-null
// branch of anyOf/oneOf. A definition that is only a scalar or a union still
// has a name; an inline schema does not.
func schemaDefName(raw json.RawMessage, defs map[string]json.RawMessage, depth int) (string, string, bool) {
	if depth > 8 {
		return "", "", false
	}
	var p struct {
		Ref         string            `json:"$ref"`
		Description string            `json:"description"`
		AnyOf       []json.RawMessage `json:"anyOf"`
		OneOf       []json.RawMessage `json:"oneOf"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", "", false
	}
	if p.Ref != "" {
		def, name, ok := resolveRef(p.Ref, defs, 0)
		if !ok {
			return "", "", false
		}
		if inner, desc, ok := schemaDefName(def, defs, depth+1); ok {
			return inner, desc, true
		}
		var documented struct {
			Description string `json:"description"`
		}
		_ = json.Unmarshal(def, &documented)
		desc := documented.Description
		if desc == "" {
			desc = p.Description
		}
		return name, desc, true
	}

	alts := p.AnyOf
	if len(alts) == 0 {
		alts = p.OneOf
	}
	if len(alts) == 0 {
		return "", "", false
	}
	kept := make([]json.RawMessage, 0, len(alts))
	for _, alt := range alts {
		if isNullSchema(alt) {
			continue
		}
		kept = append(kept, alt)
	}
	if len(kept) == 1 {
		return schemaDefName(kept[0], defs, depth+1)
	}
	return "", "", false
}

// arrayItems returns the items schema of an array property.
func arrayItems(raw json.RawMessage) (json.RawMessage, bool) {
	var p struct {
		Type  any             `json:"type"`
		Items json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(raw, &p); err != nil || len(bytes.TrimSpace(p.Items)) == 0 {
		return nil, false
	}
	types := withoutNull(schemaTypes(p.Type))
	if len(types) != 1 || !strings.EqualFold(types[0], "array") {
		return nil, false
	}
	return p.Items, true
}

// resolveRef loads a $ref from $defs and follows a bare alias.
func resolveRef(ref string, defs map[string]json.RawMessage, depth int) (json.RawMessage, string, bool) {
	name := refName(ref)
	if depth > 8 || name == "" || defs == nil {
		return nil, "", false
	}
	raw, ok := defs[name]
	if !ok {
		return nil, "", false
	}

	var p struct {
		Type       any                        `json:"type"`
		Ref        string                     `json:"$ref"`
		Properties map[string]json.RawMessage `json:"properties"`
		AnyOf      []json.RawMessage          `json:"anyOf"`
		OneOf      []json.RawMessage          `json:"oneOf"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, "", false
	}
	if p.Ref != "" && len(schemaTypes(p.Type)) == 0 && len(p.Properties) == 0 && len(p.AnyOf) == 0 && len(p.OneOf) == 0 {
		return resolveRef(p.Ref, defs, depth+1)
	}
	return raw, name, true
}

func refName(ref string) string {
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		return ref[i+1:]
	}

	return ref
}

func allStrings(values []any) bool {
	if len(values) == 0 {
		return false
	}

	for _, v := range values {
		if _, ok := v.(string); !ok {
			return false
		}
	}

	return true
}

// nullDefault reports whether the property schema sets "default" to JSON null.
// A missing default is not null.
func nullDefault(raw json.RawMessage) bool {
	var probe struct {
		Default json.RawMessage `json:"default"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil || len(probe.Default) == 0 {
		return false
	}
	return bytes.Equal(bytes.TrimSpace(probe.Default), []byte("null"))
}

// pointerType makes goType a pointer unless it already is one.
func pointerType(goType string) string {
	if goType == "" || strings.HasPrefix(goType, "*") {
		return goType
	}
	return "*" + goType
}

func mapGoType(p ParamDef) string {
	switch t := p.Type.(type) {
	case []any:
		// Unions (including number|string expressions) stay any so the
		// generated package does not import solidcraft.
		return "any"

	case string:
		switch strings.ToLower(t) {
		case "string":
			return "string"
		case "boolean", "bool":
			return "bool"
		case "integer", "int":
			return "*int"
		case "number", "float", "length", "angle", "expression":
			// any, so a command package does not import solidcraft.Expr.
			return "any"
		case "point2d":
			return "[2]float64"
		case "point3d", "vector3d":
			return "[3]float64"
		case "array":
			return "[]any"
		case "object":
			return "map[string]any"
		}
	}

	return "any"
}
