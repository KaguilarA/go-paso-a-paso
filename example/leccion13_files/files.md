# 13. Archivos y JSON

[Español](files.md) · [English](files.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

os, encoding/json, archivos temporales y errores.

Objetivos concretos al leer el código:

- La limpieza afecta únicamente al directorio temporal recién creado.

## Paso a paso

1. Abre el [código fuente](files.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion13_files
```

## Código comentado

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func run() error {
	directory, err := os.MkdirTemp("", "go-lesson-*")
	if err != nil {
		return err
	}
	// La limpieza afecta únicamente al directorio temporal recién creado.
	defer os.RemoveAll(directory)
	path := filepath.Join(directory, "task.json")
	data, err := json.Marshal(map[string]string{"title": "Learn Go"})
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	loaded, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Println(string(loaded))
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

## Practica y enseña

Lee un campo nuevo y comprueba su valor.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
