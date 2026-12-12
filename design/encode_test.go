package design

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/paulvollmer/solidcraft-go/commands/parameters"
	"github.com/paulvollmer/solidcraft-go/commands/sketch"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/expr"
)

func TestAddStructParameterValueMatchesJSON(t *testing.T) {
	comment := "hole"
	favorite := true
	p := parameters.Add{
		Name:     "d2",
		Comment:  &comment,
		Favorite: &favorite,
	}

	got := NewDesign().AddParams(p).Commands()
	if len(got) != 1 || got[0].Command != "parameters.add" {
		t.Fatalf("commands: %#v", got)
	}

	wantRaw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	gotRaw, err := json.Marshal(got[0].Params)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, gotRaw, wantRaw) {
		t.Fatalf("Add params\n got %s\nwant %s", gotRaw, wantRaw)
	}
	if !bytes.Contains(gotRaw, []byte(`"comment"`)) || !bytes.Contains(gotRaw, []byte(`"name"`)) {
		t.Fatalf("parameter object was collapsed: %s", gotRaw)
	}
}

func TestAddStructExprUsesWire(t *testing.T) {
	d2 := &parameters.Add{Name: "d2"}
	d1 := &parameters.Add{Name: "d1"}
	h := &parameters.Add{Name: "h"}

	part := NewDesign().
		SketchCircleCenter(sketch.CircleCenter{
			Center:   expr.Pt2MM(0, 0),
			Diameter: d2,
		}).
		SketchCircleCenter(sketch.CircleCenter{
			Center:   expr.Pt2MM(1, 2),
			Diameter: d1,
		}).
		SolidExtrude(solid.Extrude{
			Distance: h,
		})

	raw, err := part.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var script Script
	if err := json.Unmarshal(raw, &script); err != nil {
		t.Fatal(err)
	}
	if len(script.Commands) != 3 {
		t.Fatalf("commands: %s", raw)
	}
	if script.Commands[0].Params["diameter"] != "d2" {
		t.Fatalf("diameter: %#v\n%s", script.Commands[0].Params["diameter"], raw)
	}
	if script.Commands[1].Params["diameter"] != "d1" {
		t.Fatalf("diameter: %#v", script.Commands[1].Params["diameter"])
	}
	center, ok := script.Commands[0].Params["center"].([]any)
	if !ok || len(center) != 2 || center[0] != 0.0 || center[1] != 0.0 {
		t.Fatalf("center: %#v", script.Commands[0].Params["center"])
	}
	if script.Commands[2].Params["distance"] != "h" {
		t.Fatalf("distance: %#v\n%s", script.Commands[2].Params["distance"], raw)
	}
}

func TestAddStructKeepsZeroExpr(t *testing.T) {
	part := NewDesign().SketchCircleCenter(sketch.CircleCenter{
		Center:   expr.Pt2MM(0, 0),
		Diameter: expr.MM(0),
	})
	raw, err := part.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var script Script
	if err := json.Unmarshal(raw, &script); err != nil {
		t.Fatal(err)
	}
	if script.Commands[0].Params["diameter"] != 0.0 {
		t.Fatalf("zero expression was omitted: %s", raw)
	}
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var left, right any
	if err := json.Unmarshal(a, &left); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &right); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(left, right)
}
