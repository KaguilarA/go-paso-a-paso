# Guía para ejecutar cada lección

[Español](GUIA_EJECUCION.md) · [English](RUNNING.en.md)

Instala [Go](https://go.dev/doc/install) (1.22 o posterior).

Abre la terminal en la raíz del repositorio. Ejecuta los comandos siguientes desde esa carpeta.

```powershell
cd C:\Users\kevin\Repositories\go-paso-a-paso
```

| Lección | Comando |
| --- | --- |
| leccion1_variables | `go run ./example/leccion1_variables` |
| leccion2_types | `go run ./example/leccion2_types` |
| leccion3_functions | `go run ./example/leccion3_functions` |
| leccion4_control_flow | `go run ./example/leccion4_control_flow` |
| leccion5_arrays_slices | `go run ./example/leccion5_arrays_slices` |
| leccion6_maps | `go run ./example/leccion6_maps` |
| leccion7_pointers | `go run ./example/leccion7_pointers` |
| leccion8_data_models | `go run ./example/leccion8_data_models` |
| leccion9_interfaces | `go run ./example/leccion9_interfaces` |
| leccion10_errors | `go run ./example/leccion10_errors` |
| leccion11_packages | `go run ./example/leccion11_packages` |
| leccion12_generics | `go run ./example/leccion12_generics` |
| leccion13_files | `go run ./example/leccion13_files` |
| leccion14_defer | `go run ./example/leccion14_defer` |
| leccion15_concurrency | `go run ./example/leccion15_concurrency` |
| leccion16_testing | `go run ./example/leccion16_testing` |
| leccion17_areas | `go run ./example/leccion17_areas` |
| leccion18_oop_composition | `go run ./example/leccion18_oop_composition` |

La lección 17 pide opción 1–4 y medidas positivas en metros. Usa punto decimal. Las demás terminan sin pedir datos.

Go ignora archivos cuyo nombre empieza por `_`; por eso el código se llama `variables.go`, no `_variables.go`. Las carpetas conservan el orden `leccion1_variables`. `go.mod` define el módulo.

El verificador `python tools/verify.py` requiere Python 3.10+; es opcional para ejecutar Go. `go test ./...` y `go vet ./...` solo requieren Go.

```sh
go test ./...
go vet ./...
python tools/verify.py
```

La ejecución normal no sustituye las pruebas. La lección 16 enseña pruebas unitarias; la 17 comprueba también sesiones completas del menú. Si el comando no se reconoce, instala el lenguaje y vuelve a abrir la terminal.

[README](README.md)
