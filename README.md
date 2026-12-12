# solidcraft-go

> [!WARNING]
> This library is in an early stage and under active development. The API is not stable, and breaking changes may happen in the near future.

Go bindings for SolidCraft, a parametric 3D CAD application. This module queues engine commands, writes them as a script, and runs them with `solidcraft-cli`, or sends them to a running SolidCraft window.

Units in expressions are millimetres and degrees. Z is up.

## Requirements

- Go 1.27.3 or newer (`go.mod`)
- `solidcraft-cli` on `PATH` to build a design or regenerate bindings

## Install

```bash
go get github.com/paulvollmer/solidcraft-go
```

## Quick start

`design.Design` queues commands. `Build` runs `solidcraft-cli run` with `--param-check strict`. A `.sc` path is passed with `--save`. Other extensions, including `.step`, `.stl`, and `.3mf`, use `--out`.

```go
package main

import (
	"log"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go/design"
)

func main() {
	plate := design.NewDesign().
		AddParam(*sc.NewParameter("plate_w", "80 mm", "", false)).
		AddParam(*sc.NewParameter("plate_h", "50 mm", "", false)).
		AddParam(*sc.NewParameter("thickness", "6 mm", "", false)).
		CreateSketch("XY").
		RectTwoPoint(0, 0, 80, 50).
		CircleCenter(10, 10, sc.MM(6.6)).
		CircleCenter(70, 10, sc.MM(6.6)).
		CircleCenter(70, 40, sc.MM(6.6)).
		CircleCenter(10, 40, sc.MM(6.6)).
		FinishSketch().
		Extrude("thickness", "new")

	if err := plate.Build("mounting_plate.step"); err != nil {
		log.Fatal(err)
	}
	if err := plate.Build("mounting_plate.sc"); err != nil {
		log.Fatal(err)
	}
}
```

The same program is in `examples/simple`. A parametric DIN 125 washer (typed command structs, named body, Steel) is in `examples/DIN-125`.

```bash
go run ./examples/simple
go run ./examples/DIN-125
```

## Packages

| Package | Role |
| --- | --- |
| `github.com/paulvollmer/solidcraft-go` | Expression helpers, `NewParameter`, and the live control session |
| `github.com/paulvollmer/solidcraft-go/design` | `Design` builder and one method per engine command |
| `github.com/paulvollmer/solidcraft-go/commands/<group>` | Input structs for that command group |

A command id splits on the first dot. `solid.extrude` becomes `design.Design.SolidExtrude` and `commands/solid.Extrude`. `ui.*` and `view.*` are not generated. A Go keyword group gets a trailing underscore (`select.*` is package `select_`).

Generated methods take the matching struct, or no arguments when the command has no inputs. A command with no schema takes `map[string]any`. `AddStruct` JSON-encodes the struct, so `omitempty` fields stay out of the script, and panics if encoding fails.

`design.Design` also has a few shorthand methods used by `examples/simple`: `AddParam`, `CreateSketch`, `RectTwoPoint`, `CircleCenter`, `FinishSketch`, `Extrude`, and `Fillet`. Prefer the generated methods when you need the full parameter set.

```go
part := design.NewDesign().
	SketchCreate(sketch.Create{Name: "profile", Plane: "XY"}).
	SketchCircleCenter(sketch.CircleCenter{
		Center:   sc.Pt2MM(0, 0),
		Diameter: sc.Param("d2"),
	}).
	SketchFinish(sketch.Finish{}).
	SolidExtrude(solid.Extrude{
		Distance:  sc.Param("h"),
		Operation: solid.ExtrudeOperationNew,
		BodyName:  "washer",
	})
```

`JSON` returns the script. `Commands` returns a copy of the queue. Set `CLIBin` to point `Build` at a `solidcraft-cli` that is not on `PATH`.

## Expressions and parameters

Lengths and angles that the schema types as a number or a string are `any` on generated structs. `Expr` is for values you build in Go and pass into those fields.

| Helper | Value |
| --- | --- |
| `MM(20)` | `20` (millimetres) |
| `CM(2.5)`, `M(0.5)`, `In(1.25)` | `"2.5 cm"`, `"0.5 m"`, `"1.25 in"` |
| `Deg(45)`, `Rad(1)` | `"45 deg"`, `"1 rad"` |
| `Param("plate_w")` | `"plate_w"` |
| `Formula("plate_w / 2 - 5 mm")` | that expression string |
| `Pt2`, `Pt2MM` | 2D sketch points |

`NewParameter(name, expression, comment, favorite)` returns `*parameters.Add`. Pass it to `AddParam` or `ParametersAdd`.

## Live session

`ConnectLive` dials `127.0.0.1:27878` and reads the control token from the SolidCraft token directory, or from `SOLIDCRAFT_CONTROL_TOKEN`. `ConnectLivePort` uses another local port.

```go
session, err := sc.ConnectLive()
if err != nil {
	log.Fatal(err)
}
defer session.Close()

if _, err := session.PushDesign(part, true); err != nil {
	log.Fatal(err)
}
```

`PushDesign` sends the queued commands with `engine.batch`. `resetFirst` prepends `document.new`. `Exec` and `ExecStruct` run one command. `Call` sends any control method.

## Regenerating bindings

`cmd/gen` reads the JSON array from `solidcraft-cli commands --schemas`. It does not call the CLI itself. `commands.json` is gitignored.

```bash
make gen
# or
go generate
```

`go generate` writes `commands.json`, then runs:

```bash
go run ./cmd/gen -schemas commands.json -module github.com/paulvollmer/solidcraft-go
```

Flags:

| Flag | Default | Meaning |
| --- | --- | --- |
| `-schemas` | `commands.json` | Schema dump |
| `-module` | `github.com/paulvollmer/solidcraft-go` | Module path used in generated imports |
| `-commands-dir` | `commands` | Param packages, relative to the module root |
| `-methods-dir` | `design` | `design_<group>.gen.go` files |
| `-prefix` | empty | Emit only command ids with this prefix |

A full run (no `-prefix`) deletes stale `types.gen.go` and `design_*.gen.go` files. Files are marked `Code generated by cmd/gen; DO NOT EDIT.`

Enum fields become a named string or int type plus constants (`solid.ExtrudeOperationNew` is `"new"`). Optional integer enums, and optional string enums that include `""`, are pointers. Nested enums and unions stay `any`.

## License

MIT or Apache-2.0, at your option. The same pair covers SolidCraft. See [LICENSE-MIT](LICENSE-MIT) and [LICENSE-APACHE](LICENSE-APACHE).
