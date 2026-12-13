// NEMA 17 hybrid stepper envelope.
//
// The mounting face lies on XY at Z = 0. The body extends in -Z and the shaft
// in +Z. The shaft flat is on +X, from the top of the pilot to past the shaft tip.
//
// Defaults follow the usual 42.3 mm drawing: face 42.3 mm, pilot Ø22 × 2 mm,
// shaft Ø5 × 24 mm from the face, flat 0.5 mm deep so the shaft is 4.5 mm
// across the flat, four M3 holes on a 31 mm square, 4.5 mm deep. body_length
// is the stack behind the face: 34, 40 and 48 mm are common.
//
// The solid is the outside envelope. Mounting holes are plain M3 tap-drill
// bores, not threads, and the mass is not a datasheet motor mass.
package main

import (
	"log"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go/commands/document"
	"github.com/paulvollmer/solidcraft-go/commands/material"
	"github.com/paulvollmer/solidcraft-go/commands/parameters"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"
)

func main() {
	motor := Motor()

	err := design.Build(motor, "NEMA17.sc")
	if err != nil {
		log.Fatal(err)
	}
}

// Motor builds one NEMA 17 body: square stack, pilot, D-shaft and four mounting holes.
func Motor() *design.Design {
	body := sc.NewParameter("body", "42.3 mm", "NEMA 17 face, square", true)
	bodyLength := sc.NewParameter("body_length", "48 mm", "Stack length behind the mounting face", true)
	bossD := sc.NewParameter("boss_d", "22 mm", "Pilot diameter", true)
	bossH := sc.NewParameter("boss_h", "2 mm", "Pilot height", true)
	shaftD := sc.NewParameter("shaft_d", "5 mm", "Shaft diameter", true)
	shaftLen := sc.NewParameter("shaft_len", "24 mm", "Shaft length from the mounting face", true)
	flatDepth := sc.NewParameter("flat_depth", "0.5 mm", "Shaft flat depth; across-flats is shaft_d - flat_depth", true)
	holePitch := sc.NewParameter("hole_pitch", "31 mm", "Mounting-hole spacing, square", true)
	holeD := sc.NewParameter("hole_d", "2.5 mm", "M3 tap-drill diameter", true)
	holeDepth := sc.NewParameter("hole_depth", "4.5 mm", "M3 minimum full-thread depth", true)

	const bodyName = "NEMA17"

	return design.NewDesign().
		DocumentMetadataSet(document.MetadataSet{
			Values: map[string]any{
				"author":      "Paul",
				"revision":    "v0.1.0",
				"description": "NEMA 17 stepper motor",
			},
		}).
		AddParams(*body, *bodyLength, *bossD, *bossH, *shaftD, *shaftLen, *flatDepth, *holePitch, *holeD, *holeDepth).
		SolidBox(solid.Box{
			Name:      "body",
			BodyName:  bodyName,
			Center:    sc.Pt3(sc.MM(0), sc.MM(0), sc.Formula("-body_length / 2")),
			Length:    body,
			Width:     body,
			Height:    bodyLength,
			Operation: solid.OperationNew,
		}).
		SolidCylinder(solid.Cylinder{
			Name:      "boss",
			Base:      sc.Pt3MM(0, 0, 0),
			Diameter:  bossD,
			Height:    bossH,
			Operation: solid.OperationJoin,
		}).
		SolidCylinder(solid.Cylinder{
			Name:      "shaft",
			Base:      sc.Pt3MM(0, 0, 0),
			Diameter:  shaftD,
			Height:    shaftLen,
			Operation: solid.OperationJoin,
		}).
		SolidBox(solid.Box{
			Name: "shaft_flat",
			// The box starts on the flat plane and runs past the shaft so the cut opens the tip.
			Corner: sc.Pt3(
				sc.Formula("shaft_d / 2 - flat_depth"),
				sc.Formula("-(shaft_d / 2 + 0.5 mm)"),
				sc.Formula("boss_h"),
			),
			Length:    sc.Formula("flat_depth + 1 mm"),
			Width:     sc.Formula("shaft_d + 1 mm"),
			Height:    sc.Formula("shaft_len - boss_h + 0.2 mm"),
			Operation: solid.OperationCut,
		}).
		SolidCylinder(mountingHole("hole_pp", "hole_pitch / 2", "hole_pitch / 2", holeD, holeDepth)).
		SolidCylinder(mountingHole("hole_np", "-hole_pitch / 2", "hole_pitch / 2", holeD, holeDepth)).
		SolidCylinder(mountingHole("hole_nn", "-hole_pitch / 2", "-hole_pitch / 2", holeD, holeDepth)).
		SolidCylinder(mountingHole("hole_pn", "hole_pitch / 2", "-hole_pitch / 2", holeD, holeDepth)).
		MaterialAssign(material.Assign{
			Bodies:   sc.Names(bodyName),
			Material: "Steel",
		})
}

// mountingHole is a blind bore opening on the mounting face at Z = 0.
func mountingHole(name, x, y string, diameter, depth *parameters.Add) solid.Cylinder {
	return solid.Cylinder{
		Name: name,
		// Start below the face and rise to it, so the bore opens on the mounting face.
		Base:      sc.Pt3(sc.Formula(x), sc.Formula(y), sc.Formula("-hole_depth")),
		Diameter:  diameter,
		Height:    depth,
		Operation: solid.OperationCut,
	}
}
