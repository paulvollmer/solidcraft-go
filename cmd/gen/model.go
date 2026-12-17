package main

// genCommand is one command after its input schema has been lowered to Go.
// Emitters read only this model.
type genCommand struct {
	ID    string
	Label string
	// Desc is the label, or the input schema description when that is set.
	// Method and struct comments prefer Summary, then ParamsText, then Label.
	Desc string
	// Summary is the input schema description. Empty when the schema has none.
	Summary string
	Params  []genParam
	// MapParams is set when this build has no schema for the command.
	MapParams bool
	// NoParams is set when the schema lists no properties.
	NoParams bool
	// Planned is the registry's planned marker. Those commands are not emitted.
	Planned string
	// ParamsText is the registry's params string, kept for commands with no input schema.
	ParamsText string
	// HandStruct is a Go struct written by hand for a command that has no input schema.
	HandStruct string
}

type genParam struct {
	Name     string
	JSONName string
	GoType   string
	Desc     string
	Required bool
	// NullDefault is set when the schema default is JSON null.
	NullDefault bool
	// DistinctNull is set when the description says null is a value of its own,
	// such as clearing a field. The emitted type is then a pointer.
	DistinctNull bool
	// DefaultTrue is set when a bool defaults to true.
	// An optional field is then a pointer, so false is sent.
	DefaultTrue bool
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
	// Desc is the description of the $def that owns the enum.
	// An inline enum leaves this empty so the field comment is not repeated on the type.
	Desc string
	// Notes is per-wire documentation from oneOf or anyOf branches, parallel to Wires.
	// A plain enum array leaves the matching entries empty.
	Notes []string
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
	// Desc is the oneOf or anyOf branch description for Wire.
	Desc string
}
