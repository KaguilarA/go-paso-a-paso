# 16. Pruebas unitarias

[Español](testing.md) · [English](testing.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

testing.T, funciones Test y casos límite.

Objetivos concretos al leer el código:

- Una función pequeña y determinista resulta fácil de probar.
- Las pruebas viven en testing_test.go; go run no las ejecuta.

## Paso a paso

1. Abre el [código fuente](testing.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion16_testing
```

## Código comentado

```go
package main

import (
	"fmt"
	"strings"
)

// Una función pequeña y determinista resulta fácil de probar.
func validTitle(title string) bool { return strings.TrimSpace(title) != "" }
func main() {
	fmt.Println(validTitle("Learn Go"), validTitle(""))
	// Las pruebas viven en testing_test.go; go run no las ejecuta.
}
```

## Practica y enseña

Añade un caso con solo espacios.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
