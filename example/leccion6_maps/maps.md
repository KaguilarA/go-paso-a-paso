# 06. Mapas y búsquedas

[Español](maps.md) · [English](maps.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

map, claves, contadores y el indicador ok.

Objetivos concretos al leer el código:

- make crea un mapa modificable; leer una clave ausente produce el valor cero.
- La segunda respuesta distingue una clave ausente de un contador cero.

## Paso a paso

1. Abre el [código fuente](maps.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion6_maps
```

## Código comentado

```go
package main

import "fmt"

func main() {
	// make crea un mapa modificable; leer una clave ausente produce el valor cero.
	counts := make(map[string]int)
	counts["Go"]++
	// La segunda respuesta distingue una clave ausente de un contador cero.
	value, ok := counts["SQL"]
	fmt.Println(counts["Go"], value, ok)
}
```

## Practica y enseña

Cuenta palabras repetidas.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
