// ES: Pruebas unitarias — testing.md
// EN: Unit tests — testing.en.md

package main

import (
	"fmt"
	"strings"
)

// ES: Una función pequeña y determinista resulta fácil de probar.
// EN: A small deterministic function is easy to test.
func validTitle(title string) bool { return strings.TrimSpace(title) != "" }
func main() {
	fmt.Println(validTitle("Learn Go"), validTitle(""))
	// ES: Las pruebas viven en testing_test.go; go run no las ejecuta.
	// EN: Tests live in testing_test.go; go run does not execute them.
}
