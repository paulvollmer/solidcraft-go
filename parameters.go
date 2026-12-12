package solidcraft

import (
	"github.com/paulvollmer/solidcraft-go/commands/parameters"
	"github.com/paulvollmer/solidcraft-go/expr"
)

func NewParameter(name, expression, comment string, favorite bool) *parameters.Add {
	p := &parameters.Add{Name: name}
	if comment != "" {
		p.Comment = &comment
	}
	if expression != "" {
		p.Expression = expr.Formula(expression)
	}
	if favorite {
		p.Favorite = &favorite
	}
	return p
}
