// ES: Archivos y JSON — files.md
// EN: Files and JSON — files.en.md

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
	// ES: La limpieza afecta únicamente al directorio temporal recién creado.
	// EN: Cleanup affects only the newly created temporary directory.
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
