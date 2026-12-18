# 10. Errores explícitos

[Español](errors.md) · [English](errors.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

error, nil, retornos múltiples y comprobación.

Objetivos concretos al leer el código:

- Atoi convierte texto; el error se devuelve explícitamente al llamador.

## Paso a paso

1. Abre el [código fuente](errors.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion10_errors
```

## Código comentado

```go
package main

import (
	"fmt"
	"strconv"
)

func parsePositive(text string) (int, error) {
	// Atoi convierte texto; el error se devuelve explícitamente al llamador.
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("expected positive integer / se esperaba entero positivo")
	}
	return value, nil
}
func main() {
	for _, text := range []string{"42", "oops", "-2"} {
		value, err := parsePositive(text)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Println(value)
	}
}
```

## Practica y enseña

Añade un caso de entrada vacía.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
