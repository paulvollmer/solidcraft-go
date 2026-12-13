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
	mid := sc.Formula("thickness / 2")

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
		Fillet(sc.MM(3),
			sc.Pt3(sc.MM(0), sc.MM(0), mid),
			sc.Pt3(plateWidth, sc.MM(0), mid),
			sc.Pt3(plateWidth, plateHeight, mid),
			sc.Pt3(sc.MM(0), plateHeight, mid),
		)

	if err := design.Build(part, "mounting_plate.step"); err != nil {
		log.Fatal(err)
	}

	if err := design.Build(part, "mounting_plate.sc"); err != nil {
		log.Fatal(err)
	}
}
