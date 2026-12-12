package main

import (
	"log"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go/commands/document"
	"github.com/paulvollmer/solidcraft-go/design"
)

func main() {
	plateWidth := sc.NewParameter("plate_w", "80 mm", "test", false)
	plateHeight := sc.NewParameter("plate_h", "50 mm", "test", false)
	thickness := sc.NewParameter("thickness", "6 mm", "test", false)

	part := design.NewDesign().
		DocumentMetadataSet(document.MetadataSet{
			Key:   "author",
			Value: "Gopher",
		}).
		AddParam(*plateWidth).
		AddParam(*plateHeight).
		AddParam(*thickness).
		CreateSketch("XY").
		RectTwoPoint(0, 0, 80, 50).
		CircleCenter(10, 10, sc.MM(6.6)).
		CircleCenter(70, 10, sc.MM(6.6)).
		CircleCenter(70, 40, sc.MM(6.6)).
		CircleCenter(10, 40, sc.MM(6.6)).
		FinishSketch().
		Extrude("thickness", "new").
		Fillet(sc.MM(3),
			[3]float64{0, 0, 3},
			[3]float64{80, 0, 3},
			[3]float64{80, 50, 3},
			[3]float64{0, 50, 3},
		)

	// Export directly to STEP for manufacturing or .sc to open in the GUI
	if err := design.Build(part, "mounting_plate.step"); err != nil {
		log.Fatal(err)
	}

	if err := design.Build(part, "mounting_plate.sc"); err != nil {
		log.Fatal(err)
	}
}
