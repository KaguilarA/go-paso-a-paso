// ES: OOP y composición — oop_composition.md
// EN: OOP and composition — oop_composition.en.md

package main

import "fmt"

// ES: Una interfaz expresa comportamiento y se implementa implícitamente.
// EN: An interface expresses behavior and is implemented implicitly.
type Notifier interface{ Send(string) string }
type ConsoleNotifier struct{}

func (ConsoleNotifier) Send(message string) string { return "Notice: " + message }

// ES: Los campos en minúscula son privados para el paquete, no privados por instancia.
// EN: Lowercase fields are package-private, not private per instance.
type Task struct {
	title     string
	completed bool
}

func (task *Task) Complete() { task.completed = true }

// ES: Composición: el servicio contiene una interfaz, no hereda una clase base.
// EN: Composition: the service holds an interface rather than inheriting a base class.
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
