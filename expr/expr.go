// Package expr is the leaf type for a SolidCraft number or expression string.
// Command packages import it without importing the root module.
package expr

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Expr is a number or an expression string on the wire.
// MarkExpr is exported so another package can implement Expr.
// An unexported method could not be implemented outside this package.
type Expr interface {
	// Wire is the JSON number or string this value contributes.
	Wire() any

	// String is the expression text. A number uses the same form as %g.
	String() string

	MarkExpr()
}

type numExpr float64

func (n numExpr) MarkExpr() {}

func (n numExpr) Wire() any {
	return float64(n)
}

func (n numExpr) String() string {
	return strconv.FormatFloat(float64(n), 'g', -1, 64)
}

func (n numExpr) MarshalJSON() ([]byte, error) {
	return json.Marshal(float64(n))
}

type strExpr string

func (s strExpr) MarkExpr() {}

func (s strExpr) Wire() any {
	return string(s)
}

func (s strExpr) String() string {
	return string(s)
}

func (s strExpr) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// MM creates a millimeter dimension (for example, MM(20) is 20).
func MM(v float64) Expr {
	return numExpr(v)
}

// CM creates a centimeter dimension string (for example, CM(2.5) is "2.5 cm").
func CM(v float64) Expr {
	return strExpr(fmt.Sprintf("%g cm", v))
}

// M creates a meter dimension string (for example, M(0.5) is "0.5 m").
func M(v float64) Expr {
	return strExpr(fmt.Sprintf("%g m", v))
}

// In creates an inch dimension string (for example, In(1.25) is "1.25 in").
func In(v float64) Expr {
	return strExpr(fmt.Sprintf("%g in", v))
}

// Deg creates an angle in degrees (for example, Deg(45) is "45 deg").
func Deg(v float64) Expr {
	return strExpr(fmt.Sprintf("%g deg", v))
}

// Rad creates an angle in radians (for example, Rad(3.14159) is "3.14159 rad").
func Rad(v float64) Expr {
	return strExpr(fmt.Sprintf("%g rad", v))
}

// Param references a named parameter (for example, Param("plate_w")).
func Param(name string) Expr {
	return strExpr(name)
}

// Formula creates a parametric math expression (for example, Formula("plate_w / 2 - 5 mm")).
func Formula(expr string) Expr {
	return strExpr(expr)
}

// Point2 is a 2D sketch point whose coordinates are numbers or expressions.
type Point2 [2]Expr

// Pt2 creates a 2D point from two expressions.
func Pt2(x, y Expr) Point2 {
	return Point2{x, y}
}

// Pt2MM is a shorthand for a 2D point in millimeters.
func Pt2MM(x, y float64) Point2 {
	return Point2{MM(x), MM(y)}
}
