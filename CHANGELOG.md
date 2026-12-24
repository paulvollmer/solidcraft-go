# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

`SolidCraftVersion` in `version.go` is the `solidcraft-cli` release the bindings were generated from. It is not a version of this module. This module has no release tag yet.

## [Unreleased]

### Added

- Go bindings that queue SolidCraft engine commands, write them as a script, and run them with `solidcraft-cli`, or send them to a running SolidCraft window.
- `design.Design` with one method per generated engine command. Shorthand methods cover the common sketch flow: `AddParam`, `AddParams`, `CreateSketch`, `RectTwoPoint`, `CircleCenter`, `FinishSketch`, `Extrude`, and `Fillet`.
- `design.Build` runs `solidcraft-cli run` with `--param-check strict`. A `.sc` path uses `--save`. Other extensions, including `.step`, `.stl`, and `.3mf`, use `--out`. `design.MustBuild` panics when that run fails.
- `Render` writes a PNG with `solidcraft-cli render`. `MustRender` panics when that run fails.
- Command input structs under `commands/<group>`, one file per command, plus `shared.gen.go` for types used by more than one command in that package. Each command struct has `GetID` and `GetLabel`.
- `cmd/gen` reads `solidcraft-cli commands --schemas`. `make gen` and `go generate` refresh `SolidCraftVersion`, write `commands.json`, and regenerate the bindings. `ui.*`, `view.*`, and commands marked `planned` are skipped. A full run deletes stale `*.gen.go` files.
- Expression helpers `MM`, `CM`, `M`, `In`, `Deg`, `Rad`, `Param`, `Formula`, `Pt2`, `Pt2MM`, `Point2inMM`, `Pt3`, `Pt3MM`, `Names`, `Name`, `Num`, `SnapID`, `SnapRef`, `CornerSnap`, `EdgeIndex`, and `FaceName`. Sketch planes are `PlaneXY`, `PlaneXZ`, and `PlaneYZ`.
- `expr.Expr` and `expr.Ref` implement `String`. Length and angle fields on generated structs use `expr.Expr`. Repeated schema shapes use shared `expr` types instead of `any`.
- `NewParameter`. A `*parameters.Add` implements `Expr` and is sent as the parameter name.
- Hand-written `solid.Hole` and `solid.Loft` until the CLI publishes schemas for those commands.
- A live control session: `ConnectLive`, `ConnectLivePort`, `PushDesign`, `Exec`, `ExecStruct`, and `Call`. The default address is `127.0.0.1:27878`. The token comes from the SolidCraft token directory or `SOLIDCRAFT_CONTROL_TOKEN`.
- Examples: `examples/simple`, `examples/DIN-125`, `examples/nema17`, `examples/gt2-20t`, and `examples/nema17-gt2`. The GT2 pulley example uses `github.com/paulvollmer/solidcraft-go-materials`.
- Generated bindings for `solidcraft-cli` 0.68.0. Earlier passes on `main` used 0.63.0, 0.66.0, and 0.67.1.
- Dual license: MIT or Apache-2.0.
- GitHub Actions that run the tests, build the examples, and fail when `make gen` leaves the tree dirty.

[Unreleased]: https://github.com/paulvollmer/solidcraft-go/commits/main
