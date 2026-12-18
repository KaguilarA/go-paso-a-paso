# Go paso a paso

[Español](README.md) · [English](README.en.md)

Aprendiendo Go en público con ayuda de la IA: hago preguntas, ejecuto ejemplos, los modifico y documento lo que voy entendiendo. Estas lecciones son material de práctica para aprender y enseñar, no una afirmación de dominio.

## Qué es Go

Go usa tipos estáticos, compilación nativa y recolección de basura. Su sintaxis y biblioteca estándar facilitan construir herramientas y servicios; goroutines y canales permiten expresar concurrencia. A diferencia de Rust, no exige un borrow checker; frente a JS/TS, sus tipos forman parte de un lenguaje que normalmente se compila a un ejecutable nativo. [Documentación oficial](https://go.dev/doc/).

Ventajas que practicamos: código explícito, herramientas integradas, interfaces pequeñas y concurrencia. Hay compromisos: gestionar errores sigue requiriendo trabajo, el GC tiene un coste y las goroutines no evitan todas las carreras ni bloqueos.

## Cómo empezar

Instala [Go](https://go.dev/doc/install) (1.22 o posterior).

```sh
go run ./example/leccion1_variables
```

[Guía para ejecutar cada lección](GUIA_EJECUCION.md) · [Desde cero](docs/es/00_start_here.md)

## Ruta de aprendizaje

| Lección | Código |
| --- | --- |
| [Variables y constantes](example/leccion1_variables/variables.md) | [variables.go](example/leccion1_variables/variables.go) |
| [Tipos y conversiones](example/leccion2_types/types.md) | [types.go](example/leccion2_types/types.go) |
| [Funciones y retornos](example/leccion3_functions/functions.md) | [functions.go](example/leccion3_functions/functions.go) |
| [Condiciones y bucles](example/leccion4_control_flow/control_flow.md) | [control_flow.go](example/leccion4_control_flow/control_flow.go) |
| [Arrays y slices](example/leccion5_arrays_slices/arrays_slices.md) | [arrays_slices.go](example/leccion5_arrays_slices/arrays_slices.go) |
| [Mapas y búsquedas](example/leccion6_maps/maps.md) | [maps.go](example/leccion6_maps/maps.go) |
| [Punteros y valores](example/leccion7_pointers/pointers.md) | [pointers.go](example/leccion7_pointers/pointers.go) |
| [Structs y métodos](example/leccion8_data_models/data_models.md) | [data_models.go](example/leccion8_data_models/data_models.go) |
| [Interfaces](example/leccion9_interfaces/interfaces.md) | [interfaces.go](example/leccion9_interfaces/interfaces.go) |
| [Errores explícitos](example/leccion10_errors/errors.md) | [errors.go](example/leccion10_errors/errors.go) |
| [Paquetes y módulos](example/leccion11_packages/packages.md) | [packages.go](example/leccion11_packages/packages.go) |
| [Genéricos](example/leccion12_generics/generics.md) | [generics.go](example/leccion12_generics/generics.go) |
| [Archivos y JSON](example/leccion13_files/files.md) | [files.go](example/leccion13_files/files.go) |
| [Defer y limpieza](example/leccion14_defer/defer.md) | [defer.go](example/leccion14_defer/defer.go) |
| [Goroutines y canales](example/leccion15_concurrency/concurrency.md) | [concurrency.go](example/leccion15_concurrency/concurrency.go) |
| [Pruebas unitarias](example/leccion16_testing/testing.md) | [testing.go](example/leccion16_testing/testing.go) |
| [Áreas con menú y validación](example/leccion17_areas/areas.md) | [areas.go](example/leccion17_areas/areas.go) |
| [OOP y composición](example/leccion18_oop_composition/oop_composition.md) | [oop_composition.go](example/leccion18_oop_composition/oop_composition.go) |

## Comprobación

```sh
go vet ./...
go test ./...
python tools/verify.py
```

Solo usamos la biblioteca estándar. La lección 17 pide datos por terminal y valida medidas positivas. La bitácora conserva [experimentos reales](docs/es/learning-log.md); empieza vacía para no inventar aprendizaje.

[Rust](https://github.com/KaguilarA/rust-paso-a-paso) · [Go](https://github.com/KaguilarA/go-paso-a-paso) · [Python](https://github.com/KaguilarA/python-paso-a-paso) · [SQL](https://github.com/KaguilarA/sql-paso-a-paso)

## Orientación a objetos

[OOP y composición](example/leccion18_oop_composition/oop_composition.md) explica encapsulación, polimorfismo y composición, con ejemplos y límites propios del lenguaje.

El verificador `python tools/verify.py` requiere Python 3.10+; es opcional para ejecutar Go. `go test ./...` y `go vet ./...` solo requieren Go.


## Memoria y recursos

[Garbage collector y limpieza de memoria](MEMORIA.md) explica qué hace el runtime y qué debes liberar explícitamente.
