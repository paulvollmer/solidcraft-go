package parameters

import "testing"

func TestAddString(t *testing.T) {
	p := &Add{Name: "d2"}
	if got := p.String(); got != "d2" {
		t.Fatalf("String() = %q", got)
	}
	var nilAdd *Add
	if got := nilAdd.String(); got != "" {
		t.Fatalf("nil String() = %q", got)
	}
}
