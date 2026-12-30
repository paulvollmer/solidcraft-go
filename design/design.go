package design

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/paulvollmer/solidcraft-go/commands/parameters"
	"github.com/paulvollmer/solidcraft-go/commands/sketch"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/expr"
)

// Command represents a single engine step.
type Command struct {
	Command string         `json:"command"`
	Params  map[string]any `json:"params"`
}

// Script is the root JSON payload accepted by solidcraft-cli run.
type Script struct {
	Commands []Command `json:"commands"`
}

// Design builds a sequence of SolidCraft commands.
type Design struct {
	commands []Command
}

// NewDesign initializes a new SolidCraft design builder.
func NewDesign() *Design {
	return &Design{}
}

// Commands returns a copy of the queued engine steps.
func (d *Design) Commands() []Command {
	return append([]Command(nil), d.commands...)
}

// add appends a raw command and its parameters.
func (d *Design) add(cmd string, params map[string]any) *Design {
	if params == nil {
		params = map[string]any{}
	}
	d.commands = append(d.commands, Command{
		Command: cmd,
		Params:  params,
	})
	return d
}

// addStruct appends a command whose parameters are a generated struct.
// Encoding uses the struct's json tags. A nil Expr is omitted.
// A value that implements expr.Expr contributes Wire instead of its struct fields,
// so a *parameters.Add stored in an expression field is sent as its name.
func (d *Design) addStruct(cmd string, params any) *Design {
	if params == nil {
		return d.add(cmd, nil)
	}

	encoded, err := encodeParams(params)
	if err != nil {
		panic(fmt.Errorf("solidcraft: marshal %s params: %w", cmd, err))
	}
	if encoded == nil {
		return d.add(cmd, nil)
	}
	m, ok := encoded.(map[string]any)
	if !ok {
		panic(fmt.Errorf("solidcraft: %s params must encode as a JSON object: got %T", cmd, encoded))
	}
	return d.add(cmd, m)
}

// AddParam defines a parametric variable (e.g., "width", "50 mm").
func (d *Design) AddParam(p parameters.Add) *Design {
	return d.ParametersAdd(p)
}

func (d *Design) AddParams(p ...parameters.Add) *Design {
	for _, param := range p {
		d.ParametersAdd(param)
	}
	return d
}

// CreateSketch opens a sketch on a named plane, a face, or an explicit plane.
func (d *Design) CreateSketch(plane expr.Plane) *Design {
	return d.SketchCreate(sketch.Create{Plane: plane})
}

// RectTwoPoint draws a 2-point rectangle on the active sketch.
// Coordinates are millimetres or expressions. A *parameters.Add contributes its name.
func (d *Design) RectTwoPoint(x0, y0, x1, y1 expr.Expr) *Design {
	return d.SketchRectangleTwoPoint(sketch.RectangleTwoPoint{
		P0: expr.Pt2(x0, y0),
		P1: expr.Pt2(x1, y1),
	})
}

// CircleCenter draws a circle by center and diameter.
func (d *Design) CircleCenter(cx, cy, diameter expr.Expr) *Design {
	return d.SketchCircleCenter(sketch.CircleCenter{
		Center:   expr.Pt2(cx, cy),
		Diameter: diameter,
	})
}

// FinishSketch closes the active sketch.
func (d *Design) FinishSketch() *Design {
	return d.SketchFinish(sketch.Finish{})
}

// Extrude extrudes the active or last sketch profile.
// bodyName is the new body's name. An empty name lets the engine number it.
// operation's zero value leaves the engine default, which is new.
func (d *Design) Extrude(distance expr.Expr, operation solid.ExtrudeOperation, bodyName string) *Design {
	return d.SolidExtrude(solid.Extrude{
		Distance:  distance,
		Operation: operation,
		BodyName:  bodyName,
	})
}

// Fillet rounds edges identified by a point on each edge.
// Each coordinate is a number of millimetres. The engine rejects an expression in an edge point.
func (d *Design) Fillet(radius expr.Expr, edgePoints ...expr.Point3) *Design {
	edges := make([]expr.Edge, len(edgePoints))
	for i, point := range edgePoints {
		edges[i] = point
	}
	return d.SolidFillet(solid.Fillet{
		Radius: radius,
		Edges:  edges,
	})
}

// JSON serializes the command script.
func (d *Design) JSON() ([]byte, error) {
	return json.MarshalIndent(Script{Commands: d.commands}, "", "  ")
}

// Build executes the script headlessly via solidcraft-cli and writes outPath (.step, .stl, .sc, .3mf).
func Build(d *Design, outPath string) error {
	cliBin := "solidcraft-cli"

	data, err := d.JSON()
	if err != nil {
		return fmt.Errorf("marshal script: %w", err)
	}

	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("sc_%d.json", os.Getpid()))
	if err := os.WriteFile(tmpFile, data, 0600); err != nil {
		return fmt.Errorf("write temp script: %w", err)
	}
	defer os.Remove(tmpFile)

	flag := "--out"
	if filepath.Ext(outPath) == ".sc" {
		flag = "--save"
	}

	cmd := exec.Command(cliBin, "run", tmpFile, flag, outPath, "--param-check", "strict")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("solidcraft-cli failed: %w\n%s", err, stderr.String())
	}
	return nil
}

// MustBuild is like Build but panics if the CLI run fails.
func MustBuild(d *Design, outPath string) {
	err := Build(d, outPath)
	if err != nil {
		panic(err)
	}
}

func (d *Design) SendLive(addr, token string) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	req := map[string]any{
		"id":     1,
		"method": "engine.batch",
		"token":  token,
		"params": map[string]any{
			"commands":    d.commands,
			"param_check": "strict",
		},
	}
	payload, _ := json.Marshal(req)
	payload = append(payload, '\n')
	if _, err := conn.Write(payload); err != nil {
		return err
	}
	// Read single JSON-line reply...
	return nil
}
