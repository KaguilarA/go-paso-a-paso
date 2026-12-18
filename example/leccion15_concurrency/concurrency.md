# 15. Goroutines y canales

[Español](concurrency.md) · [English](concurrency.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

go, chan, envío, recepción y sincronización.

Objetivos concretos al leer el código:

- Un canal sin búfer sincroniza al emisor y al receptor.
- go ejecuta esta función concurrentemente; no necesitamos pausas arbitrarias.

## Paso a paso

1. Abre el [código fuente](concurrency.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion15_concurrency
```

## Código comentado

```go
package main

import "fmt"

func main() {
	// Un canal sin búfer sincroniza al emisor y al receptor.
	result := make(chan int)
	// go ejecuta esta función concurrentemente; no necesitamos pausas arbitrarias.
	go func() { result <- 6 * 7 }()
	value := <-result
	fmt.Println(value)
}
```

## Practica y enseña

Envía dos resultados y recíbelos sin bloquear para siempre.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
