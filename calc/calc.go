package calc

import "fmt"

// Compute performs basic arithmetic between two floats.
func Compute(a float64, op string, b float64) (float64, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		// BUG: missing division-by-zero guard
		return a / b, nil
	default:
		return 0, fmt.Errorf("unknown operator: %q", op)
	}
}
