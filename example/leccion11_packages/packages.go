// ES: Paquetes y módulos — packages.md
// EN: Packages and modules — packages.en.md

package main

import (
	"fmt"
	// ES: Importamos un paquete local usando la ruta declarada en go.mod.
	// EN: Import a local package using the module path declared in go.mod.
	"github.com/KaguilarA/go-paso-a-paso/internal/greetings"
)

func main() {
	fmt.Println(greetings.Hello("Go"))
}
