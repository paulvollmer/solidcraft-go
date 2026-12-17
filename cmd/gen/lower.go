package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// parseCommands reads the registry JSON and lowers every command.
func parseCommands(raw []byte) ([]genCommand, error) {
	docs, err := parseRegistry(raw)
	if err != nil {
		return nil, err
	}

	out := make([]genCommand, 0, len(docs))
	for _, doc := range docs {
		out = append(out, lowerCommand(doc))
	}
	return out, nil
}

func lowerCommand(doc registryCommand) genCommand {
	g := genCommand{
		ID:         doc.ID,
		Label:      doc.Label,
		Desc:       cleanComment(doc.Label),
		Planned:    doc.Planned,
		ParamsText: paramsText(doc.Params),
	}

	// Hole and Loft stay hand-written, including when the CLI publishes a schema.
	// Emitting that schema would redeclare the hand-written types.
	if name, ok := handStructName(doc.ID); ok {
		g.HandStruct = name
		return g
	}

	if doc.Input != nil {
		return lowerSchema(g, *doc.Input)
	}

	if params, ok := parseLegacyParams(doc.Params); ok {
		return lowerLegacy(g, params)
	}

	g.MapParams = true
	return g
}

func lowerSchema(g genCommand, schema schemaDoc) genCommand {
	if schema.Description != "" {
		g.Summary = cleanComment(schema.Description)
		g.Desc = g.Summary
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
	seen := map[string]bool{}
	for _, name := range names {
		param, ok := lowerProp(g.ID, name, schema.Properties[name], schema.Defs, required[name], seen)
		if !ok {
			continue
		}
		g.Params = append(g.Params, param)
	}

	if len(g.Params) == 0 {
		g.NoParams = true
	}
	return g
}

func lowerProp(cmdID, name string, raw json.RawMessage, defs map[string]json.RawMessage, required bool, seen map[string]bool) (genParam, bool) {
	field := toPascalCase(name)
	if field == "" {
		return genParam{}, false
	}

	param := genParam{
		Name:         field,
		JSONName:     name,
		GoType:       goTypeFromSchema(raw, defs, 0),
		Desc:         propDescription(raw),
		Required:     required,
		NullDefault:  nullDefault(raw),
		DistinctNull: nullIsDistinct(propDescription(raw)),
		DefaultTrue:  defaultTrue(raw),
	}
	if spec, ok := enumFromSchema(raw, defs); ok {
		param.Enum = &spec
	}
	if st, ok := lowerRefStruct(cmdID, raw, defs, seen); ok {
		param.Struct = st
		param.Enum = nil
		if param.Desc == "" {
			param.Desc = st.Desc
		}
	}
	if elem, ok := arrayItems(raw); ok {
		if st, ok := lowerRefStruct(cmdID, elem, defs, seen); ok {
			param.Struct = st
			param.Slice = true
			param.Enum = nil
		} else if spec, ok := enumFromSchema(elem, defs); ok {
			param.Enum = &spec
			param.Slice = true
			param.Struct = nil
		}
	}
	markExpression(&param, raw, defs)
	attachAlias(&param, raw, defs)
	if param.Desc == "" {
		param.Desc = borrowedDescription(raw, defs)
	}
	param.Desc = composeFieldDoc(param.Desc, raw)
	if !param.Expr {
		param.GoType = optionalIntPointer(param.GoType, required)
	}
	return param, true
}

// markExpression types a number-or-string expression as expr.Expr.
// The call is before attachAlias so LengthExpr is not also a named any.
func markExpression(param *genParam, raw json.RawMessage, defs map[string]json.RawMessage) {
	target := raw
	slice := false
	if elem, ok := arrayItems(raw); ok {
		target = elem
		slice = true
	}
	if !expressionSchema(target, defs, 0) {
		return
	}
	param.Expr = true
	param.Slice = slice
	param.Struct = nil
	param.Enum = nil
	param.Alias = nil
	param.GoType = "expr.Expr"
	if slice {
		param.GoType = "[]expr.Expr"
	}
}

// attachAlias names a $ref that is still any, a map, or a slice of those.
// A number-or-string id such as IdOrName stays a named any instead of a bare any.
func attachAlias(param *genParam, raw json.RawMessage, defs map[string]json.RawMessage) {
	if param.Expr || param.Struct != nil || param.Enum != nil || !untypedGo(param.GoType) {
		return
	}

	target := raw
	element := false
	if elem, ok := arrayItems(raw); ok {
		if _, _, named := schemaDefName(elem, defs, 0); named {
			target = elem
			element = true
		}
	}
	defName, desc, ok := schemaDefName(target, defs, 0)
	if !ok {
		return
	}
	if shared, ok := sharedGoType(defName); ok {
		param.Alias = nil
		param.Struct = nil
		param.Enum = nil
		param.GoType = shared
		if element && !strings.HasPrefix(shared, "[]") {
			param.Slice = true
			param.GoType = "[]" + shared
		}
		return
	}
	pascal := toPascalCase(defName)
	if !validIdent(pascal) {
		return
	}
	underlying := param.GoType
	if element {
		underlying = strings.TrimPrefix(param.GoType, "[]")
		param.Slice = true
	}
	param.Alias = &genAlias{
		Name:       pascal,
		Desc:       cleanComment(desc),
		Underlying: underlying,
		Key:        pascal + "|" + underlying,
	}
}

func untypedGo(goType string) bool {
	switch goType {
	case "any", "[]any", "map[string]any":
		return true
	default:
		return false
	}
}

// lowerRefStruct builds a Go struct when raw has no type and $ref names an
// object in $defs. seen stops a $ref cycle from recursing.
func lowerRefStruct(cmdID string, raw json.RawMessage, defs map[string]json.RawMessage, seen map[string]bool) (*genStruct, bool) {
	def, name, ok := refObjectRaw(raw, defs)
	if !ok || (name != "" && seen[name]) {
		return nil, false
	}

	var obj struct {
		Description string                     `json:"description"`
		Properties  map[string]json.RawMessage `json:"properties"`
		Required    []string                   `json:"required"`
	}
	if err := json.Unmarshal(def, &obj); err != nil || len(obj.Properties) == 0 {
		return nil, false
	}

	next := map[string]bool{}
	for k, v := range seen {
		next[k] = v
	}
	if name != "" {
		next[name] = true
	}

	required := map[string]bool{}
	for _, field := range obj.Required {
		required[field] = true
	}

	names := make([]string, 0, len(obj.Properties))
	for field := range obj.Properties {
		names = append(names, field)
	}
	sort.Strings(names)

	st := &genStruct{
		Name:  toPascalCase(name),
		Desc:  cleanComment(obj.Description),
		ForID: cmdID,
	}
	for _, field := range names {
		param, ok := lowerProp(cmdID, field, obj.Properties[field], defs, required[field], next)
		if !ok {
			continue
		}
		st.Fields = append(st.Fields, param)
	}
	if len(st.Fields) == 0 {
		return nil, false
	}
	st.Key = structKey(st.Fields)
	return st, true
}

func structKey(fields []genParam) string {
	var b strings.Builder
	for _, f := range fields {
		fmt.Fprintf(&b, "%s req=%v null=%v slice=%v expr=%v go=%s enum=%s", f.JSONName, f.Required, f.NullDefault, f.Slice, f.Expr, f.GoType, enumKey(f.Enum))
		if f.Struct != nil {
			b.WriteString("{")
			b.WriteString(f.Struct.Key)
			b.WriteString("}")
		}
		if f.Alias != nil {
			b.WriteString(" alias=")
			b.WriteString(f.Alias.Key)
		}
		b.WriteString(";")
	}
	return b.String()
}

func enumKey(e *genEnum) string {
	if e == nil {
		return ""
	}
	return e.Underlying + ":" + strings.Join(e.Wires, ",")
}

func lowerLegacy(g genCommand, params map[string]ParamDef) genCommand {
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
