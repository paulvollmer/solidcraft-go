package main

import "sort"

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
	g := genCommand{ID: doc.ID, Label: doc.Label, Desc: cleanComment(doc.Label)}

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
			Name:        field,
			JSONName:    name,
			GoType:      goTypeFromSchema(rawProp, schema.Defs, 0),
			Desc:        propDescription(rawProp),
			Required:    required[name],
			NullDefault: nullDefault(rawProp),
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
