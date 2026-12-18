package main

import "testing"

// ES: Test detecta regresiones en entradas normales y límites.
// EN: Test detects regressions for normal and boundary inputs.
func TestValidTitle(t *testing.T) {
	for _, test := range []struct {
		input string
		want  bool
	}{{"Go", true}, {"", false}, {"   ", false}} {
		if got := validTitle(test.input); got != test.want {
			t.Errorf("validTitle(%q)=%v; want %v", test.input, got, test.want)
		}
	}
}
