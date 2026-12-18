// ES: Defer y limpieza — defer.md
// EN: Defer and cleanup — defer.en.md

package main

import "fmt"

func demonstrate() {
	// ES: defer retrasa la llamada hasta que la función termina, no hasta salir de cualquier bloque.
	// EN: defer delays the call until the function returns, not until any block ends.
	defer fmt.Println("closed last / cerrado último")
	defer fmt.Println("closed first / cerrado primero")
	fmt.Println("working / trabajando")
}
func main() { demonstrate() }
