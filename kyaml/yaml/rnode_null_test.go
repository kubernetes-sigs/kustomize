package yaml

import (
	"testing"
)

// A field whose value is null has no value: GetFieldValue must not report it as
// the four characters "null", which is what a string field spelling "null"
// returns. Callers use the distinction to tell a missing value from a literal.
func TestGetFieldValueNull(t *testing.T) {
	node := MustParse(`
kind: TestKind
metadata:
  name: hello-world
spec:
  fieldWithNullValue: null
  fieldWithStringNullValue: "null"
  fieldWithIntValue: 3
`)

	tests := []struct {
		name string
		path string
		want interface{}
	}{
		{name: "null field", path: "spec.fieldWithNullValue", want: nil},
		{name: "string spelling null", path: "spec.fieldWithStringNullValue", want: "null"},
		{name: "int field", path: "spec.fieldWithIntValue", want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := node.GetFieldValue(tt.path)
			if err != nil {
				t.Fatalf("GetFieldValue(%q) failed: %v", tt.path, err)
			}
			if got != tt.want {
				t.Fatalf("GetFieldValue(%q) = %#v, want %#v", tt.path, got, tt.want)
			}
		})
	}
}
