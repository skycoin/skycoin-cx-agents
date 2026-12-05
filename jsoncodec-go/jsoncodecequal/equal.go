// Package jsoncodecequal checks generated JSON methods against
// encoding/json, for the tests of the packages that have them.
package jsoncodecequal

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/skycoin/skycoin-cx-agents/jsoncodec-go"
)

// Check reads and writes a zero and a filled value of each type the
// pointers point at, with the generated methods and with encoding/json,
// and fails t where the two disagree.
func Check(t *testing.T, pointers ...any) {
	t.Helper()
	for _, pointer := range pointers {
		zero := reflect.New(reflect.TypeOf(pointer).Elem())
		filled := reflect.New(zero.Elem().Type())
		fieldsFill(filled.Elem(), new(int))
		for _, variant := range []reflect.Value{zero, filled} {
			caseName := fmt.Sprintf("%s filled=%v", variant.Elem().Type(), variant == filled)
			caseCheck(t, caseName, variant)
		}
	}
}

func caseCheck(t *testing.T, caseName string, variant reflect.Value) {
	t.Helper()
	standard, err := json.Marshal(variant.Interface())
	if err != nil {
		t.Fatalf("%s: encoding/json: %v", caseName, err)
	}
	generated, err := jsoncodec.Encode(variant.Interface().(jsoncodec.Writer))
	if err != nil {
		t.Fatalf("%s: JSONWrite: %v", caseName, err)
	}
	var standardMembers, generatedMembers any
	if err := json.Unmarshal(standard, &standardMembers); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(generated, &generatedMembers); err != nil {
		t.Fatalf("%s: JSONWrite wrote JSON that does not parse: %v\n%s", caseName, err, generated)
	}
	if !reflect.DeepEqual(standardMembers, generatedMembers) {
		t.Errorf("%s: JSONWrite differs from encoding/json\n got %s\nwant %s", caseName, generated, standard)
	}
	read := reflect.New(variant.Elem().Type())
	if err := jsoncodec.Decode(standard, read.Interface().(jsoncodec.Reader)); err != nil {
		t.Fatalf("%s: JSONRead: %v\n%s", caseName, err, standard)
	}
	if !reflect.DeepEqual(read.Elem().Interface(), variant.Elem().Interface()) {
		t.Errorf("%s: JSONRead of encoding/json output differs\n got %#v\nwant %#v", caseName, read.Elem().Interface(), variant.Elem().Interface())
	}
	back := reflect.New(variant.Elem().Type())
	if err := json.Unmarshal(generated, back.Interface()); err != nil {
		t.Fatalf("%s: encoding/json cannot read JSONWrite output: %v", caseName, err)
	}
	if !reflect.DeepEqual(back.Elem().Interface(), variant.Elem().Interface()) {
		t.Errorf("%s: encoding/json read of JSONWrite output differs\n got %#v\nwant %#v", caseName, back.Elem().Interface(), variant.Elem().Interface())
	}
}

var rawJSONType = reflect.TypeOf(json.RawMessage(nil))
var timeType = reflect.TypeOf(time.Time{})

// fieldsFill sets every exported field to a variant that is not zero, each a
// different one, counting with counter.
func fieldsFill(target reflect.Value, counter *int) {
	*counter++
	n := *counter
	switch {
	case target.Type() == rawJSONType:
		target.SetBytes([]byte(fmt.Sprintf(`{"k":%d}`, n)))
		return
	case target.Type() == timeType:
		target.Set(reflect.ValueOf(time.Date(2026, 12, 4, 10, n%60, 7, 123456789, time.UTC)))
		return
	}
	switch target.Kind() {
	case reflect.String:
		target.SetString(fmt.Sprintf("text %d <&>", n))
	case reflect.Int, reflect.Int64:
		target.SetInt(int64(n))
	case reflect.Float64:
		target.SetFloat(float64(n) + 0.25)
	case reflect.Bool:
		target.SetBool(true)
	case reflect.Pointer:
		target.Set(reflect.New(target.Type().Elem()))
		fieldsFill(target.Elem(), counter)
	case reflect.Slice:
		target.Set(reflect.MakeSlice(target.Type(), 2, 2))
		for i := range 2 {
			fieldsFill(target.Index(i), counter)
		}
	case reflect.Struct:
		for i := range target.NumField() {
			field := target.Type().Field(i)
			if field.IsExported() && field.Tag.Get("json") != "-" {
				fieldsFill(target.Field(i), counter)
			}
		}
	}
}
