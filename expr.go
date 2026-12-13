package solidcraft

import "github.com/paulvollmer/solidcraft-go/expr"

// Expr is a SolidCraft number or expression string.
type Expr = expr.Expr

// MM creates a millimeter dimension (for example, sc.MM(20) is 20).
func MM(v float64) Expr {
	return expr.MM(v)
}

// CM creates a centimeter dimension string (for example, sc.CM(2.5) is "2.5 cm").
func CM(v float64) Expr {
	return expr.CM(v)
}

// M creates a meter dimension string (for example, sc.M(0.5) is "0.5 m").
func M(v float64) Expr {
	return expr.M(v)
}

// In creates an inch dimension string (for example, sc.In(1.25) is "1.25 in").
func In(v float64) Expr {
	return expr.In(v)
}

// Deg creates an angle in degrees (for example, sc.Deg(45) is "45 deg").
func Deg(v float64) Expr {
	return expr.Deg(v)
}

// Rad creates an angle in radians (for example, sc.Rad(3.14159) is "3.14159 rad").
func Rad(v float64) Expr {
	return expr.Rad(v)
}

// Param references a named parameter defined via AddParam (for example, sc.Param("plate_w")).
func Param(name string) Expr {
	return expr.Param(name)
}

// Formula creates a parametric math expression (for example, sc.Formula("plate_w / 2 - 5 mm")).
func Formula(text string) Expr {
	return expr.Formula(text)
}

// Point2 is a 2D sketch point whose coordinates are numbers or expressions.
type Point2 = expr.Point2

// Pt2 creates a 2D point from two expressions (for example, sc.Pt2(sc.MM(0), sc.Param("y_offset"))).
func Pt2(x, y Expr) Point2 {
	return expr.Pt2(x, y)
}

// Point2inMM is a shorthand for a 2D point in millimeters.
func Point2inMM(x, y float64) Point2 {
	return expr.Pt2MM(x, y)
}

// Pt2MM is a shorthand for a 2D point in millimeters.
func Pt2MM(x, y float64) Point2 {
	return expr.Pt2MM(x, y)
}

// Point3 is a 3D point or direction whose coordinates are numbers or expressions.
type Point3 = expr.Point3

// Pt3 creates a 3D point from three expressions.
func Pt3(x, y, z Expr) Point3 {
	return expr.Pt3(x, y, z)
}

// Pt3MM is a shorthand for a 3D point in millimeters.
func Pt3MM(x, y, z float64) Point3 {
	return expr.Pt3MM(x, y, z)
}

// StringList is one name or a list of names.
type StringList = expr.StringList

// Names builds a StringList. One name stays a string on the wire.
func Names(names ...string) StringList {
	return expr.Names(names...)
}

// Ref is a feature id or a name.
type Ref = expr.Ref

// Name refers to a feature by name.
func Name(s string) Ref {
	return expr.Name(s)
}

// Num refers to a feature by numeric id.
func Num(n uint64) Ref {
	return expr.Num(n)
}

// Snap is a sketch point: a coordinate pair, a point id, or {"ref": id}.
type Snap = expr.Snap

// SnapID holds a corner on an existing sketch point or snap id.
func SnapID(id string) Snap {
	return expr.SnapID(id)
}

// SnapRef holds a corner on an existing point named by id.
func SnapRef(id string) Snap {
	return expr.SnapRef(id)
}

// Corner is a rectangle corner.
type Corner = expr.Corner

// CornerSnap holds a corner on a curve snap such as "mid:l1".
func CornerSnap(s string) Corner {
	return expr.CornerSnap(s)
}

// Plane is a sketch plane name, a face pick, or an explicit plane.
type Plane = expr.Plane

// Edge is an edge pick.
type Edge = expr.Edge

// EdgeIndex picks an edge by body name and index.
func EdgeIndex(body string, index uint64) Edge {
	return expr.EdgeIndex(body, index)
}

// Face is a face pick.
type Face = expr.Face

// FaceName picks a face by the name model.faces lists.
func FaceName(name string) Face {
	return expr.FaceName(name)
}
