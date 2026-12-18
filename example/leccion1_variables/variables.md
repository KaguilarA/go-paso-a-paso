# 01. Variables y constantes

[Español](variables.md) · [English](variables.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

var, :=, tipos inferidos, const y reasignación.

Objetivos concretos al leer el código:

- := declara e infiere tipo dentro de una función; = reasigna.
- const define un valor constante; var también permite declarar con tipo explícito.

## Paso a paso

1. Abre el [código fuente](variables.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion1_variables
```

## Código comentado

```go
package main

import "fmt"

func main() {
	// := declara e infiere tipo dentro de una función; = reasigna.
	count := 1
	count += 1
	// const define un valor constante; var también permite declarar con tipo explícito.
	const limit = 10
	var language string = "Go"
	fmt.Printf("%s count=%d limit=%d\n", language, count, limit)
}
```

## Practica y enseña

Declara otra constante y explica dónde puedes usar :=.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
