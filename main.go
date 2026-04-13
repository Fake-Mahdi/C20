package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Fake-Mahdi/C20/calc"
)

func main() {
	fmt.Println("╔══════════════════════════╗")
	fmt.Println("║   C20  Calculator  v1.0  ║")
	fmt.Println("╚══════════════════════════╝")
	fmt.Println("Operators: + - * /   |  'quit' to exit\n")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("▶ ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "quit" || line == "exit" {
			fmt.Println("Bye!")
			return
		}

		parts := strings.Fields(line)
		if len(parts) != 3 {
			fmt.Println("Usage: <number> <operator> <number>")
			continue
		}

		a, err1 := strconv.ParseFloat(parts[0], 64)
		b, err2 := strconv.ParseFloat(parts[2], 64)
		if err1 != nil || err2 != nil {
			fmt.Println("Error: operands must be numbers")
			continue
		}

		result, err := calc.Compute(a, parts[1], b)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Printf("= %g\n", result)
	}
}
