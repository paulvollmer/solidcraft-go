package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateGroupsStructsByIDPrefix(t *testing.T) {
	raw := []byte(`[
		{"id":"parameters.add","label":"Add a parameter","input":{"type":"object","description":"Add a user parameter.","properties":{"name":{"type":"string","description":"Parameter name"},"expression":{"type":"string"}},"required":["name"]}},
		{"id":"parameters.change","label":"Change","input":{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}},
		{"id":"sketch.line","label":"Line","input":{"type":"object","properties":{"start":{"type":"string"}}}},
		{"id":"sketch.finish","label":"Finish","input":{"type":"object","properties":{}}},
		{"id":"ui.open","label":"Open","input":{"type":"object","properties":{"x":{"type":"string"}}}},
		{"id":"view.fit","label":"Fit","input":{"type":"object","properties":{"x":{"type":"string"}}}},
		{"id":"solid.rebuild","label":"Rebuild","params":"no schema"}
	]`)

	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}

	files, err := generate(cmds, "", "github.com/paulvollmer/solidcraft-go", "github.com/paulvollmer/solidcraft-go/commands")
	if err != nil {
		t.Fatal(err)
	}

	params := files.Types["parameters"]
	if !strings.Contains(params, "package parameters\n") {
		t.Fatalf("parameters package header missing:\n%s", params)
	}
	if !strings.Contains(params, "type Add struct {") || !strings.Contains(params, "type Change struct {") {
		t.Fatalf("parameters structs:\n%s", params)
	}
	if !strings.Contains(params, "func (Add) GetID() string {\n\treturn \"parameters.add\"\n}") {
		t.Fatalf("parameters GetID:\n%s", params)
	}
	if !strings.Contains(params, "func (Add) GetLabel() string {\n\treturn \"Add a parameter\"\n}") {
		t.Fatalf("parameters GetLabel:\n%s", params)
	}
	if !strings.Contains(files.Types["sketch"], "func (Line) GetID() string {\n\treturn \"sketch.line\"\n}") {
		t.Fatalf("sketch GetID:\n%s", files.Types["sketch"])
	}
	if !strings.Contains(files.Types["sketch"], "func (Line) GetLabel() string {\n\treturn \"Line\"\n}") {
		t.Fatalf("sketch GetLabel:\n%s", files.Types["sketch"])
	}
	if strings.Contains(params, "ParametersAdd") || strings.Contains(params, "solidcraft") {
		t.Fatalf("parameters package should only hold structs:\n%s", params)
	}
	if !strings.Contains(params, "Name string `json:\"name\"`") {
		t.Fatalf("required name field:\n%s", params)
	}
	if !strings.Contains(params, "Expression string `json:\"expression,omitempty\"`") {
		t.Fatalf("optional expression field:\n%s", params)
	}

	if _, ok := files.Types["sketch"]; !ok {
		t.Fatal("sketch types missing")
	}
	if !strings.Contains(files.Types["sketch"], "type Line struct {") {
		t.Fatalf("sketch structs:\n%s", files.Types["sketch"])
	}
	if strings.Contains(files.Types["sketch"], "Finish") {
		t.Fatalf("command with no fields should not get a struct:\n%s", files.Types["sketch"])
	}

	if _, ok := files.Types["ui"]; ok {
		t.Fatal("ui package was emitted")
	}
	if _, ok := files.Types["view"]; ok {
		t.Fatal("view package was emitted")
	}
	if _, ok := files.Methods["ui"]; ok {
		t.Fatal("ui methods were emitted")
	}
	if _, ok := files.Types["solid"]; ok {
		t.Fatal("map-params group should not get a struct package")
	}

	methods := files.Methods["parameters"]
	if !strings.Contains(methods, "func (d *Design) ParametersAdd(p parameters.Add) *Design") {
		t.Fatalf("parameters methods:\n%s", methods)
	}
	if !strings.Contains(methods, "return d.addStruct(p.GetID(), p)") {
		t.Fatalf("struct method should use GetID:\n%s", methods)
	}
	if !strings.Contains(methods, `"github.com/paulvollmer/solidcraft-go/commands/parameters"`) {
		t.Fatalf("parameters import:\n%s", methods)
	}
	if !strings.Contains(files.Methods["sketch"], "func (d *Design) SketchFinish() *Design") {
		t.Fatalf("sketch methods:\n%s", files.Methods["sketch"])
	}
	if strings.Contains(files.Methods["sketch"], "commands/sketch") && strings.Contains(files.Methods["sketch"], "SketchFinish(p") {
		t.Fatal("no-param method should not take a struct")
	}
	if !strings.Contains(files.Methods["solid"], "func (d *Design) SolidRebuild(p map[string]any) *Design") {
		t.Fatalf("solid methods:\n%s", files.Methods["solid"])
	}
}

func TestGenerateLegacyParamsUseAny(t *testing.T) {
	raw := []byte(`[{"id":"parameters.add","label":"Add","params":{"expression":{"type":["number","string"],"description":"expr"}}}]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(files.Types["parameters"], "Expression any `json:\"expression,omitempty\"`") {
		t.Fatalf("legacy field:\n%s", files.Types["parameters"])
	}
}

func TestGeneratePascalCollision(t *testing.T) {
	raw := []byte(`[
		{"id":"parameters.foo_bar","label":"A","input":{"type":"object","properties":{"n":{"type":"string"}}}},
		{"id":"parameters.foo.bar","label":"B","input":{"type":"object","properties":{"n":{"type":"string"}}}}
	]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	_, err = generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err == nil {
		t.Fatal("expected collision error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "parameters.foo_bar") || !strings.Contains(msg, "parameters.foo.bar") {
		t.Fatal(msg)
	}
}

func TestGenerateKeywordPackage(t *testing.T) {
	raw := []byte(`[{"id":"select.mode","label":"Mode","input":{"type":"object","properties":{"mode":{"type":"string"}},"required":["mode"]}}]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	src := files.Types["select_"]
	if !strings.Contains(src, "package select_\n") || !strings.Contains(src, "type Mode struct {") {
		t.Fatalf("select package:\n%s", src)
	}
	if !strings.Contains(files.Methods["select_"], "func (d *Design) SelectMode(p select_.Mode) *Design") {
		t.Fatalf("select methods:\n%s", files.Methods["select_"])
	}
}

func TestGenerateRejectsBadGroup(t *testing.T) {
	raw := []byte(`[{"id":"foo-bar.baz","label":"Bad","input":{"type":"object","properties":{"n":{"type":"string"}}}}]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	_, err = generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err == nil || !strings.Contains(err.Error(), "foo-bar.baz") {
		t.Fatalf("got %v", err)
	}
}

func TestRemoveStale(t *testing.T) {
	root := t.TempDir()
	commandsDir := filepath.Join(root, "commands")
	methodsDir := root

	first, err := generate(mustParse(t, `[
		{"id":"parameters.add","label":"Add","input":{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}},
		{"id":"sketch.line","label":"Line","input":{"type":"object","properties":{"start":{"type":"string"}}}}
	]`), "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	if err := writeGenerated(commandsDir, methodsDir, first); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(commandsDir, "sketch", "notes.txt")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldMonolith := filepath.Join(methodsDir, "commands.gen.go")
	if err := os.WriteFile(oldMonolith, []byte("package solidcraft\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	second, err := generate(mustParse(t, `[
		{"id":"parameters.add","label":"Add","input":{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}}
	]`), "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	if err := writeGenerated(commandsDir, methodsDir, second); err != nil {
		t.Fatal(err)
	}
	if err := removeStale(commandsDir, methodsDir, second); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(commandsDir, "parameters", "types.gen.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(commandsDir, "sketch", "types.gen.go")); !os.IsNotExist(err) {
		t.Fatalf("stale sketch types: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(methodsDir, "design_sketch.gen.go")); !os.IsNotExist(err) {
		t.Fatalf("stale sketch methods: %v", err)
	}
	if _, err := os.Stat(filepath.Join(methodsDir, "design_parameters.gen.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldMonolith); !os.IsNotExist(err) {
		t.Fatalf("old commands.gen.go: %v", err)
	}
}

func TestRefObjectBecomesStruct(t *testing.T) {
	raw := []byte(`[
		{"id":"surface.blend","label":"Blend","input":{
			"type":"object",
			"$defs":{
				"BlendSide":{"type":"object","description":"One side of the blend.","properties":{
					"body":{"type":"string","description":"Body name"},
					"edges":{"type":"array","items":{"$ref":"#/$defs/Edge"}}
				},"required":["body"]},
				"Edge":{"type":"object","properties":{"index":{"type":"integer"}}},
				"SketchPlane":{"anyOf":[{"type":"string"},{"type":"object","properties":{"name":{"type":"string"}}}]},
				"DrawId":{"type":"string"}
			},
			"properties":{
				"from":{"$ref":"#/$defs/BlendSide"},
				"to":{"$ref":"#/$defs/BlendSide"},
				"plane":{"$ref":"#/$defs/SketchPlane"},
				"id":{"$ref":"#/$defs/DrawId"}
			},
			"required":["from"]
		}}
	]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	src := files.Types["surface"]
	if strings.Count(src, "type BlendSide struct {") != 1 {
		t.Fatalf("shared def should be one struct:\n%s", src)
	}
	if !strings.Contains(src, "Body string `json:\"body\"`") {
		t.Fatalf("required object field:\n%s", src)
	}
	if !strings.Contains(src, "Edges []Edge `json:\"edges,omitempty\"`") {
		t.Fatalf("array of ref object:\n%s", src)
	}
	if !strings.Contains(src, "Index *int `json:\"index,omitempty\"`") {
		t.Fatalf("nested integer:\n%s", src)
	}
	if !strings.Contains(src, "From BlendSide `json:\"from\"`") || !strings.Contains(src, "To BlendSide `json:\"to,omitempty\"`") {
		t.Fatalf("ref fields:\n%s", src)
	}
	if !strings.Contains(src, "Plane expr.Plane `json:\"plane,omitempty\"`") || strings.Contains(src, "type SketchPlane any") {
		t.Fatalf("sketch plane uses expr.Plane:\n%s", src)
	}
	if !strings.Contains(src, "\"example.com/mod/expr\"\n") {
		t.Fatalf("expr import:\n%s", src)
	}
	if !strings.Contains(src, "ID string `json:\"id,omitempty\"`") {
		t.Fatalf("string ref:\n%s", src)
	}
	if strings.Contains(src, "map[string]any") {
		t.Fatalf("object ref became a map:\n%s", src)
	}
}

func TestRecursiveRefDefs(t *testing.T) {
	raw := []byte(`[
		{"id":"motion.simulate","label":"Simulate","input":{
			"type":"object",
			"$defs":{
				"DamperParam":{"type":"object","description":"One damper.","properties":{
					"bound":{"$ref":"#/$defs/LimitBound"},
					"joint":{"$ref":"#/$defs/IdOrName"},
					"return_spring":{"anyOf":[{"$ref":"#/$defs/ReturnSpringParam"},{"type":"null"}]}
				},"required":["bound","joint"]},
				"LimitBound":{"oneOf":[
					{"const":"min","type":"string"},
					{"const":"max","type":"string"}
				]},
				"IdOrName":{"description":"A feature's id (a number) or its name.","type":["number","string"]},
				"ReturnSpringParam":{"type":"object","description":"A return spring.","properties":{
					"stiffness":{"type":"number"}
				},"required":["stiffness"]}
			},
			"properties":{"dampers":{"type":"array","items":{"$ref":"#/$defs/DamperParam"}}},
			"required":["dampers"]
		}}
	]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	src := files.Types["motion"]
	if !strings.Contains(src, "Dampers []DamperParam `json:\"dampers\"`") {
		t.Fatalf("array of ref object:\n%s", src)
	}
	if !strings.Contains(src, "Bound LimitBound `json:\"bound\"`") || !strings.Contains(src, "LimitBoundMin LimitBound = \"min\"") {
		t.Fatalf("const oneOf enum:\n%s", src)
	}
	if !strings.Contains(src, "Joint expr.Ref `json:\"joint\"`") || strings.Contains(src, "type IdOrName any") {
		t.Fatalf("number-or-string ref:\n%s", src)
	}
	if !strings.Contains(src, "ReturnSpring ReturnSpringParam `json:\"return_spring,omitempty\"`") {
		t.Fatalf("anyOf ref object:\n%s", src)
	}
	if strings.Contains(src, "Joint any ") || strings.Contains(src, "Bound any ") || strings.Contains(src, "ReturnSpring map[string]any") {
		t.Fatalf("ref collapsed:\n%s", src)
	}
}

func TestNullDefaultIsPointer(t *testing.T) {
	raw := []byte(`[
		{"id":"sketch.line","label":"Line","input":{"type":"object","properties":{
			"closed":{"type":["boolean","null"],"default":null},
			"start":{"type":["string","null"]},
			"view":{"type":["integer","null"],"default":null},
			"note":{"type":"string","default":""},
			"mode":{"type":"string","enum":["open","closed"],"default":null}
		}}}
	]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	src := files.Types["sketch"]
	if !strings.Contains(src, "Closed *bool `json:\"closed,omitempty\"`") {
		t.Fatalf("null default bool stays a pointer so false can be sent:\n%s", src)
	}
	if !strings.Contains(src, "Start string `json:\"start,omitempty\"`") {
		t.Fatalf("nullable type without a null default stays a value:\n%s", src)
	}
	if !strings.Contains(src, "View *int `json:\"view,omitempty\"`") || strings.Contains(src, "**int") {
		t.Fatalf("optional integer stays one pointer:\n%s", src)
	}
	if !strings.Contains(src, "Note string `json:\"note,omitempty\"`") {
		t.Fatalf("non-null default:\n%s", src)
	}
	if !strings.Contains(src, "Mode LineMode `json:\"mode,omitempty\"`") || strings.Contains(src, "*LineMode") {
		t.Fatalf("null default enum without a documented null stays a value:\n%s", src)
	}
}

func TestGenerateEnums(t *testing.T) {
	raw := []byte(`[
		{"id":"solid.extrude","label":"Extrude","input":{"type":"object","properties":{
			"operation":{"type":"string","description":"How to combine","enum":["new","join"]},
			"distance":{"type":"string"},
			"side":{"type":"string","enum":["side1","side_1"]}
		},"required":["operation"]}},
		{"id":"frame.member","label":"Member","input":{"type":"object","properties":{
			"up":{"type":"string","enum":["X","-X"]}
		}}},
		{"id":"inspect.machinability","label":"Machine","input":{"type":"object","properties":{
			"machine":{"type":"string","enum":["3axis"]}
		}}},
		{"id":"solid.shell","label":"Shell","input":{"type":"object","properties":{
			"direction":{"type":["string","null"],"enum":["inside",null]}
		}}},
		{"id":"drawing.view.flat","label":"Flat","input":{"type":"object","properties":{
			"turn":{"type":"integer","enum":[0,90]}
		}}}
	]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}

	solid := files.Types["solid"]
	if !strings.Contains(solid, "type ExtrudeOperation string") {
		t.Fatalf("extrude enum type:\n%s", solid)
	}
	if !strings.Contains(solid, `ExtrudeOperationNew ExtrudeOperation = "new"`) || !strings.Contains(solid, `ExtrudeOperationJoin ExtrudeOperation = "join"`) {
		t.Fatalf("extrude consts:\n%s", solid)
	}
	if !strings.Contains(solid, "Operation ExtrudeOperation `json:\"operation\"`") {
		t.Fatalf("required enum field:\n%s", solid)
	}
	if !strings.Contains(solid, "Distance string `json:\"distance,omitempty\"`") {
		t.Fatalf("non-enum field:\n%s", solid)
	}
	if !strings.Contains(solid, `ExtrudeSideSide1 ExtrudeSide = "side1"`) || !strings.Contains(solid, `ExtrudeSideSide_1 ExtrudeSide = "side_1"`) {
		t.Fatalf("separator kept when suffixes collide:\n%s", solid)
	}

	frame := files.Types["frame"]
	if !strings.Contains(frame, `MemberUpX MemberUp = "X"`) || !strings.Contains(frame, `MemberUpNegX MemberUp = "-X"`) {
		t.Fatalf("signed axis consts:\n%s", frame)
	}

	inspect := files.Types["inspect"]
	if !strings.Contains(inspect, `MachinabilityMachineCmd3axis MachinabilityMachine = "3axis"`) {
		t.Fatalf("digit enum const:\n%s", inspect)
	}

	shell := files.Types["solid"]
	if !strings.Contains(shell, "type ShellDirection string") || !strings.Contains(shell, `ShellDirectionInside ShellDirection = "inside"`) {
		t.Fatalf("nullable enum:\n%s", shell)
	}
	if strings.Contains(shell, "ShellDirectionNull") {
		t.Fatalf("null became a const:\n%s", shell)
	}
	if !strings.Contains(shell, "Direction ShellDirection `json:\"direction,omitempty\"`") {
		t.Fatalf("optional enum field:\n%s", shell)
	}

	drawing := files.Types["drawing"]
	if !strings.Contains(drawing, "type ViewFlatTurn int") {
		t.Fatalf("int enum:\n%s", drawing)
	}
	if !strings.Contains(drawing, "ViewFlatTurnCmd0 ViewFlatTurn = 0") || !strings.Contains(drawing, "ViewFlatTurnCmd90 ViewFlatTurn = 90") {
		t.Fatalf("int consts:\n%s", drawing)
	}
	if !strings.Contains(drawing, "Turn *ViewFlatTurn `json:\"turn,omitempty\"`") {
		t.Fatalf("optional int enum field:\n%s", drawing)
	}
}

func TestGenerateEnumSuffixCollision(t *testing.T) {
	raw := []byte(`[{"id":"sketch.line","label":"Line","input":{"type":"object","properties":{
		"continuity":{"type":"string","enum":["g1","G1"]}
	}}}]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	_, err = generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err == nil {
		t.Fatal("expected suffix collision")
	}
	msg := err.Error()
	if !strings.Contains(msg, "g1") || !strings.Contains(msg, "G1") {
		t.Fatal(msg)
	}
}

func TestExpressionFieldIsExpr(t *testing.T) {
	raw := []byte(`[
		{"id":"sketch.circle.center","label":"Circle","input":{
			"type":"object",
			"$defs":{
				"LengthExpr":{"description":"A length: a number or an expression such as \"w / 2\".","anyOf":[{"type":"number"},{"type":"string"}]},
				"IdOrName":{"description":"A feature's id (a number) or its name.","type":["number","string"]},
				"MarkerPosition":{"description":"The number of features to keep active, as a number or as text, or \"end\".","anyOf":[{"type":"number"},{"type":"string"}]},
				"JointValue":{"description":"A number or an expression.","anyOf":[{"type":"number"},{"type":"string"}]}
			},
			"properties":{
				"diameter":{"description":"The diameter, in mm.","default":null,"anyOf":[{"$ref":"#/$defs/LengthExpr"},{"type":"null"}]},
				"joint":{"$ref":"#/$defs/IdOrName"},
				"marker":{"$ref":"#/$defs/MarkerPosition"},
				"values":{"type":"array","items":{"$ref":"#/$defs/JointValue"}},
				"canvas":{"description":"The canvas, by id or name.","type":["number","string"]}
			},
			"required":["joint"]
		}},
		{"id":"expr.eval","label":"Eval","input":{
			"type":"object",
			"$defs":{"ExpressionText":{"description":"An expression as text, or a number.","type":["number","string"]}},
			"properties":{"text":{"$ref":"#/$defs/ExpressionText"}},
			"required":["text"]
		}}
	]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}

	src := files.Types["sketch"]
	if !strings.Contains(src, "\"example.com/mod/expr\"\n") {
		t.Fatalf("expr import:\n%s", src)
	}
	if !strings.Contains(src, "Diameter expr.Expr `json:\"diameter,omitempty\"`") {
		t.Fatalf("expression field:\n%s", src)
	}
	if strings.Contains(src, "*expr.Expr") || strings.Contains(src, "type LengthExpr any") {
		t.Fatalf("expression became a pointer or a named any:\n%s", src)
	}
	if !strings.Contains(src, "Joint expr.Ref `json:\"joint\"`") || strings.Contains(src, "type IdOrName any") {
		t.Fatalf("id or name uses expr.Ref:\n%s", src)
	}
	if !strings.Contains(src, "type MarkerPosition any\n") || !strings.Contains(src, "Marker MarkerPosition ") {
		t.Fatalf("marker stays a named any:\n%s", src)
	}
	if !strings.Contains(src, "Values []expr.Expr `json:\"values,omitempty\"`") {
		t.Fatalf("expression slice:\n%s", src)
	}
	if !strings.Contains(src, "Canvas any `json:\"canvas,omitempty\"`") {
		t.Fatalf("inline id stays any:\n%s", src)
	}

	eval := files.Types["expr"]
	if !strings.Contains(eval, "scxexpr \"example.com/mod/expr\"") || !strings.Contains(eval, "Text scxexpr.Expr `json:\"text\"`") {
		t.Fatalf("package expr aliases the leaf import:\n%s", eval)
	}
	if strings.Contains(eval, "type ExpressionText any") {
		t.Fatalf("expression text stayed a named any:\n%s", eval)
	}
}

func TestSharedPointAndIntegerFormat(t *testing.T) {
	raw := []byte(`[
		{"id":"solid.box","label":"Box","input":{
			"type":"object",
			"$defs":{
				"PointExpr3":{"description":"A point: [x, y, z], each a number or a length expression.","anyOf":[
					{"type":"array","items":{"type":["number","string"]},"minItems":3,"maxItems":3}
				]},
				"StringList":{"description":"A name, or a list of names.","anyOf":[{"type":"string"},{"type":"array","items":{"type":"string"}}]}
			},
			"properties":{
				"center":{"$ref":"#/$defs/PointExpr3"},
				"body_name":{"type":"string","default":null,"description":"The new body's name."},
				"clear":{"type":"string","default":null,"description":"null clears the note."},
				"axes":{"type":"boolean","default":true,"description":"Draw the axes. Default: true."},
				"index":{"type":"integer","format":"uint64"},
				"count":{"type":"integer","format":"uint64"}
			},
			"required":["count"]
		}},
		{"id":"solid.hole","label":"Hole","params":"position: [x,y,z]"},
		{"id":"drawing.view.base.planned","label":"Base View","planned":"4816","params":"hidden"},
		{"id":"inspect.compare_picture","label":"Compare Picture","params":"reference: path to a PNG"}
	]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(cmds, "", "example.com/mod", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	solid := files.Types["solid"]
	if !strings.Contains(solid, "Center expr.Point3 `json:\"center,omitempty\"`") || strings.Contains(solid, "type PointExpr3 any") {
		t.Fatalf("point expr:\n%s", solid)
	}
	if !strings.Contains(solid, "BodyName string `json:\"body_name,omitempty\"`") {
		t.Fatalf("plain null default stays a string:\n%s", solid)
	}
	if !strings.Contains(solid, "Clear *string `json:\"clear,omitempty\"`") {
		t.Fatalf("documented null stays a pointer:\n%s", solid)
	}
	if !strings.Contains(solid, "Axes *bool `json:\"axes,omitempty\"`") {
		t.Fatalf("bool default true:\n%s", solid)
	}
	if !strings.Contains(solid, "Index *uint64 `json:\"index,omitempty\"`") || !strings.Contains(solid, "Count uint64 `json:\"count\"`") {
		t.Fatalf("uint64 format:\n%s", solid)
	}
	if strings.Contains(solid, "type Hole struct") {
		t.Fatalf("hand struct was emitted:\n%s", solid)
	}
	methods := files.Methods["solid"]
	if !strings.Contains(methods, "func (d *Design) SolidHole(p solid.Hole) *Design") {
		t.Fatalf("hand method:\n%s", methods)
	}
	if !strings.Contains(methods, "position: [x,y,z]") {
		t.Fatalf("hand method keeps the params note:\n%s", methods)
	}
	if _, ok := files.Methods["drawing"]; ok {
		t.Fatalf("planned command was emitted:\n%s", files.Methods["drawing"])
	}
	inspect := files.Methods["inspect"]
	if !strings.Contains(inspect, "func (d *Design) InspectComparePicture(p map[string]any) *Design") || !strings.Contains(inspect, "reference: path to a PNG") {
		t.Fatalf("schemaless params note:\n%s", inspect)
	}
}

func mustParse(t *testing.T, raw string) []genCommand {
	t.Helper()
	cmds, err := parseCommands([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return cmds
}
