package parameters

import "github.com/paulvollmer/solidcraft-go/expr"

// *Add implements expr.Expr so a parameter pointer used as a length or angle
// contributes its name. The Add value does not implement Expr, so AddParam
// still encodes the whole parameter object. There is no MarshalJSON: that
// would force one encoding for both uses.
var _ expr.Expr = (*Add)(nil)

func (*Add) MarkExpr() {}

func (p *Add) Wire() any {
	if p == nil {
		return nil
	}
	return p.Name
}

// String returns the parameter name. A nil pointer returns "".
func (p *Add) String() string {
	if p == nil {
		return ""
	}
	return p.Name
}
