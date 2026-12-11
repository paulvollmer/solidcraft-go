package main

import (
	"bytes"
	"encoding/json"
)

// registryCommand is one record from `solidcraft-cli commands --schemas`.
type registryCommand struct {
	ID             string        `json:"id"`
	Label          string        `json:"label"`
	Icon           string        `json:"icon"`
	Panel          string        `json:"panel"`
	Tab            string        `json:"tab"`
	Enabled        bool          `json:"enabled"`
	DisabledReason *string       `json:"disabled_reason"`
	Shortcut       *string       `json:"shortcut"`
	State          *commandState `json:"state"`
	Planned        string        `json:"planned"`
	// Params is a documentation string on current builds. Older builds sent
	// a map of parameter definitions, which parseLegacyParams still reads.
	Params json.RawMessage `json:"params"`
	Input  *schemaDoc      `json:"input"`
	Output *schemaDoc      `json:"output"`
}

type commandState struct {
	Checked *bool `json:"checked"`
	Pressed bool  `json:"pressed"`
}

// ParamDef is the legacy params object, kept so an older CLI still generates.
type ParamDef struct {
	Type        any    `json:"type"` // string or []string (e.g. ["number", "string"])
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Default     any    `json:"default"`
	Enum        []any  `json:"enum"`
}

// parseRegistry reads a command array, or {"commands":[...]} from an older shape.
func parseRegistry(raw []byte) ([]registryCommand, error) {
	var docs []registryCommand
	errUnmarshalDocs := json.Unmarshal(raw, &docs)
	if errUnmarshalDocs != nil {
		var wrapped struct {
			Commands []registryCommand `json:"commands"`
		}
		errUnmarshalWrapped := json.Unmarshal(raw, &wrapped)
		if errUnmarshalWrapped != nil {
			return nil, errUnmarshalDocs
		}

		docs = wrapped.Commands
	}

	return docs, nil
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
