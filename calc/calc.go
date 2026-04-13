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
		if b == 0 {
			return 0, fmt.Errorf("division by zero is undefined")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("unknown operator: %q", op)
	}
}
