package solid

import "github.com/paulvollmer/solidcraft-go/expr"

// Hole is the input for "solid.hole".
// The CLI publishes no input schema for this command yet. The fields follow its parameter notes.
// A position on a face starts the hole there. A position off every face needs Direction and a depth or To.
type Hole struct {
	// A point on a face, or, with FromPosition, the point depths are measured from.
	// Numbers are millimetres. Length expressions follow the parameters.
	Position expr.Point3 `json:"position,omitempty"`
	// Start at Position itself. Give Direction and omit To. Refused when Position is already on a face.
	FromPosition bool `json:"from_position,omitempty"`
	// Sketch whose points are drilled, perpendicular to the sketch, into the material.
	Sketch expr.Ref `json:"sketch,omitempty"`
	// Sketch point ids. One hole each. Omit to drill every point of Sketch.
	Points []string `json:"points,omitempty"`
	// With sketch points: drill to the other side of the sketch plane.
	Flip bool `json:"flip,omitempty"`
	// With one sketch point: a single hole that follows that point.
	Single bool `json:"single,omitempty"`
	// Hole axis. Each component is a number or a unitless expression. Default: into the face.
	Direction expr.Point3 `json:"direction,omitempty"`
	// Drill diameter. With Thread, this chooses another drill the thread accepts.
	Diameter expr.Expr `json:"diameter,omitempty"`
	// Clearance designation such as "M6". Uses Fit.
	Clearance string `json:"clearance,omitempty"`
	// Fit for Clearance: close, normal, or loose (ISO 273).
	Fit HoleFit `json:"fit,omitempty"`
	// Screw head used with Clearance: "ISO 4762", "ISO 7380-1", or "ISO 10642".
	Head string `json:"head,omitempty"`
	// Extra radial and depth gap around Head. Default 0.5 mm.
	HeadGap expr.Expr `json:"head_gap,omitempty"`
	// Hole depth. Default: through all. Measured as MeasureFrom says.
	Depth expr.Expr `json:"depth,omitempty"`
	// Drill to a face or point [x, y, z], a plane name, {"plane": name}, or {"construct_point": name}.
	To any `json:"to,omitempty"`
	// Where Depth and CbDepth start.
	MeasureFrom HoleMeasure `json:"measure_from,omitempty"`
	// At most two straight edges, or one circle edge, that the centre follows.
	References []HoleReference `json:"references,omitempty"`
	// Simple, drilled, counterbore, or countersink. Head may set this.
	Type HoleKind `json:"type,omitempty"`
	// Drill tip angle.
	TipAngle   expr.Expr `json:"tip_angle,omitempty"`
	CbDiameter expr.Expr `json:"cb_diameter,omitempty"`
	CbDepth    expr.Expr `json:"cb_depth,omitempty"`
	// Counterbore: two bridge layers this thick below the floor.
	Bridge        expr.Expr `json:"bridge,omitempty"`
	CsDiameter    expr.Expr `json:"cs_diameter,omitempty"`
	CsAngle       expr.Expr `json:"cs_angle,omitempty"`
	HeadClearance expr.Expr `json:"head_clearance,omitempty"`
	// A seat on the far face: HoleFar, or the string "same".
	Far any `json:"far,omitempty"`
	// Tapped thread designation, such as "M6" or "1/4-20 UNC".
	Thread string `json:"thread,omitempty"`
	// Thread series key or catalogue name. Needs Thread.
	Series string `json:"series,omitempty"`
	// Thread hand. Default right. Needs Thread.
	Hand HoleHand `json:"hand,omitempty"`
	// Internal tolerance class. Empty means none. Needs Thread.
	ThreadClass string `json:"thread_class,omitempty"`
	// Tapped length. Default: the full useful cylindrical wall. Needs Thread.
	ThreadDepth expr.Expr `json:"thread_depth,omitempty"`
	// Cut the thread into the solid. Needs Thread. Default false.
	Modeled bool `json:"modeled,omitempty"`
	// Modelled thread runout: an expression, "standard", or "short".
	EaseOut expr.Expr `json:"ease_out,omitempty"`
	// Bodies to drill. One name, several names, or "*".
	Targets expr.StringList `json:"targets,omitempty"`
	// Keep the pre-#11538 rule that a sketch point inside a body starts at the surface.
	OldSurfaceStart bool `json:"old_surface_start,omitempty"`
	// Keep the older rule that a direction leaving the start face is mirrored into it.
	MirrorOutward bool `json:"mirror_outward,omitempty"`
}

// HoleReference places a hole from an edge of its face.
// Set Edge and Distance, or Circle and an optional Offset.
type HoleReference struct {
	Edge     expr.Point3 `json:"edge,omitempty"`
	Distance expr.Expr   `json:"distance,omitempty"`
	Circle   expr.Point3 `json:"circle,omitempty"`
	Offset   expr.Point2 `json:"offset,omitempty"`
}

// HoleFar is a counterbore or countersink on the face where the hole leaves the part.
type HoleFar struct {
	Type       HoleKind  `json:"type,omitempty"`
	CbDiameter expr.Expr `json:"cb_diameter,omitempty"`
	CbDepth    expr.Expr `json:"cb_depth,omitempty"`
	CsDiameter expr.Expr `json:"cs_diameter,omitempty"`
	CsAngle    expr.Expr `json:"cs_angle,omitempty"`
}

// HoleFit is the clearance fit of a "clearance" hole.
type HoleFit string

const (
	HoleFitClose  HoleFit = "close"
	HoleFitNormal HoleFit = "normal"
	HoleFitLoose  HoleFit = "loose"
)

// HoleKind is the drilled shape.
type HoleKind string

const (
	HoleKindSimple      HoleKind = "simple"
	HoleKindDrilled     HoleKind = "drilled"
	HoleKindCounterbore HoleKind = "counterbore"
	HoleKindCountersink HoleKind = "countersink"
)

// HoleMeasure is where depth and counterbore depth are measured from.
type HoleMeasure string

const (
	HoleMeasureEntryFace HoleMeasure = "entry_face"
	HoleMeasurePosition  HoleMeasure = "position"
)

// HoleHand is the tapped thread's hand.
type HoleHand string

const (
	HoleHandRight HoleHand = "right"
	HoleHandLeft  HoleHand = "left"
)

// GetID returns the command id "solid.hole".
func (Hole) GetID() string { return "solid.hole" }

// GetLabel returns the command label "Hole".
func (Hole) GetLabel() string { return "Hole" }
