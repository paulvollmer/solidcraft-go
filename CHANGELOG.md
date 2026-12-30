# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

`SolidCraftVersion` in `version.go` is the `solidcraft-cli` release the bindings were generated from. It is not a version of this module. The module version is the git tag.

## [Unreleased]

## [0.2.1] - 2026-12-31

Generated from `solidcraft-cli` 0.78.0.

### Fixed

- Command encoding treats a struct as empty when every field it would send is empty. An unset `attachment` is left out of `sketch.create` instead of being sent as `{}`. A point at `Pt3MM(0, 0, 0)` is still sent.
- `examples/simple` picks fillet edges with millimetre coordinates. `solid.fillet` rejects an expression in an edge point. `Design.Fillet` documents that.

## [0.2.0] - 2026-12-30

Generated from `solidcraft-cli` 0.78.0.

### Added

- Generated bindings for `solidcraft-cli` 0.78.0. `SolidCraftVersion` is `0.78.0`.
- Commands new in that generation: `annotation.check.audit`, `annotation.graphics.read`, `annotation.zone`, `annotation.zone.check`, and `annotation.zone.save_check`; `appearance.identification_color`; `assembly.clash_review.list`, `assembly.clash_review.save_check`, and `assembly.clash_review.set`; `body.visual_style`; `browser.toggle_bodies`; `canvas.check_dimensions`; `design_notes.add`, `design_notes.delete`, and `design_notes.update`; `drawing.auto_center_mark.defaults`, `drawing.auto_center_mark.hide`, `drawing.center_line.between`, `drawing.center_mark.align`, `drawing.center_style.set`, `drawing.manual_weld.add`, `drawing.manual_weld.edit`, `drawing.manual_weld.inspect`, `drawing.manual_weld.remove`, and `drawing.sketch.line_weight`; `file.export_parts`; `form.prototype.cage_check`, `form.prototype.edit_curve`, `form.prototype.interpolate`, and `form.revolve`; `frame.profile_file.inspect`; `inspect.check_body`, `inspect.section.measure`, `inspect.undercuts`, and `inspect.value_at`; `material.contact`; `measurement.add`, `measurement.delete`, `measurement.edit`, and `measurement.list`; `occurrence.rename`; `sketch.line.segment_kind`, `sketch.snap.next`, and `sketch.snap.previous`; `surface.convert_to_nurbs` and `surface.inset`; `tab.view.preview_selection`.

### Changed

- `Design.ComponentLinks` takes `component.Links`. The zero value still lists every linked component. Set `Component` to look up the design file of one component.
- `annotation.Choices.Pick` is `ModelPickKind`. The constants are `ModelPickKindSurface` and `ModelPickKindSize`.
- `body.Mass.Include` is `*bool`, so `false` is sent. Omit it when only `Mass` is set.
- `drawing` dimension edit `TargetsSet.Add` is `[]DrawingDimensionSetPoint`.
- `sketch.ConstraintSymmetry.Line` is `ParallelOperand`.
- `solid.Mirror.Features`, `solid.PatternCircular.Features`, `solid.PatternPath.Features`, and `solid.PatternRectangular.Features` are `NameOrIdList`.
- `component.Properties.About` and `occurrence.Properties.About` are `InertiaAboutParam`.
- `surface.Thicken.Thickness` is `any`.

## [0.1.0] - 2026-12-30

Generated from `solidcraft-cli` 0.72.0.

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
- Generated bindings for `solidcraft-cli` 0.72.0. Earlier passes used 0.68.0, 0.67.1, 0.66.0, and 0.63.0.
- Commands new in that generation: `body.mass`; `browser.expand_visible`, `browser.show_all`, and `browser.swap_visibility`; `design_notes.clear`, `design_notes.list`, and `design_notes.record`; `drawing.dimension.attach`, `drawing.dimension.snaps`, `drawing.dimension.spacing.set`, and `drawing.parts_list.renumber`; `form.edit_face`, `form.edit_face_move`, `form.extrude`, `form.prototype.make_circular`, and `form.prototype.pull`; `inspect.distance_to_body` and `inspect.terminals`; `library.entry.favorite`, `library.entry.picks`, `library.entry.status`, and `library.entry.update`; `sketch.helix`; `solid.convert_blend` and `solid.solid_sweep`; `surface.edit_face`, `surface.from_net`, and the T-spline commands (`surface.tspline`, attach, band, continue, detach, edge order, fill, join, mark, merge, move points, net, replace, split, weight, and weight range); `timeline.use_rebuilt`; `weld.copy`, `weld.sequence`, `weld.standard`, `weld.suppress`, `weld.symbol.delete`, `weld.symbol.look`, `weld.symbol.visibility`, and `weld.to_bodies`.
- Dual license: MIT or Apache-2.0.
- GitHub Actions that run the tests, build the examples, and fail when `make gen` leaves the tree dirty.

### Changed

- `Design.EditCheckpoint` takes `edit.Checkpoint`. The zero value is a user checkpoint, as the old call with no arguments was. Set `Internal` for a temporary checkpoint that does not use one of the 16 user slots.
- `joint.FindLimits.Against` and `joint.Sweep.Against` are `Against` instead of `[]expr.Ref`. `motion.Interference.Against` is `*Against` instead of `*PartList`.
- `material.Edit.Opacity` is `*Opacity`. `solid.Revolve.Direction` and `surface.Revolve.Direction` are `*RevolveDirection`. `weld.Delete.ID` is `*uint64`.
- `file.ExportStep.Structure` is `StepStructureParam`.

[Unreleased]: https://github.com/paulvollmer/solidcraft-go/compare/v0.2.1...HEAD
[0.2.1]: https://github.com/paulvollmer/solidcraft-go/releases/tag/v0.2.1
[0.2.0]: https://github.com/paulvollmer/solidcraft-go/releases/tag/v0.2.0
[0.1.0]: https://github.com/paulvollmer/solidcraft-go/releases/tag/v0.1.0
