// ES: Tipos y conversiones — types.md
// EN: Types and conversions — types.en.md

package main

import "fmt"

func main() {
	// ES: Una variable declarada sin valor recibe su valor cero; int recibe 0.
	// EN: A variable declared without a value gets its zero value; int gets 0.
	var count int
	price := 9.5
	active := true
	// ES: rune representa un punto de código Unicode; las comillas simples no crean un string.
	// EN: rune represents a Unicode code point; single quotes do not create a string.
	initial := 'G'
	// ES: Los tipos numéricos diferentes requieren conversión explícita para combinarse.
	// EN: Different numeric types need explicit conversion to combine them.
	total := float64(count) + price
	fmt.Printf("%d %.1f %t %c\n", count, total, active, initial)
}
