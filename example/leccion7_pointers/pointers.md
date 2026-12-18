# 07. Punteros y valores

[Español](pointers.md) · [English](pointers.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

& obtiene una dirección, * desreferencia y paso por valor.

Objetivos concretos al leer el código:

- El propio puntero se pasa por valor, pero permite modificar el entero al que apunta.
- & obtiene la dirección; no existe un borrow checker como el de Rust.

## Paso a paso

1. Abre el [código fuente](pointers.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion7_pointers
```

## Código comentado

```go
package main

import "fmt"

// El propio puntero se pasa por valor, pero permite modificar el entero al que apunta.
func increment(value *int) {
	*value += 1
}
func main() {
	count := 1
	// & obtiene la dirección; no existe un borrow checker como el de Rust.
	increment(&count)
	fmt.Println(count)
}
```

## Practica y enseña

Escribe una función que intercambie dos enteros mediante punteros.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
