// DIN 125 Form A plain washers (no chamfer; same nominal sizes as ISO 7089).
// Each size is its own design and is written to a standalone .sc file.
package main

import (
	"fmt"
	"log"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go/commands/document"
	"github.com/paulvollmer/solidcraft-go/commands/material"
	"github.com/paulvollmer/solidcraft-go/commands/sketch"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"
)

// Nominal DIN 125-A / ISO 7089 sizes: hole d1, outside diameter d2, thickness h.
type washerSpec struct {
	name string
	d1   string
	d2   string
	h    string
}

func main() {
	sizes := []washerSpec{
		{name: "M3", d1: "3.2 mm", d2: "7 mm", h: "0.5 mm"},
		{name: "M4", d1: "4.3 mm", d2: "9 mm", h: "0.8 mm"},
		{name: "M5", d1: "5.3 mm", d2: "10 mm", h: "1 mm"},
		{name: "M7", d1: "7.4 mm", d2: "14 mm", h: "1.6 mm"},
		{name: "M8", d1: "8.4 mm", d2: "16 mm", h: "1.6 mm"},
		{name: "M10", d1: "10.5 mm", d2: "20 mm", h: "2 mm"},
		{name: "M12", d1: "13 mm", d2: "24 mm", h: "2.5 mm"},
		{name: "M14", d1: "15 mm", d2: "28 mm", h: "2.5 mm"},
		{name: "M16", d1: "17 mm", d2: "30 mm", h: "3 mm"},
		{name: "M18", d1: "19 mm", d2: "34 mm", h: "3 mm"},
		{name: "M20", d1: "21 mm", d2: "37 mm", h: "3 mm"},
	}

	for _, size := range sizes {
		filename := "DIN-125-" + size.name + ".sc"

		washer := Washer(size)
		err := design.Build(washer, filename)
		if err != nil {
			log.Fatalf("%s: %v", size.name, err)
		}

		fmt.Println(filename)
	}
}

// Washer sketches two concentric circles and extrudes them into one ring.
func Washer(spec washerSpec) *design.Design {
	docMetadata := document.MetadataSet{
		Values: map[string]any{
			"revision":    "v0.1.0",
			"description": fmt.Sprintf("DIN 125 %s (d1 %s, d2 %s, h %s)", spec.name, spec.d1, spec.d2, spec.h),
		},
	}

	body := "DIN-125-" + spec.name

	// Define Parameters
	d1 := sc.NewParameter("d1", spec.d1, "DIN 125 hole diameter", true)
	d2 := sc.NewParameter("d2", spec.d2, "DIN 125 outside diameter", true)
	h := sc.NewParameter("h", spec.h, "DIN 125 thickness", true)

	return design.NewDesign().
		DocumentMetadataSet(docMetadata).
		AddParams(*d1, *d2, *h).
		SketchCreate(sketch.Create{Name: "profile", Plane: sc.PlaneXY}).
		SketchCircleCenter(sketch.CircleCenter{
			ID:       "outside",
			Center:   sc.Point2inMM(0, 0),
			Diameter: d2,
		}).
		SketchCircleCenter(sketch.CircleCenter{
			ID:       "hole",
			Center:   sc.Point2inMM(0, 0),
			Diameter: d1,
		}).
		SketchFinish(sketch.Finish{}).
		SolidExtrude(solid.Extrude{
			Name:      "washer",
			BodyName:  body,
			Distance:  h,
			Operation: solid.ExtrudeOperationNew,
		}).
		MaterialAssign(material.Assign{
			Bodies:   sc.Names(body),
			Material: "Steel",
		})
}
