# 12. Genéricos

[Español](generics.md) · [English](generics.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

Parámetros de tipo, restricciones e inferencia.

Objetivos concretos al leer el código:

- T acepta int o float64; la restricción garantiza que + es válido.
- Go infiere T para cada llamada; los argumentos de una llamada deben ser compatibles.

## Paso a paso

1. Abre el [código fuente](generics.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion12_generics
```

## Código comentado

```go
package main

import "fmt"

// T acepta int o float64; la restricción garantiza que + es válido.
func add[T int | float64](left, right T) T {
	return left + right
}
func main() {
	// Go infiere T para cada llamada; los argumentos de una llamada deben ser compatibles.
	fmt.Println(add(2, 3), add(1.5, 2.5))
}
```

## Practica y enseña

Amplía la restricción para admitir int64.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
