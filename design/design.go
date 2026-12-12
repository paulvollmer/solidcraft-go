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

// Add appends a raw command and its parameters.
func (d *Design) Add(cmd string, params map[string]any) *Design {
	if params == nil {
		params = map[string]any{}
	}
	d.commands = append(d.commands, Command{
		Command: cmd,
		Params:  params,
	})
	return d
}

// AddStruct appends a command whose parameters are a generated struct.
// Encoding uses the struct's json tags. A nil Expr is omitted.
// A value that implements expr.Expr contributes Wire instead of its struct fields,
// so a *parameters.Add stored in an expression field is sent as its name.
func (d *Design) AddStruct(cmd string, params any) *Design {
	if params == nil {
		return d.Add(cmd, nil)
	}

	encoded, err := encodeParams(params)
	if err != nil {
		panic(fmt.Errorf("solidcraft: marshal %s params: %w", cmd, err))
	}
	if encoded == nil {
		return d.Add(cmd, nil)
	}
	m, ok := encoded.(map[string]any)
	if !ok {
		panic(fmt.Errorf("solidcraft: %s params must encode as a JSON object: got %T", cmd, encoded))
	}
	return d.Add(cmd, m)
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

// CreateSketch opens a new sketch on XY, XZ, or YZ (or a custom plane map).
func (d *Design) CreateSketch(plane any) *Design {
	return d.Add("sketch.create", map[string]any{"plane": plane})
}

// RectTwoPoint draws a 2-point rectangle on the active sketch.
func (d *Design) RectTwoPoint(x0, y0, x1, y1 float64) *Design {
	return d.Add("sketch.rectangle.two_point", map[string]any{
		"p0": [2]float64{x0, y0},
		"p1": [2]float64{x1, y1},
	})
}

// CircleCenter draws a circle by center and diameter (number or expression string).
func (d *Design) CircleCenter(cx, cy float64, diameter any) *Design {
	return d.Add("sketch.circle.center", map[string]any{
		"center":   [2]float64{cx, cy},
		"diameter": diameter,
	})
}

// FinishSketch closes the active sketch.
func (d *Design) FinishSketch() *Design {
	return d.Add("sketch.finish", nil)
}

// Extrude extrudes the active/last sketch profile.
// distance can be float64 (mm) or string expression (e.g., "thickness" or "20 mm").
func (d *Design) Extrude(distance any, operation string) *Design {
	params := map[string]any{"distance": distance}
	if operation != "" {
		params["operation"] = operation
	}

	return d.Add("solid.extrude", params)
}

// Fillet rounds edges identified by world-space points along each edge.
func (d *Design) Fillet(radius any, edgePoints ...[3]float64) *Design {
	return d.Add("solid.fillet", map[string]any{
		"edges":  edgePoints,
		"radius": radius,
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
