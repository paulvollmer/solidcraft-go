package solid

import "github.com/paulvollmer/solidcraft-go/expr"

// Loft is the input for "solid.loft".
// The CLI publishes no input schema for this command yet. The fields follow its parameter notes.
// Sections lists 2 to 50 profiles in order.
type Loft struct {
	Sections []LoftSection `json:"sections,omitempty"`
	// 1 to 16 guide rails from the first section to the last. Not with holed sections.
	Rails []LoftGuide `json:"rails,omitempty"`
	// How one or two rails size the sections. Three or more rails ignore this.
	RailFit LoftRailFit `json:"rail_fit,omitempty"`
	// One tangent chain the loft follows like a sweep. Not with rails, an apex, or holes.
	Centerline *LoftGuide `json:"centerline,omitempty"`
	// Points that pair the walls: each entry is one point on every section, in order.
	Connectors []any `json:"connectors,omitempty"`
	// Leave angle and strength at the first section, and the same at the last.
	// Each entry is null or {"angle", "strength"}.
	Leave []any `json:"leave,omitempty"`
	// Continuity at each end against a straight extrusion of that section: g0, g1, g2, or g3.
	Continuity []string  `json:"continuity,omitempty"`
	Operation  Operation `json:"operation,omitempty"`
	// With OperationNewComponent: the component's name.
	ComponentName string `json:"component_name,omitempty"`
	// True matches operation new_component. False, in timeline.redefine, takes the feature out of that component.
	NewComponent *bool           `json:"new_component,omitempty"`
	Touching     Touching        `json:"touching,omitempty"`
	KeepRemoved  bool            `json:"keep_removed,omitempty"`
	Targets      expr.StringList `json:"targets,omitempty"`
	Name         string          `json:"name,omitempty"`
	BodyName     string          `json:"body_name,omitempty"`
}

// LoftSection is one profile of a loft.
// Use a sketch, a sketch point that closes the loft, or a planar face.
type LoftSection struct {
	Sketch   expr.Ref    `json:"sketch,omitempty"`
	Profiles any         `json:"profiles,omitempty"`
	Point    string      `json:"point,omitempty"`
	Tip      LoftTip     `json:"tip,omitempty"`
	Face     expr.Point3 `json:"face,omitempty"`
	Body     string      `json:"body,omitempty"`
}

// LoftGuide is a rail or a centerline: curves of one sketch, in order.
type LoftGuide struct {
	Sketch expr.Ref `json:"sketch,omitempty"`
	Curves []string `json:"curves,omitempty"`
}

// LoftTip is how a loft closes on a sketch point.
type LoftTip string

const (
	LoftTipPointed LoftTip = "pointed"
	LoftTipTangent LoftTip = "tangent"
)

// LoftRailFit is how one or two rails resize the sections.
type LoftRailFit string

const (
	LoftRailFitScale   LoftRailFit = "scale"
	LoftRailFitStretch LoftRailFit = "stretch"
)

// GetID returns the command id "solid.loft".
func (Loft) GetID() string { return "solid.loft" }

// GetLabel returns the command label "Loft".
func (Loft) GetLabel() string { return "Loft" }
