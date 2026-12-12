package main

// genCommand is one command after its input schema has been lowered to Go.
// Emitters read only this model.
type genCommand struct {
	ID     string
	Label  string
	Desc   string
	Params []genParam
	// MapParams is set when this build has no schema for the command.
	MapParams bool
	// NoParams is set when the schema lists no properties.
	NoParams bool
}

type genParam struct {
	Name     string
	JSONName string
	GoType   string
	Desc     string
	Required bool
	// NullDefault is set when the schema default is JSON null.
	// The emitted Go type is then a pointer.
	NullDefault bool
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
