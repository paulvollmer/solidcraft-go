// GT2 20-tooth pulley, 5 mm bore, for a 6 mm belt.
//
// The construction follows GT2-20T-Pulley-5mm-Bore.sc. The axis is X.
// A hub profile on XY is revolved into the pulley. A bore is cut from the
// end face. Twenty circles cut the tooth gaps through the belt width.
// Two M3 set-screw holes sit in the hub, 90 degrees apart, each with a
// socket-head set screw.
//
// Defaults from that file: length 16 mm, flange radius 8 mm, tooth-land
// radius 6.11 mm, belt section 7 mm wide starting at X = 7.45 mm, bore
// 5 mm, groove circles radius 0.55 mm on a 5.87 mm radius, set screws
// 3 mm at X = 4 mm. The flange edges are 0.45 mm chamfers at 60 degrees.
// Each set screw is 5 mm long from the bore wall, with a 1.6 mm hex
// socket 1.5 mm deep.
package main

import (
	"fmt"
	"log"
	"math"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go/commands/document"
	"github.com/paulvollmer/solidcraft-go/commands/material"
	"github.com/paulvollmer/solidcraft-go/commands/parameters"
	"github.com/paulvollmer/solidcraft-go/commands/sketch"
	"github.com/paulvollmer/solidcraft-go/commands/solid"
	"github.com/paulvollmer/solidcraft-go/design"
)

const (
	teeth = 20

	// Plain numbers for edge picks and the checks. They match the parameter defaults.
	flangeR   = 8.0
	setscrewX = 4.0
	setscrewD = 3.0
	boreD     = 5.0
	screwLen  = 5.0
)

func main() {
	pulley := Pulley()

	err := design.Build(pulley, "GT2-20T-Pulley-5mm-Bore.sc")
	if err != nil {
		log.Fatal(err)
	}
}

// Pulley builds the hub, bore, tooth gaps, set-screw holes and two set screws.
func Pulley() *design.Design {
	length := sc.NewParameter("L", "16 mm", "Overall length along the axis", true)
	flange := sc.NewParameter("R_flange", "8 mm", "Flange radius", true)
	root := sc.NewParameter("R_root", "6.11 mm", "Tooth land radius", true)
	beltW := sc.NewParameter("W_belt", "7 mm", "Width of the toothed section", true)
	beltX := sc.NewParameter("X_belt", "7.45 mm", "Start of the toothed section", true)
	bore := sc.NewParameter("D_bore", "5 mm", "Bore diameter", true)
	toothR := sc.NewParameter("R_tooth", "0.55 mm", "Tooth-gap circle radius", true)
	pitchR := sc.NewParameter("R_pitch", "5.87 mm", "Radius of the tooth-gap centres", true)
	screwD := sc.NewParameter("D_setscrew", "3 mm", "Set-screw diameter", true)
	screwX := sc.NewParameter("X_setscrew", "4 mm", "Set-screw position along the axis", true)
	chamferAx := sc.NewParameter("chamfer_ax", "0.45 mm", "Flange chamfer, measured along the axis", true)
	chamferAng := sc.NewParameter("chamfer_angle", "60 deg", "Flange chamfer from the axis", true)
	screwLength := sc.NewParameter("screw_len", "5 mm", "Set-screw length, from the bore wall", true)
	hexAF := sc.NewParameter("hex_af", "1.6 mm", "Hex socket across flats", true)
	hexDepth := sc.NewParameter("hex_depth", "1.5 mm", "Hex socket depth", true)
	holeChamfer := sc.NewParameter("hole_chamfer", "0.7 mm", "Set-screw hole mouth chamfer", true)
	holeChamferAng := sc.NewParameter("hole_chamfer_angle", "54 deg", "Set-screw hole mouth angle", true)
	screwChamfer := sc.NewParameter("screw_chamfer", "0.3 mm", "Set-screw outer-edge chamfer", true)

	shoulder := sc.Formula("R_flange - chamfer_ax * tan(chamfer_angle)")
	beltEnd := sc.Formula("X_belt + W_belt")

	materialAluminium6061T6 := aluminum()
	blackOxideSteel := blackOxide()

	part := design.NewDesign().
		DocumentMetadataSet(document.MetadataSet{
			Values: map[string]any{
				"revision":    "v0.1.0",
				"description": "GT2 20T pulley, 5 mm bore",
			},
		}).
		AddParams(
			*length, *flange, *root, *beltW, *beltX, *bore, *toothR, *pitchR,
			*screwD, *screwX, *chamferAx, *chamferAng, *screwLength, *hexAF, *hexDepth,
			*holeChamfer, *holeChamferAng, *screwChamfer,
		).
		SketchCreate(sketch.Create{Name: "Sketch1_Body", Plane: sc.PlaneXY}).
		SketchLine(sketch.Line{
			Closed: new(true),
			Infer:  new(true),
			Points: profile(shoulder, beltEnd, chamferAx, flange, beltX, root, length),
		}).
		SketchFinish(sketch.Finish{}).
		SolidRevolve(solid.Revolve{
			Name:      "Body",
			BodyName:  "GT2_20T",
			Sketch:    sc.Name("Sketch1_Body"),
			Axis:      "x",
			Operation: solid.OperationNewBody,
		}).
		SketchCreate(sketch.Create{
			Name:   "Sketch2_Bore",
			Plane:  sc.PlaneYZ,
			Offset: length,
		}).
		SketchCircleCenter(sketch.CircleCenter{
			Center:   sc.Pt2MM(0, 0),
			Diameter: bore,
		}).
		SketchFinish(sketch.Finish{}).
		SolidExtrude(solid.Extrude{
			Name:       "Bore",
			Sketch:     sc.Name("Sketch2_Bore"),
			Operation:  solid.ExtrudeOperationCut,
			Direction:  solid.DirectionNegative,
			ThroughAll: new(true),
		}).
		SketchCreate(sketch.Create{
			Name:   "Sketch3_20T",
			Plane:  sc.PlaneYZ,
			Offset: beltX,
		})

	for i := 0; i < teeth; i++ {
		part.SketchCircleCenter(toothCircle(i, toothR))
	}

	part.SketchFinish(sketch.Finish{}).
		SolidExtrude(solid.Extrude{
			Name:      "20T",
			Sketch:    sc.Name("Sketch3_20T"),
			Operation: solid.ExtrudeOperationCut,
			Distance:  beltW,
		}).
		SketchCreate(sketch.Create{Name: "Sketch4_Fix", Plane: sc.PlaneXY}).
		SketchCircleCenter(sketch.CircleCenter{
			Center:   sc.Pt2(screwX, sc.MM(0)),
			Diameter: screwD,
		}).
		SketchFinish(sketch.Finish{}).
		SolidExtrude(solid.Extrude{
			Name:       "Fix",
			Sketch:     sc.Name("Sketch4_Fix"),
			Operation:  solid.ExtrudeOperationCut,
			ThroughAll: new(true),
		}).
		SolidChamfer(solid.Chamfer{
			Name:     "Chamfer1",
			Distance: holeChamfer,
			Angle:    holeChamferAng,
			Edges:    []sc.Edge{holeMouth()},
		}).
		SolidPatternCircular(solid.PatternCircular{
			Name:     "CirPattern1",
			Features: sc.Names("Fix", "Chamfer1"),
			Axis:     "X",
			Count:    sc.MM(2),
			Angle:    sc.Deg(-90),
		}).
		SketchCreate(sketch.Create{Name: "Sketch6_SetScrew", Plane: sc.PlaneXZ}).
		SketchCircleCenter(sketch.CircleCenter{
			Center:   sc.Pt2(screwX, sc.MM(0)),
			Diameter: screwD,
		}).
		SketchFinish(sketch.Finish{}).
		SolidExtrude(solid.Extrude{
			Name:        "Fix1",
			Sketch:      sc.Name("Sketch6_SetScrew"),
			BodyName:    "SetScrew1",
			Operation:   solid.ExtrudeOperationNewBody,
			Distance:    screwLength,
			StartOffset: sc.Formula("D_bore / 2"),
		}).
		SketchCreate(sketch.Create{
			Name:   "Sketch6_Hex",
			Plane:  sc.PlaneXZ,
			Offset: sc.Formula("D_bore / 2 + screw_len"),
		}).
		SketchLine(sketch.Line{
			Closed: new(true),
			Points: hexSocket(),
		}).
		SketchFinish(sketch.Finish{}).
		SolidExtrude(solid.Extrude{
			Name:      "Hex1",
			Sketch:    sc.Name("Sketch6_Hex"),
			Operation: solid.ExtrudeOperationCut,
			Direction: solid.DirectionNegative,
			Distance:  hexDepth,
			Targets:   sc.Names("SetScrew1"),
		}).
		SolidChamfer(solid.Chamfer{
			Name:     "Chamfer2",
			Body:     "SetScrew1",
			Distance: screwChamfer,
			Angle:    sc.Deg(45),
			Edges:    []sc.Edge{screwRim()},
		}).
		SolidPatternCircular(solid.PatternCircular{
			Name:      "CirPattern2",
			Bodies:    sc.Names("SetScrew1"),
			BodyNames: sc.Names("SetScrew2"),
			Axis:      "X",
			Count:     sc.MM(2),
			Angle:     sc.Deg(90),
		}).
		MaterialCreate(aluminum()).
		MaterialCreate(blackOxide()).
		MaterialAssign(material.Assign{
			Bodies:   sc.Names("GT2_20T"),
			Material: materialAluminium6061T6.Name,
		}).
		MaterialAssign(material.Assign{
			Bodies:   sc.Names("SetScrew1", "SetScrew2"),
			Material: blackOxideSteel.Name,
		})

	return part
}

// profile is the hub section: axial X, radial Y, closed on the axis.
func profile(shoulder, beltEnd sc.Expr, chamferAx, flange, beltX, root, length *parameters.Add) sketch.LinePoints {
	return sketch.LinePoints{
		sc.Pt2(sc.MM(0), sc.MM(0)),
		sc.Pt2(sc.MM(0), shoulder),
		sc.Pt2(chamferAx, flange),
		sc.Pt2(sc.Formula("X_belt - chamfer_ax"), flange),
		sc.Pt2(beltX, shoulder),
		sc.Pt2(beltX, root),
		sc.Pt2(beltEnd, root),
		sc.Pt2(beltEnd, shoulder),
		sc.Pt2(sc.Formula("X_belt + W_belt + chamfer_ax"), flange),
		sc.Pt2(length, flange),
		sc.Pt2(length, sc.MM(0)),
	}
}

// toothCircle is one tooth gap. On YZ, sketch X is world +Y and sketch Y is world +Z.
func toothCircle(i int, radius *parameters.Add) sketch.CircleCenter {
	step := 360.0 / teeth
	angle := step * float64(i)
	return sketch.CircleCenter{
		Center: sc.Pt2(
			sc.Formula(fmt.Sprintf("R_pitch * cos(%g deg)", angle)),
			sc.Formula(fmt.Sprintf("R_pitch * sin(%g deg)", angle)),
		),
		Radius: radius,
	}
}

// hexSocket is a 6-point hex whose across-flats size is hex_af, centred on the set screw.
func hexSocket() sketch.LinePoints {
	points := make(sketch.LinePoints, 6)
	for i := 0; i < 6; i++ {
		points[i] = sc.Pt2(
			sc.Formula(fmt.Sprintf("X_setscrew + hex_af / sqrt(3) * cos(%d deg)", i*60)),
			sc.Formula(fmt.Sprintf("hex_af / sqrt(3) * sin(%d deg)", i*60)),
		)
	}
	return points
}

// holeMouth is a point on the set-screw hole where it breaks the flange.
func holeMouth() sc.Point3 {
	mouth := math.Sqrt(flangeR*flangeR - (setscrewD/2)*(setscrewD/2))
	return sc.Pt3MM(setscrewX, setscrewD/2, mouth)
}

// screwRim is a point on the outer circular edge of the first set screw.
func screwRim() sc.Point3 {
	return sc.Pt3MM(setscrewX, boreD/2+screwLen, setscrewD/2)
}

func aluminum() material.Create {
	color := material.Color([]int{195, 201, 210})
	return material.Create{
		Name:        "6061-T6 Aluminum",
		DensityGCm3: 2.7,
		Color:       &color,
		Pbr: &material.PbrParameters{
			DielectricIor: 1.5,
			Metallic:      1.0,
			Roughness:     0.58,
		},
	}
}

func blackOxide() material.Create {
	color := material.Color([]int{20, 20, 22})
	return material.Create{
		Name:        "Black Oxide Steel",
		DensityGCm3: 7.85,
		Color:       &color,
		Pbr: &material.PbrParameters{
			DielectricIor: 1.5,
			Metallic:      0.85,
			Roughness:     0.42,
		},
	}
}
