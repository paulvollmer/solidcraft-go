// NEMA 17 with a GT2 20-tooth pulley on the shaft.
//
// The motor and the pulley are the designs from examples/nema17 and
// examples/gt2-20t. This program does not model either part. It links
// those two files and seats the pulley with one assembly insert: the
// pulley's hub-end bore against the circle where the shaft leaves the
// pilot. The pulley then runs from the pilot face (Z = 2 mm) to Z = 18 mm.
// The shaft tip stays at Z = 24 mm. The insert is a revolute, so the
// pulley can still turn on the shaft.
//
// Build the two parts first:
//
//	go run ./examples/nema17
//	go run ./examples/gt2-20t
package main

import (
	"log"
	"path/filepath"

	"github.com/paulvollmer/solidcraft-go/commands/assembly"
	"github.com/paulvollmer/solidcraft-go/commands/component"
	"github.com/paulvollmer/solidcraft-go/commands/document"
	"github.com/paulvollmer/solidcraft-go/design"
)

func main() {
	asm := Assembly()

	err := design.Build(asm, "NEMA17-GT2-20T.sc")
	if err != nil {
		log.Fatal(err)
	}
}

// Assembly links the NEMA 17 and the GT2 pulley and inserts the pulley on the shaft.
func Assembly() *design.Design {
	nema := filepath.Join("..", "nema17", "NEMA17.sc")
	pulley := filepath.Join("..", "gt2-20t", "GT2-20T-Pulley-5mm-Bore.sc")

	nema17 := component.InsertDesign{
		Name: "NEMA17",
		Path: nema,
	}

	gt2 := component.InsertDesign{
		Name: "GT2-20T",
		Path: pulley,
	}

	return design.NewDesign().
		DocumentMetadataSet(document.MetadataSet{
			Values: map[string]any{
				"revision":    "v0.1.0",
				"description": "NEMA 17 with a GT2 20T pulley on the shaft",
			},
		}).
		ComponentInsertDesign(nema17).
		ComponentInsertDesign(gt2).
		AssemblyConstraintCreate(assembly.ConstraintCreate{
			Name: "Pulley on shaft",
			Type: "insert",
			// The shaft circle at the pilot face, on the side opposite the flat.
			A: map[string]any{
				"occurrence": nema17.Name,
				"circle":     []float64{-2.5, 0, 2},
			},
			// The bore circle on the pulley hub face, at X = 0 before the insert moves it.
			B: map[string]any{
				"occurrence": gt2.Name,
				"circle":     []float64{0, 2.5, 0},
			},
			// The hub face meets the pilot, and the teeth point out along +Z.
			Flip: new(true),
		})
}
