// ES: Mapas y búsquedas — maps.md
// EN: Maps and lookups — maps.en.md

package main

import "fmt"

func main() {
	// ES: make crea un mapa modificable; leer una clave ausente produce el valor cero.
	// EN: make creates a writable map; reading a missing key produces the zero value.
	counts := make(map[string]int)
	counts["Go"]++
	// ES: La segunda respuesta distingue una clave ausente de un contador cero.
	// EN: The second result distinguishes a missing key from a zero count.
	value, ok := counts["SQL"]
	fmt.Println(counts["Go"], value, ok)
}
