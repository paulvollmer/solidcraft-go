# solidcraft-go

[![Go Reference](https://pkg.go.dev/badge/github.com/paulvollmer/solidcraft-go.svg)](https://pkg.go.dev/github.com/paulvollmer/solidcraft-go) [![CI](https://github.com/paulvollmer/solidcraft-go/actions/workflows/ci.yml/badge.svg)](https://github.com/paulvollmer/solidcraft-go/actions/workflows/ci.yml)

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
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"
)

func main() {
	width := sc.NewParameter("plate_w", "80 mm", "", false)
	height := sc.NewParameter("plate_h", "50 mm", "", false)
	thickness := sc.NewParameter("thickness", "6 mm", "", false)

	plate := design.NewDesign().
		AddParam(*width).
		AddParam(*height).
		AddParam(*thickness).
		CreateSketch(sc.PlaneXY).
		RectTwoPoint(sc.MM(0), sc.MM(0), width, height).
		CircleCenter(sc.MM(10), sc.MM(10), sc.MM(6.6)).
		CircleCenter(sc.Formula("plate_w - 10 mm"), sc.MM(10), sc.MM(6.6)).
		CircleCenter(sc.Formula("plate_w - 10 mm"), sc.Formula("plate_h - 10 mm"), sc.MM(6.6)).
		CircleCenter(sc.MM(10), sc.Formula("plate_h - 10 mm"), sc.MM(6.6)).
		FinishSketch().
		Extrude(thickness, solid.ExtrudeOperationNew, "")

	if err := design.Build(plate, "mounting_plate.step"); err != nil {
		log.Fatal(err)
	}
	if err := design.Build(plate, "mounting_plate.sc"); err != nil {
		log.Fatal(err)
	}
}
```

The same program is in `examples/simple`. A parametric DIN 125 washer (typed command structs, named body, Steel) is in `examples/DIN-125`. A NEMA 17 stepper envelope is in `examples/nema17`. A GT2 20-tooth pulley with a 5 mm bore and two set screws is in `examples/gt2-20t`. `examples/nema17-gt2` links those two designs and seats the pulley on the shaft with an assembly insert.

```bash
go run ./examples/simple
go run ./examples/DIN-125
go run ./examples/nema17
go run ./examples/gt2-20t
go run ./examples/nema17-gt2
```

## Packages

| Package | Role |
| --- | --- |
| `github.com/paulvollmer/solidcraft-go` | Expression helpers, `NewParameter`, `Render`, and the live control session |
| `github.com/paulvollmer/solidcraft-go/design` | `Design` builder and one method per engine command |
| `github.com/paulvollmer/solidcraft-go/commands/<group>` | Input structs for that command group |

A command id splits on the first dot. `solid.extrude` becomes `design.Design.SolidExtrude` and `commands/solid.Extrude`. `ui.*`, `view.*`, and commands marked `planned` are not generated. A Go keyword group gets a trailing underscore (`select.*` is package `select_`).

Generated methods take the matching struct, or no arguments when the command has no inputs. A command with no input schema takes `map[string]any`, and its doc comment keeps the registry's parameter notes. `solid.hole` and `solid.loft` are typed by hand in `commands/solid` until the CLI publishes schemas for them. `AddStruct` JSON-encodes the struct, so `omitempty` fields stay out of the script, and panics if encoding fails.

`design.Design` also has shorthand methods used by `examples/simple`: `AddParam`, `CreateSketch`, `RectTwoPoint`, `CircleCenter`, `FinishSketch`, `Extrude`, and `Fillet`. They call the generated methods. Prefer the generated methods when you need the full parameter set.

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

`JSON` returns the script. `Commands` returns a copy of the queue.

`Render` writes a PNG of a design with `solidcraft-cli render`. The path must end in `.png`, and an existing file is replaced. A nil `RenderOptions` uses the CLI default size, 1024 by 768.

```go
err := sc.Render(plate, "mounting_plate.png", &sc.RenderOptions{
	Width:  960,
	Height: 600,
})
```

## Expressions and parameters

Lengths and angles that the schema types as a number or a string are `expr.Expr` on generated structs.

| Helper | Value |
| --- | --- |
| `MM(20)` | `20` (millimetres) |
| `CM(2.5)`, `M(0.5)`, `In(1.25)` | `"2.5 cm"`, `"0.5 m"`, `"1.25 in"` |
| `Deg(45)`, `Rad(1)` | `"45 deg"`, `"1 rad"` |
| `Param("plate_w")` | `"plate_w"` |
| `Formula("plate_w / 2 - 5 mm")` | that expression string |
| `Pt2`, `Pt2MM`, `Point2inMM` | 2D sketch points |
| `Pt3`, `Pt3MM` | 3D points and directions, `[x, y, z]` |
| `Names("washer")`, `Names("a", "b")` | one name as a string, or a list of names |
| `Name("profile")`, `Num(4)` | a feature's name or numeric id |
| `PlaneXY`, `PlaneXZ`, `PlaneYZ` | sketch planes |

A `*parameters.Add` implements `Expr`, so a parameter pointer can be passed as a length, angle, or point coordinate. `Wire` sends the parameter's name. The `Add` value does not implement `Expr`, so `AddParam` still sends the whole parameter object.

`NewParameter(name, expression, comment, favorite)` returns `*parameters.Add`. Pass the value to `AddParam` or `ParametersAdd`.

Repeated schema definitions use these types instead of `any`: `expr.Point2`, `expr.Point3`, `expr.StringList`, `expr.Ref`, `expr.Snap`, `expr.Corner`, `expr.Plane`, `expr.Edge`, and `expr.Face`. A point id is `SnapID` or `SnapRef`. A rectangle snap is `CornerSnap`. An edge index is `EdgeIndex`. A face name is `FaceName`.

Optional strings and maps stay plain values with `omitempty`. A field is a pointer when its description says null is a value of its own, when an optional bool defaults to true or null (so `false` is sent), or when an optional integer must be able to send `0`. Required integers are `int`, or `uint64` when the schema format is an unsigned integer. Output schemas are not generated.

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

Each command's param types go in `commands/<group>/<command>.gen.go`. A helper type used by more than one command in that package goes in `shared.gen.go`. A full run (no `-prefix`) deletes stale `*.gen.go` files in those packages and stale `design_*.gen.go` files. Files are marked `Code generated by cmd/gen; DO NOT EDIT.`

Enum fields become a named string or int type plus constants (`solid.ExtrudeOperationNew` is `"new"`). Optional integer enums, and optional string enums that include `""`, are pointers. Nested enums and unions that are not one of the shared `expr` types stay `any`.

## Releases

The module version is the git tag `v0.Y.Z`. `SolidCraftVersion` in `version.go` is the `solidcraft-cli` release the bindings were generated from. A tagged release is generated from one CLI release, and that CLI is the one the tag promises to run.

The API is still `v0`. A new `SolidCraftVersion`, or any change that breaks existing callers, is a minor bump (`v0.Y.0`). A fix that keeps the same `SolidCraftVersion` and still compiles existing callers is a patch (`v0.Y.Z`). The first tag is `v0.1.0`.

Tag a commit when you want `go get` to see it.

1. Run `make gen` against the CLI this release will support. Commit the result, including the new `SolidCraftVersion`.
2. Move `[Unreleased]` in `CHANGELOG.md` into `[0.Y.Z] - YYYY-MM-DD`. Name the CLI pin in that section. Point `[Unreleased]` at `https://github.com/paulvollmer/solidcraft-go/compare/v0.Y.Z...HEAD`.
3. Tag `v0.Y.Z` on that commit and push the tag.

## License

MIT or Apache-2.0, at your option. The same pair covers SolidCraft. See [LICENSE-MIT](LICENSE-MIT) and [LICENSE-APACHE](LICENSE-APACHE).
