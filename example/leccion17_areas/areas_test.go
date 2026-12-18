package main

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

// ES: Casos de tabla mantienen cada sesión aislada y verifican sus resultados.
// EN: Table-driven cases isolate sessions and check their results.
func TestAllShapes(t *testing.T) {
	for _, test := range []struct{ input, expected string }{
		{"1\n4\n", "16.00"}, {"2\n6\n3\n", "9.00"}, {"3\n2\n", "12.57"}, {"4\n5\n3\n", "15.00"},
	} {
		var output bytes.Buffer
		if err := run(strings.NewReader(test.input), &output); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(output.String(), test.expected+" m²") {
			t.Fatal(output.String())
		}
	}
}
func TestValidation(t *testing.T) {
	for _, text := range []string{"", "hello", "2m", "2,5", "0", "-2", "NaN", "Inf", "1e999"} {
		if _, err := parsePositive(text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
	if value, err := parsePositive(" 2.5 "); err != nil || value != 2.5 {
		t.Fatal(value, err)
	}
}
func TestRetries(t *testing.T) {
	var output bytes.Buffer
	if err := run(strings.NewReader("0\n5\n1\nno\n0\n-1\nNaN\n4\n"), &output); err != nil {
		t.Fatal(err)
	}
	if strings.Count(output.String(), "Invalid choice") != 2 || strings.Count(output.String(), "Invalid number") != 4 || !strings.Contains(output.String(), "16.00 m²") {
		t.Fatal(output.String())
	}
}
func TestClosedInput(t *testing.T) {
	for _, input := range []string{"", "1\n", "2\n6\n"} {
		if err := run(strings.NewReader(input), &bytes.Buffer{}); !errors.Is(err, io.EOF) {
			t.Fatalf("expected EOF, got %v", err)
		}
	}
}
func TestNumericRange(t *testing.T) {
	for _, input := range []string{"1\n1e308\n4\n", "1\n1e-300\n4\n"} {
		var output bytes.Buffer
		if err := run(strings.NewReader(input), &output); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(output.String(), "Area out of range") || !strings.Contains(output.String(), "16.00 m²") {
			t.Fatal(output.String())
		}
	}
}
func TestFractionalFormulas(t *testing.T) {
	for _, pair := range [][2]float64{{squareArea(1.5), 2.25}, {triangleArea(2.5, 1.5), 1.875}, {circleArea(0.5), math.Pi / 4}, {rectangleArea(2.5, 1.5), 3.75}} {
		if math.Abs(pair[0]-pair[1]) > 1e-10 {
			t.Fatal(pair)
		}
	}
}
