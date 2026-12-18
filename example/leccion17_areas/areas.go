// ES: Áreas con menú y validación — areas.md
// EN: Areas with a menu and validation — areas.en.md

package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// ES: Funciones puras: reciben metros y devuelven metros cuadrados.
// EN: Pure functions: accept meters and return square meters.
func squareArea(side float64) float64             { return side * side }
func triangleArea(base, height float64) float64   { return base * height / 2 }
func circleArea(radius float64) float64           { return math.Pi * radius * radius }
func rectangleArea(width, height float64) float64 { return width * height }

// ES: ParseFloat convierte texto; comprobar err no basta: NaN e infinito también son floats.
// EN: ParseFloat converts text; checking err is insufficient: NaN and infinity are floats too.
func parsePositive(text string) (float64, error) {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return 0, fmt.Errorf("positive finite number required / se requiere número positivo y finito")
	}
	return value, nil
}

// ES: Scanner conserva el estado de lectura; io.Writer permite salida real o simulada.
// EN: Scanner keeps reading state; io.Writer allows real or simulated output.
func readLine(scanner *bufio.Scanner, output io.Writer, prompt string) (string, error) {
	if _, err := fmt.Fprint(output, prompt); err != nil {
		return "", err
	}
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(scanner.Text()), nil
}
func readPositive(scanner *bufio.Scanner, output io.Writer, prompt string) (float64, error) {
	for {
		text, err := readLine(scanner, output, prompt)
		if err != nil {
			return 0, err
		}
		value, err := parsePositive(text)
		if err == nil {
			return value, nil
		}
		if _, err := fmt.Fprintln(output, "Invalid number / Número inválido: use a positive finite number / usa un positivo finito."); err != nil {
			return 0, err
		}
	}
}
func run(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)
	if _, err := fmt.Fprintln(output, "1. Cuadrado / Square\n2. Triángulo / Triangle\n3. Círculo / Circle\n4. Rectángulo / Rectangle"); err != nil {
		return err
	}
	choice := ""
	for {
		line, err := readLine(scanner, output, "Opción / Choice (1-4): ")
		if err != nil {
			return err
		}
		if line == "1" || line == "2" || line == "3" || line == "4" {
			choice = line
			break
		}
		if _, err := fmt.Fprintln(output, "Invalid choice / Opción inválida: 1, 2, 3, 4."); err != nil {
			return err
		}
	}
	for {
		name, firstPrompt := "", ""
		secondPrompt := ""
		// ES: switch define las preguntas; las figuras de dos dimensiones piden otra medida.
		// EN: switch defines prompts; two-dimensional inputs request a second measurement.
		switch choice {
		case "1":
			name, firstPrompt = "Cuadrado / Square", "Lado / Side (m): "
		case "2":
			name, firstPrompt, secondPrompt = "Triángulo / Triangle", "Base (m): ", "Altura perpendicular / Perpendicular height (m): "
		case "3":
			name, firstPrompt = "Círculo / Circle", "Radio / Radius (m): "
		case "4":
			name, firstPrompt, secondPrompt = "Rectángulo / Rectangle", "Ancho / Width (m): ", "Altura / Height (m): "
		}
		first, err := readPositive(scanner, output, firstPrompt)
		if err != nil {
			return err
		}
		second := 0.0
		if secondPrompt != "" {
			second, err = readPositive(scanner, output, secondPrompt)
			if err != nil {
				return err
			}
		}
		area := 0.0
		switch choice {
		case "1":
			area = squareArea(first)
		case "2":
			area = triangleArea(first, second)
		case "3":
			area = circleArea(first)
		case "4":
			area = rectangleArea(first, second)
		}
		// ES: Verificamos también el resultado para detectar límites de float64.
		// EN: Also check the result to detect float64 range limits.
		if math.IsNaN(area) || math.IsInf(area, 0) || area <= 0 {
			if _, err := fmt.Fprintln(output, "Area out of range / Área fuera de rango; enter other dimensions / introduce otras medidas."); err != nil {
				return err
			}
			continue
		}
		_, err = fmt.Fprintf(output, "%s: %.2f m²\n", name, area)
		return err
	}
}
func main() {
	// ES: Un error de entrada/salida termina con código distinto de cero.
	// EN: An input/output error terminates with a nonzero exit code.
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
