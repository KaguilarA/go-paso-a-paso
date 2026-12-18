// ES: Punteros y valores — pointers.md
// EN: Pointers and values — pointers.en.md

package main

import "fmt"

// ES: El propio puntero se pasa por valor, pero permite modificar el entero al que apunta.
// EN: The pointer itself is passed by value, but lets us mutate the integer it points to.
func increment(value *int) {
	*value += 1
}
func main() {
	count := 1
	// ES: & obtiene la dirección; no existe un borrow checker como el de Rust.
	// EN: & takes the address; there is no Rust-style borrow checker.
	increment(&count)
	fmt.Println(count)
}
