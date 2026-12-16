package expr

import "strconv"

// Point3 is a 3D point or direction whose coordinates are numbers or expressions.
// The wire form is [x, y, z]. A zero Point3 is omitted.
type Point3 [3]Expr

// Pt3 creates a 3D point from three expressions.
func Pt3(x, y, z Expr) Point3 {
	return Point3{x, y, z}
}

// Pt3MM is a shorthand for a 3D point in millimeters.
func Pt3MM(x, y, z float64) Point3 {
	return Point3{MM(x), MM(y), MM(z)}
}

// Wire is the JSON array this point contributes.
func (p Point3) Wire() any {
	return []any{wireOf(p[0]), wireOf(p[1]), wireOf(p[2])}
}

// Wire is the JSON array this point contributes.
func (p Point2) Wire() any {
	return []any{wireOf(p[0]), wireOf(p[1])}
}

func wireOf(e Expr) any {
	if e == nil {
		return nil
	}
	return e.Wire()
}

// StringList is one name or a list of names.
// One name is sent as a string. Several names are sent as an array.
type StringList []string

// Names builds a StringList. One name stays a string on the wire.
func Names(names ...string) StringList {
	return StringList(names)
}

// Wire encodes one name as a string and several names as an array.
func (s StringList) Wire() any {
	if len(s) == 1 {
		return s[0]
	}
	out := make([]any, len(s))
	for i, name := range s {
		out[i] = name
	}
	return out
}

// Ref is a feature id or a name.
type Ref interface {
	Wire() any
	// String is the feature name, or the decimal id.
	String() string
	ref()
}

type nameRef string

func (n nameRef) Wire() any      { return string(n) }
func (n nameRef) String() string { return string(n) }
func (n nameRef) ref()           {}

type numRef uint64

func (n numRef) Wire() any      { return uint64(n) }
func (n numRef) String() string { return strconv.FormatUint(uint64(n), 10) }
func (n numRef) ref()           {}

// Name refers to a feature by name.
func Name(s string) Ref { return nameRef(s) }

// Num refers to a feature by numeric id.
func Num(n uint64) Ref { return numRef(n) }

// Snap is a sketch point: a coordinate pair, a point id, or {"ref": id}.
type Snap interface {
	Wire() any
	snap()
}

func (p Point2) snap() {}

type snapID string

func (s snapID) Wire() any { return string(s) }
func (s snapID) snap()     {}

// SnapID holds a corner on an existing sketch point or snap id.
func SnapID(id string) Snap { return snapID(id) }

type snapRef struct {
	id string
}

func (s snapRef) Wire() any { return map[string]any{"ref": s.id} }
func (s snapRef) snap()     {}

// SnapRef holds a corner on an existing point named by id.
func SnapRef(id string) Snap { return snapRef{id: id} }

// Corner is a rectangle corner: a coordinate pair, a snap string, a model vertex, or a point on an edge.
type Corner interface {
	Wire() any
	corner()
}

func (p Point2) corner() {}

type cornerSnap string

func (s cornerSnap) Wire() any { return string(s) }
func (s cornerSnap) corner()   {}

// CornerSnap holds a corner on a curve snap such as "mid:l1" or "vertex:x,y,z".
func CornerSnap(s string) Corner { return cornerSnap(s) }

type cornerVertex struct{ at Point3 }

func (c cornerVertex) Wire() any { return map[string]any{"vertex": c.at.Wire()} }
func (c cornerVertex) corner()   {}

// CornerVertex projects a model vertex into the sketch.
func CornerVertex(at Point3) Corner { return cornerVertex{at: at} }

type cornerOnEdge struct{ at Point3 }

func (c cornerOnEdge) Wire() any { return map[string]any{"on_edge": c.at.Wire()} }
func (c cornerOnEdge) corner()   {}

// CornerOnEdge projects a point on a model edge into the sketch.
func CornerOnEdge(at Point3) Corner { return cornerOnEdge{at: at} }

// Plane is a sketch plane: a name such as XY, a face pick, or an explicit origin and axes.
type Plane interface {
	Wire() any
	plane()
}

// NamedPlane is XY, XZ, YZ, Top, Front, Right, or a construction plane's name.
type NamedPlane string

func (p NamedPlane) Wire() any { return string(p) }
func (p NamedPlane) plane()    {}

const (
	PlaneXY NamedPlane = "XY"
	PlaneXZ NamedPlane = "XZ"
	PlaneYZ NamedPlane = "YZ"
)

// PlaneFace sketches on a picked planar face.
type PlaneFace struct {
	Face  Point3
	Body  string
	Index *uint64
	Path  []uint64
	Fixed bool
}

func (p PlaneFace) plane() {}

func (p PlaneFace) Wire() any {
	out := map[string]any{"face": p.Face.Wire()}
	if p.Body != "" {
		out["body"] = p.Body
	}
	if p.Index != nil {
		out["index"] = *p.Index
	}
	if len(p.Path) > 0 {
		out["path"] = p.Path
	}
	if p.Fixed {
		out["fixed"] = true
	}
	return out
}

// PlaneAxes is an explicit plane. A zero Origin is left out.
type PlaneAxes struct {
	Origin Point3
	XDir   Point3
	YDir   Point3
}

func (p PlaneAxes) plane() {}

func (p PlaneAxes) Wire() any {
	out := map[string]any{
		"x_dir": p.XDir.Wire(),
		"y_dir": p.YDir.Wire(),
	}
	if !p.Origin.IsZero() {
		out["origin"] = p.Origin.Wire()
	}
	return out
}

// IsZero reports whether every coordinate is unset.
func (p Point3) IsZero() bool {
	return p[0] == nil && p[1] == nil && p[2] == nil
}

// IsZero reports whether both coordinates are unset.
func (p Point2) IsZero() bool {
	return p[0] == nil && p[1] == nil
}

// Edge is an edge pick: a point on the edge, or a body name and an edge index.
type Edge interface {
	Wire() any
	edge()
}

func (p Point3) edge() {}

type edgeIndex struct {
	body  string
	index uint64
}

func (e edgeIndex) Wire() any { return map[string]any{"body": e.body, "index": e.index} }
func (e edgeIndex) edge()     {}

// EdgeIndex picks an edge by body name and index.
func EdgeIndex(body string, index uint64) Edge {
	return edgeIndex{body: body, index: index}
}

type edgePoint struct{ at Point3 }

func (e edgePoint) Wire() any { return map[string]any{"point": e.at.Wire()} }
func (e edgePoint) edge()     {}

// EdgePoint picks an edge by a point sent as {"point": [x, y, z]}.
// A Point3 value is also an Edge and is sent as [x, y, z].
func EdgePoint(at Point3) Edge { return edgePoint{at: at} }

// Face is a face pick: a point on the face, or the face's name.
type Face interface {
	Wire() any
	face()
}

func (p Point3) face() {}

type faceName string

func (f faceName) Wire() any { return string(f) }
func (f faceName) face()     {}

// FaceName picks a face by the name model.faces lists.
func FaceName(name string) Face { return faceName(name) }
