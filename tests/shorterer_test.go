package tests

import (
	"rhubaruth/llm-unit-tests/encoding"
	"testing"
	"strings"
	"math"
)

func TestIsShorter(t *testing.T) {
	text := "ahoj já jsem Ferda"
	wanted_len := int(math.Ceil(0.9 * float64(len(text)))) 

	encoded := encoding.Encode(text)

	if len(encoded) > wanted_len {
		t.Errorf(
			"Encoding should make shorter texts (got %d vs orig %d)",
			len(encoded), wanted_len,
		)
	}

}

func TestCorrectDecoding(t *testing.T) {
	want := "ahoj já jsem Ferda"
	got := encoding.Decode(encoding.Encode(want))

	if !strings.EqualFold(got, want) {
		t.Errorf("String not equivalent ('%s'->'%s').", want, got)
	}

}
