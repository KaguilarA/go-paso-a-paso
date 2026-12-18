# 05. Arrays y slices

[Español](arrays_slices.md) · [English](arrays_slices.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

Longitud fija, vistas, append y range.

Objetivos concretos al leer el código:

- El tamaño forma parte del tipo de un array; un slice referencia un array subyacente.
- append puede reservar otro array; siempre conservamos el slice devuelto.

## Paso a paso

1. Abre el [código fuente](arrays_slices.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion5_arrays_slices
```

## Código comentado

```go
package main

import "fmt"

func main() {
	// El tamaño forma parte del tipo de un array; un slice referencia un array subyacente.
	numbers := [3]int{1, 2, 3}
	view := numbers[1:3]
	// append puede reservar otro array; siempre conservamos el slice devuelto.
	topics := []string{"Go"}
	topics = append(topics, "SQL")
	for index, topic := range topics {
		fmt.Println(index, topic)
	}
	fmt.Println(view, len(view))
}
```

## Practica y enseña

Modifica un slice y observa el array subyacente.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
