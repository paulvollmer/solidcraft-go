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
	Format      string            `json:"format"`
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
		return scalarGoType(types[0], p.Format)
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

func scalarGoType(t, format string) string {
	switch strings.ToLower(t) {
	case "string":
		return "string"

	case "boolean", "bool":
		return "bool"

	case "integer", "int":
		switch strings.ToLower(format) {
		case "uint", "uint8", "uint32", "uint64":
			return "uint64"
		default:
			return "int"
		}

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

// expressionSchema reports whether raw is a number-or-string expression
// after $ref and a single non-null anyOf/oneOf are followed.
// An id-or-name union stays a named any. The decision uses the $def's
// own description when the property only refers to that definition.
func expressionSchema(raw json.RawMessage, defs map[string]json.RawMessage, depth int) bool {
	return expressionAt(raw, defs, "", depth)
}

func expressionAt(raw json.RawMessage, defs map[string]json.RawMessage, name string, depth int) bool {
	if depth > 8 {
		return false
	}
	var p struct {
		Ref         string            `json:"$ref"`
		Description string            `json:"description"`
		Type        any               `json:"type"`
		AnyOf       []json.RawMessage `json:"anyOf"`
		OneOf       []json.RawMessage `json:"oneOf"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return false
	}
	if p.Ref != "" {
		def, refName, ok := resolveRef(p.Ref, defs, 0)
		if !ok {
			return false
		}
		if name == "" {
			name = refName
		}
		return expressionAt(def, defs, name, depth+1)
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
			return expressionAt(kept[0], defs, name, depth+1)
		}
		if len(kept) == 2 && numberAndStringBranches(kept[0], kept[1]) {
			return isExpressionName(name, p.Description)
		}
		return false
	}

	if numberAndStringTypes(withoutNull(schemaTypes(p.Type))) {
		return isExpressionName(name, p.Description)
	}
	return false
}

func numberAndStringBranches(a, b json.RawMessage) bool {
	return (isSoloType(a, "number") && isSoloType(b, "string")) ||
		(isSoloType(a, "string") && isSoloType(b, "number"))
}

func isSoloType(raw json.RawMessage, want string) bool {
	var p struct {
		Type  any               `json:"type"`
		Ref   string            `json:"$ref"`
		AnyOf []json.RawMessage `json:"anyOf"`
		OneOf []json.RawMessage `json:"oneOf"`
	}
	if err := json.Unmarshal(raw, &p); err != nil || p.Ref != "" || len(p.AnyOf) > 0 || len(p.OneOf) > 0 {
		return false
	}
	types := withoutNull(schemaTypes(p.Type))
	return len(types) == 1 && strings.EqualFold(types[0], want)
}

func numberAndStringTypes(types []string) bool {
	if len(types) != 2 {
		return false
	}
	a, b := strings.ToLower(types[0]), strings.ToLower(types[1])
	return (a == "number" && b == "string") || (a == "string" && b == "number")
}

func isExpressionName(name, desc string) bool {
	if isIDName(name, desc) {
		return false
	}
	if strings.Contains(strings.ToLower(desc), "expression") {
		return true
	}
	if strings.HasSuffix(name, "Expr") {
		return true
	}
	switch name {
	case "Formula", "JointValue", "MoveAngle", "MinorRadius", "SeamAngle", "ExpressionText":
		return true
	default:
		return false
	}
}

func isIDName(name, desc string) bool {
	if name == "IdOrName" || strings.HasSuffix(name, "Ref") || strings.HasSuffix(name, "Key") {
		return true
	}
	d := strings.ToLower(desc)
	return strings.Contains(d, "id or name") || strings.Contains(d, "by id") || strings.Contains(d, "id (a number) or")
}

// nullIsDistinct reports whether the description treats JSON null as a value
// the caller must be able to send, rather than as "leave the field out".
func nullIsDistinct(desc string) bool {
	return strings.Contains(strings.ToLower(desc), "null")
}

// defaultTrue reports whether the property schema sets "default" to true.
func defaultTrue(raw json.RawMessage) bool {
	var probe struct {
		Default json.RawMessage `json:"default"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil || len(probe.Default) == 0 {
		return false
	}
	return bytes.Equal(bytes.TrimSpace(probe.Default), []byte("true"))
}

// paramsText reads the registry params field when it is a documentation string.
func paramsText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '"' {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return ""
	}
	return text
}

// sharedGoType maps a repeated $def name onto a type in package expr.
// A leading "[]" means the definition is already a list.
func sharedGoType(defName string) (string, bool) {
	switch defName {
	case "PointExpr3", "Point3", "Direction3", "WorldPoint":
		return "expr.Point3", true
	case "Point2":
		return "expr.Point2", true
	case "StringList", "NameList":
		return "expr.StringList", true
	case "IdOrName", "SketchTarget", "SketchRef", "SketchKey", "ComponentRef", "FeatureRef", "JointKey", "PartRef":
		return "expr.Ref", true
	case "SnapPoint":
		return "expr.Snap", true
	case "CornerOrSnap":
		return "expr.Corner", true
	case "SketchPlane":
		return "expr.Plane", true
	case "EdgeRef":
		return "expr.Edge", true
	case "FaceRef":
		return "expr.Face", true
	case "EdgeRefs":
		return "[]expr.Edge", true
	case "FaceRefs":
		return "[]expr.Face", true
	default:
		return "", false
	}
}

// handStructName is a struct maintained by hand. The generator keeps it
// even when the CLI publishes an input schema for the same command.
func handStructName(id string) (string, bool) {
	switch id {
	case "solid.hole":
		return "Hole", true
	case "solid.loft":
		return "Loft", true
	default:
		return "", false
	}
}

// optionalIntPointer makes an optional integer a pointer so zero can be sent.
// Required integers stay int or uint64 values.
func optionalIntPointer(goType string, required bool) string {
	if required || goType == "" || strings.HasPrefix(goType, "[]") {
		return goType
	}
	base := strings.TrimPrefix(goType, "*")
	if base == "int" || base == "uint64" {
		return "*" + base
	}
	return goType
}

func mapGoType(p ParamDef) string {
	switch t := p.Type.(type) {
	case []any:
		// Legacy unions stay any. Schema expressions are expr.Expr instead.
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
			// Legacy numbers stay any. JSON Schema expressions are expr.Expr.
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
