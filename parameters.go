package solidcraft

import "github.com/paulvollmer/solidcraft-go/commands/parameters"

func NewParameter(name, expression, comment string, favorite bool) *parameters.Add {
	return &parameters.Add{
		Comment:    comment,
		Expression: expression,
		Favorite:   favorite,
		Name:       name,
		Unit:       "",
		Value:      "",
	}
}
