package main

import (
	"encoding/json"
	"math"
	"testing"
)

func TestBorrowedDescription(t *testing.T) {
	defs := map[string]json.RawMessage{
		"IdOrName":   json.RawMessage(`{"description":"A feature's id (a number) or its name.","type":["number","string"]}`),
		"LengthExpr": json.RawMessage(`{"description":"A length expression.","anyOf":[{"type":"number"},{"type":"string"}]}`),
		"Bare":       json.RawMessage(`{"type":"string"}`),
	}

	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "ref", raw: `{"$ref":"#/$defs/IdOrName"}`, want: "A feature's id (a number) or its name."},
		{name: "array items", raw: `{"type":"array","items":{"$ref":"#/$defs/LengthExpr"}}`, want: "A length expression."},
		{name: "ref without description", raw: `{"$ref":"#/$defs/Bare"}`, want: ""},
		{name: "missing ref", raw: `{"$ref":"#/$defs/Missing"}`, want: ""},
		{name: "inline", raw: `{"type":"string","description":"Kept by the property."}`, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := borrowedDescription(json.RawMessage(tt.raw), defs)
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultText(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{raw: `{"default":false}`, want: "false"},
		{raw: `{"default":true}`, want: "true"},
		{raw: `{"default":12}`, want: "12"},
		{raw: `{"default":0.1}`, want: "0.1"},
		{raw: `{"default":"endpoints"}`, want: "endpoints"},
		{raw: `{"default":""}`, want: ""},
		{raw: `{"default":null}`, want: ""},
		{raw: `{"default":{"x":1}}`, want: ""},
		{raw: `{"default":[1,2]}`, want: ""},
		{raw: `{"type":"boolean"}`, want: ""},
		{raw: `{`, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got := defaultText(json.RawMessage(tt.raw))
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBoundsText(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		desc string
		want string
	}{
		{
			name: "inclusive",
			raw:  `{"minimum":0,"maximum":255}`,
			want: "At least 0. At most 255.",
		},
		{
			name: "exclusive",
			raw:  `{"exclusiveMinimum":0,"exclusiveMaximum":90}`,
			want: "Greater than 0. Less than 90.",
		},
		{
			name: "sentinel",
			raw:  `{"minimum":1,"maximum":9007199254740992}`,
			want: "At least 1.",
		},
		{
			name: "already stated",
			raw:  `{"minimum":0,"maximum":90}`,
			desc: "Degrees, from 0 to 90.",
			want: "",
		},
		{
			name: "scientific",
			raw:  `{"exclusiveMinimum":1e-9,"exclusiveMaximum":1000000}`,
			desc: "A number above 1e-9 and below 1e6.",
			want: "",
		},
		{
			name: "boolean exclusive minimum",
			raw:  `{"exclusiveMinimum":true,"minimum":0}`,
			want: "At least 0.",
		},
		{
			name: "negative",
			raw:  `{"minimum":-2,"maximum":2}`,
			want: "At least -2. At most 2.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := boundsText(json.RawMessage(tt.raw), tt.desc)
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestComposeFieldDoc(t *testing.T) {
	tests := []struct {
		name string
		desc string
		raw  string
		want string
	}{
		{
			name: "default",
			desc: "Close the arc.",
			raw:  `{"default":false}`,
			want: "Close the arc. Default: false.",
		},
		{
			name: "default already stated",
			desc: "Left out: endpoints.",
			raw:  `{"default":"endpoints"}`,
			want: "Left out: endpoints.",
		},
		{
			name: "null default",
			desc: "Open view.",
			raw:  `{"default":null,"minimum":1,"maximum":9007199254740992}`,
			want: "Open view. At least 1.",
		},
		{
			name: "adds a period before the extra",
			desc: "The degree",
			raw:  `{"minimum":0,"maximum":255}`,
			want: "The degree. At least 0. At most 255.",
		},
		{
			name: "keeps a question mark",
			desc: "Close it?",
			raw:  `{"default":false}`,
			want: "Close it? Default: false.",
		},
		{
			name: "default only",
			raw:  `{"default":12}`,
			want: "Default: 12.",
		},
		{
			name: "collapses whitespace",
			desc: "Close\n the   arc.",
			raw:  `{"default":false}`,
			want: "Close the arc. Default: false.",
		},
		{
			name: "unchanged",
			desc: "The radius, in mm.",
			raw:  `{"description":"ignored"}`,
			want: "The radius, in mm.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := composeFieldDoc(tt.desc, json.RawMessage(tt.raw))
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTextMentioned(t *testing.T) {
	tests := []struct {
		desc  string
		token string
		want  bool
	}{
		{desc: "from 0 to 90.", token: "0", want: true},
		{desc: "from 0 to 90.", token: "90", want: true},
		{desc: "value 10", token: "0", want: false},
		{desc: "value 10", token: "1", want: false},
		{desc: "default 0.1", token: "0", want: false},
		{desc: "default 0.1", token: "0.1", want: true},
		{desc: "Left out: endpoints.", token: "endpoints", want: true},
		{desc: "Left out: Endpoints.", token: "endpoints", want: true},
		{desc: "endpoint", token: "end", want: false},
		{desc: "", token: "0", want: false},
		{desc: "none", token: "", want: false},
	}
	for _, tt := range tests {
		got := textMentioned(tt.desc, tt.token)
		if got != tt.want {
			t.Errorf("textMentioned(%q, %q) = %v, want %v", tt.desc, tt.token, got, tt.want)
		}
	}
}

func TestValueMentioned(t *testing.T) {
	if !valueMentioned("above 1e-9 and below 1e6", 1e-9, formatDocNumber(1e-9)) {
		t.Fatal("1e-9 was not recognized")
	}
	if valueMentioned("above 1e-9", 1e-6, formatDocNumber(1e-6)) {
		t.Fatal("1e-6 was treated as 1e-9")
	}
	if !valueMentioned("from 0 to 90.", 90, "90") {
		t.Fatal("90. was not recognized")
	}
	if valueMentioned("no digits", 1, "1") {
		t.Fatal("a missing number was reported")
	}
}

func TestFormatDocNumber(t *testing.T) {
	tests := []struct {
		n    float64
		want string
	}{
		{n: 0, want: "0"},
		{n: 255, want: "255"},
		{n: -2, want: "-2"},
		{n: 0.1, want: "0.1"},
		{n: 1e-9, want: "1e-09"},
		{n: math.NaN(), want: ""},
		{n: math.Inf(1), want: ""},
	}
	for _, tt := range tests {
		got := formatDocNumber(tt.n)
		if got != tt.want {
			t.Errorf("formatDocNumber(%v) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestSchemaNumber(t *testing.T) {
	raw := json.RawMessage(`{"minimum":1,"exclusiveMinimum":true,"maximum":null,"label":"nope"}`)
	if n, ok := schemaNumber(raw, "minimum"); !ok || n != 1 {
		t.Fatalf("minimum: got %v, %v", n, ok)
	}
	if _, ok := schemaNumber(raw, "exclusiveMinimum"); ok {
		t.Fatal("boolean exclusiveMinimum was accepted")
	}
	// encoding/json decodes a JSON null into a number as zero.
	if n, ok := schemaNumber(raw, "maximum"); !ok || n != 0 {
		t.Fatalf("null maximum: got %v, %v", n, ok)
	}
	if _, ok := schemaNumber(raw, "label"); ok {
		t.Fatal("string was accepted")
	}
	if _, ok := schemaNumber(raw, "missing"); ok {
		t.Fatal("missing key was accepted")
	}
	if _, ok := schemaNumber(json.RawMessage(`{`), "minimum"); ok {
		t.Fatal("invalid JSON was accepted")
	}
}
