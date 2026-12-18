# 02. Tipos y conversiones

[Español](types.md) · [English](types.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

int, float64, bool, rune y conversiones.

Objetivos concretos al leer el código:

- Una variable declarada sin valor recibe su valor cero; int recibe 0.
- rune representa un punto de código Unicode; las comillas simples no crean un string.
- Los tipos numéricos diferentes requieren conversión explícita para combinarse.

## Paso a paso

1. Abre el [código fuente](types.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion2_types
```

## Código comentado

```go
package main

import "fmt"

func main() {
	// Una variable declarada sin valor recibe su valor cero; int recibe 0.
	var count int
	price := 9.5
	active := true
	// rune representa un punto de código Unicode; las comillas simples no crean un string.
	initial := 'G'
	// Los tipos numéricos diferentes requieren conversión explícita para combinarse.
	total := float64(count) + price
	fmt.Printf("%d %.1f %t %c\n", count, total, active, initial)
}
```

## Practica y enseña

Muestra los valores cero de string y bool.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
