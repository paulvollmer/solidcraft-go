package design

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/paulvollmer/solidcraft-go/expr"
)

// encodeParams walks a generated command struct the way encoding/json would,
// then replaces any expr.Expr with its wire value. json.Marshal cannot do
// both: a *parameters.Add in an interface field would encode the whole object.
func encodeParams(params any) (any, error) {
	encoded, err := encodeValue(reflect.ValueOf(params))
	if err != nil {
		return nil, err
	}
	if encoded == nil {
		return nil, nil
	}
	if _, ok := encoded.(map[string]any); !ok {
		return nil, fmt.Errorf("got %T", encoded)
	}
	return encoded, nil
}

func encodeValue(v reflect.Value) (any, error) {
	if !v.IsValid() {
		return nil, nil
	}
	if e, ok := asExpr(v); ok {
		return e.Wire(), nil
	}
	if wire, ok := asWire(v); ok {
		return wire, nil
	}

	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return nil, nil
		}
		return encodeValue(v.Elem())

	case reflect.Struct:
		return encodeStruct(v)

	case reflect.Slice:
		if v.Type() == byteSliceType {
			if v.IsNil() {
				return nil, nil
			}
			return append([]byte(nil), v.Bytes()...), nil
		}
		fallthrough
	case reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return nil, nil
		}
		out := make([]any, v.Len())
		for i := 0; i < v.Len(); i++ {
			item, err := encodeValue(v.Index(i))
			if err != nil {
				return nil, err
			}
			out[i] = item
		}
		return out, nil

	case reflect.Map:
		if v.IsNil() {
			return nil, nil
		}
		if v.Type().Key().Kind() != reflect.String {
			return nil, fmt.Errorf("map key %s is not a string", v.Type().Key())
		}
		out := map[string]any{}
		iter := v.MapRange()
		for iter.Next() {
			item, err := encodeValue(iter.Value())
			if err != nil {
				return nil, err
			}
			out[iter.Key().String()] = item
		}
		return out, nil

	case reflect.Bool:
		return v.Bool(), nil
	case reflect.String:
		return v.String(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint(), nil
	case reflect.Float32, reflect.Float64:
		return v.Float(), nil

	default:
		return nil, fmt.Errorf("cannot encode %s", v.Type())
	}
}

func encodeStruct(v reflect.Value) (map[string]any, error) {
	out := map[string]any{}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		name, omitempty, skip := jsonField(sf)
		if skip {
			continue
		}
		fv := v.Field(i)
		if omitempty && isEmptyValue(fv) {
			continue
		}
		encoded, err := encodeValue(fv)
		if err != nil {
			return nil, err
		}
		out[name] = encoded
	}
	return out, nil
}

func jsonField(sf reflect.StructField) (name string, omitempty bool, skip bool) {
	if sf.PkgPath != "" {
		return "", false, true
	}
	tag := sf.Tag.Get("json")
	if tag == "-" {
		return "", false, true
	}
	name, opts, _ := splitJSONTag(tag)
	if name == "" {
		name = sf.Name
	}
	for _, opt := range opts {
		if opt == "omitempty" {
			omitempty = true
		}
	}
	return name, omitempty, false
}

func splitJSONTag(tag string) (string, []string, bool) {
	if tag == "" {
		return "", nil, false
	}
	parts := strings.Split(tag, ",")
	return parts[0], parts[1:], true
}

var byteSliceType = reflect.TypeOf([]byte(nil))

func asWire(v reflect.Value) (any, bool) {
	if !v.IsValid() || !v.CanInterface() {
		return nil, false
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
		if v.IsNil() {
			return nil, false
		}
	}
	w, ok := v.Interface().(interface{ Wire() any })
	if !ok || w == nil {
		return nil, false
	}
	return w.Wire(), true
}

func asExpr(v reflect.Value) (expr.Expr, bool) {
	if !v.IsValid() || !v.CanInterface() {
		return nil, false
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
		if v.IsNil() {
			return nil, false
		}
	}
	e, ok := v.Interface().(expr.Expr)
	return e, ok && e != nil
}

// isEmptyValue matches encoding/json's omitempty rules on the Go value,
// and also treats a struct as empty when every field it would send is empty.
// A nil interface is empty. A non-nil Expr is not, even when Wire is 0.
// A point whose coordinates are all nil is empty, so an unset Point3 is left
// out while Pt3MM(0, 0, 0) is sent. An unset AttachmentParams is left out,
// so sketch.create is not given an empty attachment object.
func isEmptyValue(v reflect.Value) bool {
	if v.IsValid() && v.CanInterface() {
		switch p := v.Interface().(type) {
		case expr.Point3:
			if p.IsZero() {
				return true
			}
		case expr.Point2:
			if p.IsZero() {
				return true
			}
		}
	}
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Pointer:
		return v.IsNil()
	case reflect.Struct:
		return structIsEmpty(v)
	default:
		return false
	}
}

// structIsEmpty reports whether encodeStruct would emit no fields.
// A field without omitempty is present even at its zero value.
func structIsEmpty(v reflect.Value) bool {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		_, omitempty, skip := jsonField(t.Field(i))
		if skip {
			continue
		}
		fv := v.Field(i)
		if omitempty && isEmptyValue(fv) {
			continue
		}
		return false
	}
	return true
}
