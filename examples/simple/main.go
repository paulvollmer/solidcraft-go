package main

import (
	"log"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go/commands/document"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"
)

func main() {
	plateWidth := sc.NewParameter("plate_w", "80 mm", "test", false)
	plateHeight := sc.NewParameter("plate_h", "50 mm", "test", false)
	thickness := sc.NewParameter("thickness", "6 mm", "test", false)

	part := design.NewDesign().
		DocumentMetadataSet(document.MetadataSet{
			Values: map[string]any{
				"author":      "Gopher",
				"revision":    "v0.1.0",
				"description": "Mounting plate",
			},
		}).
		AddParam(*plateWidth).
		AddParam(*plateHeight).
		AddParam(*thickness).
		CreateSketch(sc.PlaneXY).
		RectTwoPoint(sc.MM(0), sc.MM(0), plateWidth, plateHeight).
		CircleCenter(sc.MM(10), sc.MM(10), sc.MM(6.6)).
		CircleCenter(sc.Formula("plate_w - 10 mm"), sc.MM(10), sc.MM(6.6)).
		CircleCenter(sc.Formula("plate_w - 10 mm"), sc.Formula("plate_h - 10 mm"), sc.MM(6.6)).
		CircleCenter(sc.MM(10), sc.Formula("plate_h - 10 mm"), sc.MM(6.6)).
		FinishSketch().
		Extrude(thickness, solid.ExtrudeOperationNew, "").
		// Edge picks are millimetre numbers. solid.fillet rejects an expression here.
		Fillet(sc.MM(3),
			sc.Pt3MM(0, 0, 3),
			sc.Pt3MM(80, 0, 3),
			sc.Pt3MM(80, 50, 3),
			sc.Pt3MM(0, 50, 3),
		)

	if err := design.Build(part, "mounting_plate.step"); err != nil {
		log.Fatal(err)
	}

	if err := design.Build(part, "mounting_plate.sc"); err != nil {
		log.Fatal(err)
	}
}
