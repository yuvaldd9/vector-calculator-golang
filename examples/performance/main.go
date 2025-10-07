package main

import (
	"fmt"
	"time"
	"vector-calculator/src/pkg/vectorcalc"
)

func main() {
	vc := vectorcalc.NewVectorCalc()

	fmt.Println("=== Performance Demo ===")

	// Create large vectors
	size := 1000000
	v1 := vc.NewVector(make([]float64, size))
	v2 := vc.NewVector(make([]float64, size))
	v3 := vc.NewVector(make([]float64, size))

	// Initialize with some values
	for i := 0; i < size; i++ {
		v1.Data()[i] = float64(i)
		v2.Data()[i] = float64(i * 2)
		v3.Data()[i] = float64(i * 3)
	}

	fmt.Printf("Created vectors with %d elements\n", size)

	// Test chaining operations
	fmt.Println("\nTesting chaining operations...")

	start := time.Now()

	// Chain: (v1 + v2) * v3
	result1, err := vc.Add(v1, v2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	result2, err := vc.Multiply(result1, v3)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	chainTime := time.Since(start)
	fmt.Printf("Chain creation time: %v\n", chainTime)

	// Test lazy evaluation - only compute a few elements
	fmt.Println("\nTesting lazy evaluation...")

	start = time.Now()

	// Access only first 10 elements
	for i := 0; i < 10; i++ {
		val, err := result2.Get(i)
		if err != nil {
			fmt.Printf("Error at index %d: %v\n", i, err)
			continue
		}
		fmt.Printf("result2[%d] = %f\n", i, val)
	}

	lazyTime := time.Since(start)
	fmt.Printf("Lazy evaluation time (10 elements): %v\n", lazyTime)

	// Test materialization
	fmt.Println("\nTesting materialization...")

	start = time.Now()

	raw := result2.GetRaw()

	materializeTime := time.Since(start)
	fmt.Printf("Materialization time: %v\n", materializeTime)

	// Verify results
	fmt.Printf("Materialized vector length: %d\n", len(raw.ToSlice()))
	fmt.Printf("First 5 elements: %v\n", raw.ToSlice()[:5])

	// Test operation count
	fmt.Printf("\nOperation count: %d\n", result2.OperationCount())
	fmt.Printf("Performance warning: %v\n", result2.IsPerformanceWarning())
}
