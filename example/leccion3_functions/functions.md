# 03. Funciones y retornos

[Español](functions.md) · [English](functions.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

func, parámetros tipados, return y retornos múltiples.

Objetivos concretos al leer el código:

- Los nombres comparten el tipo int; (int, int) declara dos retornos.
- := desestructura los dos valores devueltos.

## Paso a paso

1. Abre el [código fuente](functions.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion3_functions
```

## Código comentado

```go
package main

import "fmt"

// Los nombres comparten el tipo int; (int, int) declara dos retornos.
func calculate(left, right int) (int, int) {
	return left + right, left * right
}
func main() {
	// := desestructura los dos valores devueltos.
	sum, product := calculate(2, 3)
	fmt.Println(sum, product)
}
```

## Practica y enseña

Escribe una conversión de temperaturas.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
