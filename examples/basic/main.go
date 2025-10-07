package main

import (
	"fmt"
	"vector-calculator/src/pkg/vectorcalc"
)

func main() {
	// Create a new vector calculator
	vc := vectorcalc.NewVectorCalc()

	// Create some vectors
	v1 := vc.NewVector([]float64{1.0, 2.0, 3.0})
	v2 := vc.NewVector([]float64{4.0, 5.0, 6.0})
	v3 := vc.NewVector([]float64{2.0, 2.0, 2.0})

	fmt.Println("=== Basic Vector Operations ===")

	// Addition
	result1, err := vc.Add(v1, v2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("v1 + v2 = %v\n", result1.ToSlice())

	// Subtraction
	result2, err := vc.Subtract(v1, v2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("v1 - v2 = %v\n", result2.ToSlice())

	// Multiplication
	result3, err := vc.Multiply(v1, v2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("v1 * v2 = %v\n", result3.ToSlice())

	// Scalar multiplication
	result4, err := vc.ScalarMultiply(v1, 2.5)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("v1 * 2.5 = %v\n", result4.ToSlice())

	fmt.Println("\n=== Chaining Operations ===")

	// Chain operations: (v1 + v2) * v3
	chain1, err := vc.Add(v1, v2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	chain2, err := vc.Multiply(chain1, v3)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("(v1 + v2) * v3 = %v\n", chain2.ToSlice())

	// More complex chaining: ((v1 + v2) * v3) - v1
	chain3, err := vc.Subtract(chain2, v1)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("((v1 + v2) * v3) - v1 = %v\n", chain3.ToSlice())

	fmt.Println("\n=== Lazy Evaluation ===")

	// Demonstrate lazy evaluation - only compute when needed
	fmt.Printf("Accessing individual elements:\n")
	for i := 0; i < chain3.Dims(); i++ {
		val, err := chain3.Get(i)
		if err != nil {
			fmt.Printf("Error at index %d: %v\n", i, err)
			continue
		}
		fmt.Printf("  chain3[%d] = %f\n", i, val)
	}
}
