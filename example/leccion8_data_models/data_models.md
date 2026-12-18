# 08. Structs y métodos

[Español](data_models.md) · [English](data_models.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

type, struct, campos, métodos y receptores puntero.

Objetivos concretos al leer el código:

- struct agrupa campos; los identificadores con mayúscula inicial se exportan.
- El receptor *Task permite modificar la tarea original.

## Paso a paso

1. Abre el [código fuente](data_models.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion8_data_models
```

## Código comentado

```go
package main

import "fmt"

// struct agrupa campos; los identificadores con mayúscula inicial se exportan.
type Task struct {
	Title     string
	Completed bool
}

// El receptor *Task permite modificar la tarea original.
func (task *Task) Complete() {
	task.Completed = true
}
func main() {
	task := Task{Title: "Learn Go"}
	task.Complete()
	fmt.Println(task.Title, task.Completed)
}
```

## Practica y enseña

Agrega una prioridad a la tarea.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
