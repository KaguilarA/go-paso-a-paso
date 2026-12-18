# 11. Paquetes y módulos

[Español](packages.md) · [English](packages.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

go.mod, import, rutas y nombres exportados.

Objetivos concretos al leer el código:

- Importamos un paquete local usando la ruta declarada en go.mod.

## Paso a paso

1. Abre el [código fuente](packages.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion11_packages
```

## Código comentado

```go
package main

import (
	"fmt"
	// Importamos un paquete local usando la ruta declarada en go.mod.
	"github.com/KaguilarA/go-paso-a-paso/internal/greetings"
)

func main() {
	fmt.Println(greetings.Hello("Go"))
}
```

## Practica y enseña

Añade otra función exportada al paquete de apoyo.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
