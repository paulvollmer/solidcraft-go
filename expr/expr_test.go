package expr

import "testing"

func TestExprString(t *testing.T) {
	cases := []struct {
		name string
		e    Expr
		want string
	}{
		{"mm", MM(20), "20"},
		{"mm frac", MM(2.5), "2.5"},
		{"cm", CM(2.5), "2.5 cm"},
		{"param", Param("plate_w"), "plate_w"},
		{"formula", Formula("plate_w / 2 - 5 mm"), "plate_w / 2 - 5 mm"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.e.String(); got != tc.want {
				t.Fatalf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRefString(t *testing.T) {
	if got := Name("Sketch1").String(); got != "Sketch1" {
		t.Fatalf("Name String() = %q", got)
	}
	if got := Num(42).String(); got != "42" {
		t.Fatalf("Num String() = %q", got)
	}
}
