package main

import (
	"log"

	"github.com/paulvollmer/solidcraft-go"
)

func main() {
	part := solidcraft.NewDesign().
		AddParam("plate_w", "80 mm").
		AddParam("plate_h", "50 mm").
		AddParam("thickness", "6 mm").
		CreateSketch("XY").
		RectTwoPoint(0, 0, 80, 50).
		CircleCenter(10, 10, solidcraft.MM(6.6)).
		CircleCenter(70, 10, solidcraft.MM(6.6)).
		CircleCenter(70, 40, solidcraft.MM(6.6)).
		CircleCenter(10, 40, solidcraft.MM(6.6)).
		FinishSketch().
		Extrude("thickness", "new").
		Fillet(solidcraft.MM(3),
			[3]float64{0, 0, 3},
			[3]float64{80, 0, 3},
			[3]float64{80, 50, 3},
			[3]float64{0, 50, 3},
		)

	// Export directly to STEP for manufacturing or .sc to open in the GUI
	if err := part.Build("mounting_plate.step"); err != nil {
		log.Fatal(err)
	}
	if err := part.Build("mounting_plate.sc"); err != nil {
		log.Fatal(err)
	}
}
