package benchmarks

import (
	"testing"
	"vector-calculator/src/pkg/vectorcalc"
)

func BenchmarkBasicOperations(b *testing.B) {
	vc := vectorcalc.NewVectorCalc()

	// Create test vectors
	v1 := vc.NewVector([]float64{1.0, 2.0, 3.0, 4.0, 5.0})
	v2 := vc.NewVector([]float64{6.0, 7.0, 8.0, 9.0, 10.0})

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Test addition
		result, err := vc.Add(v1, v2)
		if err != nil {
			b.Fatalf("Unexpected error: %v", err)
		}

		// Access all elements to ensure computation
		for j := 0; j < result.Dims(); j++ {
			_, err := result.Get(j)
			if err != nil {
				b.Fatalf("Unexpected error at index %d: %v", j, err)
			}
		}
	}
}

func BenchmarkChainingOperations(b *testing.B) {
	vc := vectorcalc.NewVectorCalc()

	// Create test vectors
	v1 := vc.NewVector([]float64{1.0, 2.0, 3.0, 4.0, 5.0})
	v2 := vc.NewVector([]float64{6.0, 7.0, 8.0, 9.0, 10.0})
	v3 := vc.NewVector([]float64{2.0, 2.0, 2.0, 2.0, 2.0})

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Chain: (v1 + v2) * v3
		result1, err := vc.Add(v1, v2)
		if err != nil {
			b.Fatalf("Unexpected error: %v", err)
		}

		result2, err := vc.Multiply(result1, v3)
		if err != nil {
			b.Fatalf("Unexpected error: %v", err)
		}

		// Access all elements
		for j := 0; j < result2.Dims(); j++ {
			_, err := result2.Get(j)
			if err != nil {
				b.Fatalf("Unexpected error at index %d: %v", j, err)
			}
		}
	}
}

func BenchmarkLargeVectors(b *testing.B) {
	vc := vectorcalc.NewVectorCalc()

	// Create large vectors
	size := 10000
	v1 := vc.NewVector(make([]float64, size))
	v2 := vc.NewVector(make([]float64, size))

	// Initialize with values
	for i := 0; i < size; i++ {
		v1.Data()[i] = float64(i)
		v2.Data()[i] = float64(i * 2)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		result, err := vc.Add(v1, v2)
		if err != nil {
			b.Fatalf("Unexpected error: %v", err)
		}

		// Access only first 100 elements to test lazy evaluation
		for j := 0; j < 100; j++ {
			_, err := result.Get(j)
			if err != nil {
				b.Fatalf("Unexpected error at index %d: %v", j, err)
			}
		}
	}
}

func BenchmarkScalarMultiplication(b *testing.B) {
	vc := vectorcalc.NewVectorCalc()

	v1 := vc.NewVector([]float64{1.0, 2.0, 3.0, 4.0, 5.0})
	scalar := 2.5

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		result, err := vc.ScalarMultiply(v1, scalar)
		if err != nil {
			b.Fatalf("Unexpected error: %v", err)
		}

		// Access all elements
		for j := 0; j < result.Dims(); j++ {
			_, err := result.At(j)
			if err != nil {
				b.Fatalf("Unexpected error at index %d: %v", j, err)
			}
		}
	}
}

func BenchmarkMaterialization(b *testing.B) {
	vc := vectorcalc.NewVectorCalc()

	// Create vectors for chaining
	v1 := vc.NewVector([]float64{1.0, 2.0, 3.0, 4.0, 5.0})
	v2 := vc.NewVector([]float64{6.0, 7.0, 8.0, 9.0, 10.0})
	v3 := vc.NewVector([]float64{2.0, 2.0, 2.0, 2.0, 2.0})

	// Create a chained result
	result1, _ := vc.Add(v1, v2)
	result2, _ := vc.Multiply(result1, v3)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		raw := result2.GetRaw()
		_ = raw.ToSlice() // Ensure materialization
	}
}
