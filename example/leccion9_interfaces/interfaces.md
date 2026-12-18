# 09. Interfaces

[Español](interfaces.md) · [English](interfaces.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

Contratos, métodos e implementación implícita.

Objetivos concretos al leer el código:

- Un tipo satisface la interfaz si tiene sus métodos; no escribe implements.

## Paso a paso

1. Abre el [código fuente](interfaces.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion9_interfaces
```

## Código comentado

```go
package main

import "fmt"

// Un tipo satisface la interfaz si tiene sus métodos; no escribe implements.
type Summary interface{ Summary() string }
type Lesson struct{ Title string }

func (lesson Lesson) Summary() string { return "Lesson: " + lesson.Title }
func display(item Summary)            { fmt.Println(item.Summary()) }
func main() {
	display(Lesson{Title: "Interfaces"})
}
```

## Practica y enseña

Implementa Summary para otro tipo.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
