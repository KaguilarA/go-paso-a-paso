// ES: Errores explícitos — errors.md
// EN: Explicit errors — errors.en.md

package main

import (
	"fmt"
	"strconv"
)

func parsePositive(text string) (int, error) {
	// ES: Atoi convierte texto; el error se devuelve explícitamente al llamador.
	// EN: Atoi converts text; errors are returned explicitly to the caller.
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("expected positive integer / se esperaba entero positivo")
	}
	return value, nil
}
func main() {
	for _, text := range []string{"42", "oops", "-2"} {
		value, err := parsePositive(text)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Println(value)
	}
}
