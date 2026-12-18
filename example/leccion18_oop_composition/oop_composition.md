# 18. OOP y composición

[Español](oop_composition.md) · [English](oop_composition.en.md)

## Qué enseña exactamente este archivo

Objeto, estado, comportamiento, encapsulación, polimorfismo y composición. El ejemplo completa una tarea mediante un servicio que recibe una abstracción de notificación. El servicio tiene un colaborador: no hereda de él. La prueba reemplaza el colaborador para demostrar intercambiabilidad.

Go no tiene clases con herencia. `struct` contiene estado, métodos asocian comportamiento e interfaces definen contratos implícitos. Los nombres en minúscula son privados para el paquete; el ejemplo comparte package main, por lo que esa privacidad no separa archivos del mismo paquete. TaskService contiene un Notifier: composición. Embedding puede promover métodos, pero no equivale a herencia ni a un sistema de subtipos de clases. Los receptores puntero permiten modificar la instancia; las interfaces no eliminan la necesidad de manejar nil correctamente.

[Go y orientación a objetos](https://go.dev/doc/faq#Is_Go_an_object-oriented_language).

No todo necesita una clase o interfaz. Para transformar datos simples puede bastar una función; para invariantes y colaboradores una API con métodos puede ayudar. DOP centra el diseño en datos y transformaciones: no es sinónimo de mayor velocidad ni incompatible con usar objetos.


## Ejecutar y enseñar

```sh
go run ./example/leccion18_oop_composition
```

Identifica quién posee el estado, quién lo modifica y qué contrato permite sustituir un comportamiento. Predice la salida y explica por qué el servicio o informe contiene otro valor en lugar de heredar de él.

```go
package main

import "fmt"

// Una interfaz expresa comportamiento y se implementa implícitamente.
type Notifier interface{ Send(string) string }
type ConsoleNotifier struct{}

func (ConsoleNotifier) Send(message string) string { return "Notice: " + message }

// Los campos en minúscula son privados para el paquete, no privados por instancia.
type Task struct {
	title     string
	completed bool
}

func (task *Task) Complete() { task.completed = true }

// Composición: el servicio contiene una interfaz, no hereda una clase base.
type TaskService struct{ notifier Notifier }

func (service TaskService) Complete(task *Task) string {
	task.Complete()
	return service.notifier.Send(task.title)
}
func main() {
	task := Task{title: "Learn composition"}
	service := TaskService{notifier: ConsoleNotifier{}}
	fmt.Println(service.Complete(&task), task.completed)
}
```

## Practica

Añade una segunda implementación del contrato sin modificar el consumidor. Compara esa solución con una función que transforme datos explícitos; describe qué invariantes protege cada diseño.

[README](../../README.md) · [Guía de ejecución](../../GUIA_EJECUCION.md)
