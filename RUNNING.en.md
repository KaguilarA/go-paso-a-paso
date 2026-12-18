# Running each lesson

[Español](GUIA_EJECUCION.md) · [English](RUNNING.en.md)

Install [Go](https://go.dev/doc/install) (1.22 or newer).

Open a terminal in the repository root. Run the following commands from there.

```powershell
cd C:\Users\kevin\Repositories\go-paso-a-paso
```

| Lesson | Command |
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

Lesson 17 requests a choice from 1–4 and positive dimensions in meters. Use a decimal dot. Other lessons finish without requesting input.

Go ignores filenames starting with `_`, so source is named `variables.go`, not `_variables.go`. Folders keep their `leccion1_variables` order. `go.mod` defines the module.

The `python tools/verify.py` helper requires Python 3.10+; it is optional for running Go. `go test ./...` and `go vet ./...` only require Go.

```sh
go test ./...
go vet ./...
python tools/verify.py
```

Normal execution does not replace tests. Lesson 16 teaches unit tests; lesson 17 also tests complete menu sessions. If the command is unavailable, install the language and reopen your terminal.

[README](README.md)
