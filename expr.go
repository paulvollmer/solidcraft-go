package solidcraft

import "github.com/paulvollmer/solidcraft-go/expr"

// Expr is a SolidCraft number or expression string.
type Expr = expr.Expr

// MM creates a millimeter dimension (for example, sc.MM(20) is 20).
func MM(v float64) Expr { return expr.MM(v) }

// CM creates a centimeter dimension string (for example, sc.CM(2.5) is "2.5 cm").
func CM(v float64) Expr { return expr.CM(v) }

// M creates a meter dimension string (for example, sc.M(0.5) is "0.5 m").
func M(v float64) Expr { return expr.M(v) }

// In creates an inch dimension string (for example, sc.In(1.25) is "1.25 in").
func In(v float64) Expr { return expr.In(v) }

// Deg creates an angle in degrees (for example, sc.Deg(45) is "45 deg").
func Deg(v float64) Expr { return expr.Deg(v) }

// Rad creates an angle in radians (for example, sc.Rad(3.14159) is "3.14159 rad").
func Rad(v float64) Expr { return expr.Rad(v) }

// Param references a named parameter defined via AddParam (for example, sc.Param("plate_w")).
func Param(name string) Expr { return expr.Param(name) }

// Formula creates a parametric math expression (for example, sc.Formula("plate_w / 2 - 5 mm")).
func Formula(text string) Expr { return expr.Formula(text) }

// Point2 is a 2D sketch point whose coordinates are numbers or expressions.
type Point2 = expr.Point2

// Pt2 creates a 2D point from two expressions (for example, sc.Pt2(sc.MM(0), sc.Param("y_offset"))).
func Pt2(x, y Expr) Point2 { return expr.Pt2(x, y) }

// Point2inMM is a shorthand for a 2D point in millimeters.
func Point2inMM(x, y float64) Point2 { return expr.Pt2MM(x, y) }
