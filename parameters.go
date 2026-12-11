package solidcraft

func NewParameter(name, expression, comment string, favorite bool) *ParametersAddParams {
	return &ParametersAddParams{
		Comment:    comment,
		Expression: expression,
		Favorite:   favorite,
		Name:       name,
		Unit:       "",
		Value:      "",
	}
}
