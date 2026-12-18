// ES: Cambiar el notifier demuestra polimorfismo sin herencia.
// EN: Replacing the notifier demonstrates polymorphism without inheritance.
package main

import "testing"

type fakeNotifier struct{}

func (fakeNotifier) Send(message string) string { return "fake:" + message }
func TestServiceUsesInjectedNotifier(t *testing.T) {
	task := Task{title: "Go"}
	result := (TaskService{notifier: fakeNotifier{}}).Complete(&task)
	if result != "fake:Go" || !task.completed {
		t.Fatal(result, task.completed)
	}
}
