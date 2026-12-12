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
	// Struct is set when the field is an object reached through $ref or $defs.
	// Slice means the field is an array of that object, enum, or alias.
	Struct *genStruct
	Slice  bool
	// Alias is set when a named $ref does not reduce to one struct or enum.
	Alias *genAlias
	// Expr is set when the field is a number or an expression string.
	// The emitted type is expr.Expr, or []expr.Expr when Slice is set.
	// A null schema default does not make it a pointer: a nil Expr is omitted.
	Expr bool
}

// genStruct is a named object built from a $defs entry.
type genStruct struct {
	Name   string
	Desc   string
	ForID  string
	Fields []genParam
	// Key identifies the field shape so identical objects share one Go type.
	Key string
}

// genEnum is a named string or int type with one const per wire value.
type genEnum struct {
	Underlying string // "string" or "int"
	Wires      []string
	HasEmpty   bool
	Consts     []genEnumConst
	// Name is the $defs name when the enum is a referenced definition.
	// Empty means the emitter derives a name from the enclosing struct.
	Name string
}

// genAlias is a named Go type for a $ref whose wire value stays any,
// map[string]any, or a slice of those. It keeps the definition's name
// on the field instead of a bare any.
type genAlias struct {
	Name       string
	Desc       string
	Underlying string
	Key        string
}

type genEnumConst struct {
	Suffix string
	Wire   string
}
