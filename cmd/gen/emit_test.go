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

	files, err := generate(cmds, "", "github.com/paulvollmer/solidcraft-go/commands")
	if err != nil {
		t.Fatal(err)
	}

	params := files.Types["parameters"]
	if !strings.Contains(params, "package parameters\n") {
		t.Fatalf("parameters package header missing:\n%s", params)
	}
	if !strings.Contains(params, "type AddParams struct {") || !strings.Contains(params, "type ChangeParams struct {") {
		t.Fatalf("parameters structs:\n%s", params)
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
	if !strings.Contains(files.Types["sketch"], "type LineParams struct {") {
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
	if !strings.Contains(methods, "func (d *Design) ParametersAdd(p parameters.AddParams) *Design") {
		t.Fatalf("parameters methods:\n%s", methods)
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
	files, err := generate(cmds, "", "example.com/mod/commands")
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
	_, err = generate(cmds, "", "example.com/mod/commands")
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
	files, err := generate(cmds, "", "example.com/mod/commands")
	if err != nil {
		t.Fatal(err)
	}
	src := files.Types["select_"]
	if !strings.Contains(src, "package select_\n") || !strings.Contains(src, "type ModeParams struct {") {
		t.Fatalf("select package:\n%s", src)
	}
	if !strings.Contains(files.Methods["select_"], "func (d *Design) SelectMode(p select_.ModeParams) *Design") {
		t.Fatalf("select methods:\n%s", files.Methods["select_"])
	}
}

func TestGenerateRejectsBadGroup(t *testing.T) {
	raw := []byte(`[{"id":"foo-bar.baz","label":"Bad","input":{"type":"object","properties":{"n":{"type":"string"}}}}]`)
	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	_, err = generate(cmds, "", "example.com/mod/commands")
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
	]`), "", "example.com/mod/commands")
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
	]`), "", "example.com/mod/commands")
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

func mustParse(t *testing.T, raw string) []genCommand {
	t.Helper()
	cmds, err := parseCommands([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return cmds
}
