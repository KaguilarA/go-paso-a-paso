// ES: Funciones y retornos — functions.md
// EN: Functions and return values — functions.en.md

package main

import "fmt"

// ES: Los nombres comparten el tipo int; (int, int) declara dos retornos.
// EN: The names share type int; (int, int) declares two return values.
func calculate(left, right int) (int, int) {
	return left + right, left * right
}
func main() {
	// ES: := desestructura los dos valores devueltos.
	// EN: := unpacks the two returned values.
	sum, product := calculate(2, 3)
	fmt.Println(sum, product)
}
