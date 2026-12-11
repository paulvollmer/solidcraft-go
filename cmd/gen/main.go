package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os/exec"
	"sort"
	"strings"
	"unicode"
)

// commandDoc is one entry from `solidcraft-cli commands --schemas`.
// params used to be a map of parameter definitions. Current builds send a
// documentation string there and the JSON Schema on input.
type commandDoc struct {
	ID     string          `json:"id"`
	Label  string          `json:"label"`
	Input  json.RawMessage `json:"input"`
	Params json.RawMessage `json:"params"`
}

// ParamDef is the legacy params object, kept so an older CLI still generates.
type ParamDef struct {
	Type        any    `json:"type"` // string or []string (e.g. ["number", "string"])
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Default     any    `json:"default"`
	Enum        []any  `json:"enum"`
}

type genParam struct {
	Name     string
	JSONName string
	GoType   string
	Desc     string
	Required bool
	// Enum is set when the field is a string or integer enum.
	Enum *genEnum
}

// genEnum is a named string or int type with one const per wire value.
type genEnum struct {
	Underlying string // "string" or "int"
	Wires      []string
	HasEmpty   bool
	Consts     []genEnumConst
}

type genEnumConst struct {
	Suffix string
	Wire   string
}

type genCommand struct {
	ID     string
	Desc   string
	Params []genParam
	// MapParams is set when this build has no schema for the command.
	MapParams bool
	// NoParams is set when the schema lists no properties.
	NoParams bool
}

func main() {
	commandsDir := flag.String("commands-dir", "commands", "directory of per-group param packages, relative to the module root")
	methodsDir := flag.String("methods-dir", "design", "directory for design_<group>.gen.go method files")
	cliBin := flag.String("cli", "solidcraft-cli", "path to solidcraft-cli")
	prefix := flag.String("prefix", "", "optional command filter prefix (e.g. 'solid.' or 'sketch.')")
	flag.Parse()

	cmd := exec.Command(*cliBin, "commands", "--schemas")
	raw, err := cmd.Output()
	if err != nil {
		log.Fatalf("failed to run %s commands --schemas: %v", *cliBin, err)
	}

	commands, err := parseCommands(raw)
	if err != nil {
		log.Fatalf("failed to parse CLI output: %v", err)
	}

	modulePath, err := readModulePath()
	if err != nil {
		log.Fatal(err)
	}
	importBase, err := importBaseFor(modulePath, *commandsDir)
	if err != nil {
		log.Fatal(err)
	}

	files, err := generate(commands, *prefix, importBase)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGenerated(*commandsDir, *methodsDir, files); err != nil {
		log.Fatal(err)
	}
	if *prefix == "" {
		if err := removeStale(*commandsDir, *methodsDir, files); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Printf("Generated %d command packages and %d method files\n", len(files.Types), len(files.Methods))
}

func parseCommands(raw []byte) ([]genCommand, error) {
	var docs []commandDoc

	if err := json.Unmarshal(raw, &docs); err != nil {
		var wrapped struct {
			Commands []commandDoc `json:"commands"`
		}
		if err2 := json.Unmarshal(raw, &wrapped); err2 != nil {
			return nil, err
		}
		docs = wrapped.Commands
	}

	out := make([]genCommand, 0, len(docs))
	for _, doc := range docs {
		out = append(out, convertCommand(doc))
	}

	return out, nil
}

func convertCommand(doc commandDoc) genCommand {
	g := genCommand{ID: doc.ID, Desc: cleanComment(doc.Label)}

	if schema, ok := parseInputSchema(doc.Input); ok {
		if schema.Description != "" {
			g.Desc = schema.Description
		}

		if len(schema.Properties) == 0 {
			g.NoParams = true
			return g
		}

		required := map[string]bool{}
		for _, name := range schema.Required {
			required[name] = true
		}

		names := make([]string, 0, len(schema.Properties))
		for name := range schema.Properties {
			names = append(names, name)
		}

		sort.Strings(names)
		for _, name := range names {
			field := toPascalCase(name)
			if field == "" {
				continue
			}
			rawProp := schema.Properties[name]
			param := genParam{
				Name:     field,
				JSONName: name,
				GoType:   goTypeFromSchema(rawProp, schema.Defs, 0),
				Desc:     propDescription(rawProp),
				Required: required[name],
			}
			if spec, ok := enumFromSchema(rawProp, schema.Defs); ok {
				param.Enum = &spec
			}
			g.Params = append(g.Params, param)
		}

		if len(g.Params) == 0 {
			g.NoParams = true
		}

		return g
	}

	if params, ok := parseLegacyParams(doc.Params); ok {
		names := make([]string, 0, len(params))
		for name := range params {
			names = append(names, name)
		}

		sort.Strings(names)

		for _, name := range names {
			p := params[name]
			field := toPascalCase(name)
			if field == "" {
				continue
			}
			param := genParam{
				Name:     field,
				JSONName: name,
				GoType:   mapGoType(p),
				Desc:     p.Description,
				Required: p.Required,
			}
			if spec, ok := enumFromLegacy(p); ok {
				param.Enum = &spec
			}
			g.Params = append(g.Params, param)
		}

		if len(g.Params) == 0 {
			g.NoParams = true
		}

		return g
	}

	g.MapParams = true
	return g
}

type inputSchema struct {
	Description string                     `json:"description"`
	Properties  map[string]json.RawMessage `json:"properties"`
	Required    []string                   `json:"required"`
	Defs        map[string]json.RawMessage `json:"$defs"`
}

func parseInputSchema(raw json.RawMessage) (inputSchema, bool) {
	raw = bytes.TrimSpace(raw)

	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return inputSchema{}, false
	}

	var s inputSchema
	if err := json.Unmarshal(raw, &s); err != nil {
		return inputSchema{}, false
	}

	if s.Properties == nil {
		s.Properties = map[string]json.RawMessage{}
	}

	return s, true
}

func parseLegacyParams(raw json.RawMessage) (map[string]ParamDef, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return nil, false
	}

	var params map[string]ParamDef
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, false
	}

	return params, true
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
