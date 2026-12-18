// ES: Variables y constantes — variables.md
// EN: Variables and constants — variables.en.md

package main

import "fmt"

func main() {
	// ES: := declara e infiere tipo dentro de una función; = reasigna.
	// EN: := declares and infers a type inside a function; = reassigns.
	count := 1
	count += 1
	// ES: const define un valor constante; var también permite declarar con tipo explícito.
	// EN: const defines a constant value; var also allows an explicit type.
	const limit = 10
	var language string = "Go"
	fmt.Printf("%s count=%d limit=%d\n", language, count, limit)
}
