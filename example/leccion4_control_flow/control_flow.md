# 04. Condiciones y bucles

[Español](control_flow.md) · [English](control_flow.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

for, if, switch y acumuladores.

Objetivos concretos al leer el código:

- Go usa for también donde otros lenguajes usan while.
- switch selecciona una rama; no necesita break al final de cada case.

## Paso a paso

1. Abre el [código fuente](control_flow.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion4_control_flow
```

## Código comentado

```go
package main

import "fmt"

func main() {
	total := 0
	// Go usa for también donde otros lenguajes usan while.
	for number := 1; number <= 5; number++ {
		total += number
	}
	if total > 10 {
		fmt.Println("large / grande", total)
	}
	// switch selecciona una rama; no necesita break al final de cada case.
	switch total {
	case 15:
		fmt.Println("expected / esperado")
	default:
		fmt.Println("other / otro")
	}
}
```

## Practica y enseña

Suma solo los pares del 1 al 10.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
