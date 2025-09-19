package main

import (
	"fmt"
	"math"
)

// factorial calculates n! (n factorial).
// It returns a float64 to prevent overflow with larger numbers and to allow for floating-point division.
func factorial(n int) float64 {
	if n < 0 {
		// Factorial is not defined for negative numbers.
		return 0
	}
	if n == 0 {
		return 1
	}
	result := 1.0
	for i := 1; i <= n; i++ {
		result *= float64(i)
	}
	return result
}

// CalculateFactorialFormula calculates the result of the formula f(n) = ceil(n! / 2^n).
func CalculateFactorialFormula(n int) int {
	// Step 1: Calculate n!
	factN := factorial(n)

	// Step 2: Calculate 2^n
	pow2N := math.Pow(2, float64(n))
    
    // Handle division by zero case, although 2^n is never zero for non-negative n.
    if pow2N == 0 {
        return 0 
    }

	// Step 3: Perform the division
	divisionResult := factN / pow2N

	// Step 4: Round the result up to the nearest integer (ceiling)
	ceilResult := math.Ceil(divisionResult)

	// Step 5: Convert the float64 result to an int and return
	return int(ceilResult)
}

func main() {
	// --- Test Cases ---
	
	// Example 1: n = 5
	// 5! = 120
	// 2^5 = 32
	// 120 / 32 = 3.75
	// ceil(3.75) = 4
	fmt.Printf("Result for n=5: %d\n", CalculateFactorialFormula(5)) // Expected: 4

	// Example 2: n = 0
	// 0! = 1
	// 2^0 = 1
	// 1 / 1 = 1
	// ceil(1) = 1
	fmt.Printf("Result for n=0: %d\n", CalculateFactorialFormula(0)) // Expected: 1
    
    // Example 3: n = 4
	// 4! = 24
	// 2^4 = 16
	// 24 / 16 = 1.5
	// ceil(1.5) = 2
    fmt.Printf("Result for n=4: %d\n", CalculateFactorialFormula(4)) // Expected: 2
}