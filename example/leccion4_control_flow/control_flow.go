// ES: Condiciones y bucles — control_flow.md
// EN: Conditions and loops — control_flow.en.md

package main

import "fmt"

func main() {
	total := 0
	// ES: Go usa for también donde otros lenguajes usan while.
	// EN: Go also uses for where other languages use while.
	for number := 1; number <= 5; number++ {
		total += number
	}
	if total > 10 {
		fmt.Println("large / grande", total)
	}
	// ES: switch selecciona una rama; no necesita break al final de cada case.
	// EN: switch selects an arm; each case does not require a trailing break.
	switch total {
	case 15:
		fmt.Println("expected / esperado")
	default:
		fmt.Println("other / otro")
	}
}
