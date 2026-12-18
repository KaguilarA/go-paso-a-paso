# 14. Defer y limpieza

[Español](defer.md) · [English](defer.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

Ejecución diferida, orden inverso y alcance de función.

Objetivos concretos al leer el código:

- defer retrasa la llamada hasta que la función termina, no hasta salir de cualquier bloque.

## Paso a paso

1. Abre el [código fuente](defer.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion14_defer
```

## Código comentado

```go
package main

import "fmt"

func demonstrate() {
	// defer retrasa la llamada hasta que la función termina, no hasta salir de cualquier bloque.
	defer fmt.Println("closed last / cerrado último")
	defer fmt.Println("closed first / cerrado primero")
	fmt.Println("working / trabajando")
}
func main() { demonstrate() }
```

## Practica y enseña

Añade una tercera llamada diferida y predice el orden.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
