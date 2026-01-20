package packmath

import "fmt"

// Add adds two numbers
func Add(a, b float64) float64 {
	return a + b
}

// Subtract subtracts b from a
func Subtract(a, b float64) float64 {
	return a - b
}

// Multiply multiplies two numbers
func Multiply(a, b float64) float64 {
	return a * b
}

// Divide divides a by b
// Note: caller should ensure b != 0
func Divide(a, b float64) float64 {
	return a / b
}

func Run(operandA, operandB float64) {
	fmt.Printf("Add: %.2f + %.2f = %.2f\n", operandA, operandB, Add(operandA, operandB))
	fmt.Printf("Subtract: %.2f - %.2f = %.2f\n", operandA, operandB, Subtract(operandA, operandB))
	fmt.Printf("Multiply: %.2f * %.2f = %.2f\n", operandA, operandB, Multiply(operandA, operandB))
	fmt.Printf("Divide: %.2f / %.2f = %.2f\n", operandA, operandB, Divide(operandA, operandB))
}
