// ES: Genéricos — generics.md
// EN: Generics — generics.en.md

package main

import "fmt"

// ES: T acepta int o float64; la restricción garantiza que + es válido.
// EN: T accepts int or float64; the constraint guarantees + is valid.
func add[T int | float64](left, right T) T {
	return left + right
}
func main() {
	// ES: Go infiere T para cada llamada; los argumentos de una llamada deben ser compatibles.
	// EN: Go infers T for each call; arguments within a call must be compatible.
	fmt.Println(add(2, 3), add(1.5, 2.5))
}
