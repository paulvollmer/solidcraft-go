package solidcraft

import (
	"encoding/json"
	"fmt"
)

// Expr represents a compile-time checked SolidCraft numeric value, unit literal, or formula.
type Expr interface {
	// unexported marker prevents arbitrary types from implementing Expr
	isExpr()

	json.Marshaler
}

type numExpr float64

func (n numExpr) isExpr() {}

func (n numExpr) MarshalJSON() ([]byte, error) {
	return json.Marshal(float64(n))
}

type strExpr string

func (s strExpr) isExpr() {}

func (s strExpr) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// --- Length Constructors ---

// MM creates a millimeter dimension (e.g., sc.MM(20) -> 20.0).
func MM(v float64) Expr {
	return numExpr(v)
}

// CM creates a centimeter dimension string (e.g., sc.CM(2.5) -> "2.5 cm").
func CM(v float64) Expr {
	return strExpr(fmt.Sprintf("%g cm", v))
}

// M creates a meter dimension string (e.g., sc.M(0.5) -> "0.5 m").
func M(v float64) Expr {
	return strExpr(fmt.Sprintf("%g m", v))
}

// In creates an inch dimension string (e.g., sc.In(1.25) -> "1.25 in").
func In(v float64) Expr {
	return strExpr(fmt.Sprintf("%g in", v))
}

// --- Angle Constructors ---

// Deg creates an angle in degrees (e.g., sc.Deg(45) -> "45 deg").
func Deg(v float64) Expr {
	return strExpr(fmt.Sprintf("%g deg", v))
}

// Rad creates an angle in radians (e.g., sc.Rad(3.14159) -> "3.14159 rad").
func Rad(v float64) Expr {
	return strExpr(fmt.Sprintf("%g rad", v))
}

// --- Parametric & Formula Constructors ---

// Param references a named parameter defined via AddParam (e.g., sc.Param("plate_w")).
func Param(name string) Expr {
	return strExpr(name)
}

// Formula creates a parametric math expression (e.g., sc.Formula("plate_w / 2 - 5 mm")).
func Formula(expr string) Expr {
	return strExpr(expr)
}

// --- Typed 2D/3D Points ---

// Point2 represents a 2D sketch point whose coordinates can be numbers or expressions.
type Point2 [2]Expr

// Pt2 creates a 2D point from two expressions (e.g., sc.Pt2(sc.MM(0), sc.Param("y_offset"))).
func Pt2(x, y Expr) Point2 {
	return Point2{x, y}
}

// Pt2MM is a shorthand for a 2D point in millimeters.
func Pt2MM(x, y float64) Point2 {
	return Point2{MM(x), MM(y)}
}
