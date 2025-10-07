package calculator

import (
	"testing"
	"vector-calculator/src/internal/errors"
	"vector-calculator/src/internal/models"
)

func TestNewVectorCalculator(t *testing.T) {
	calc := NewVectorCalculator()
	if calc == nil {
		t.Error("Expected non-nil calculator")
	}
}

func TestAdd(t *testing.T) {
	calc := NewVectorCalculator()

	// Test basic addition
	v1 := models.NewVector([]float64{1.0, 2.0, 3.0})
	v2 := models.NewVector([]float64{4.0, 5.0, 6.0})

	result, err := calc.Add(v1, v2)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if result.Dims() != 3 {
		t.Errorf("Expected 3 dimensions, got %d", result.Dims())
	}

	// Test values
	for i := 0; i < 3; i++ {
		val, err := result.Get(i)
		if err != nil {
			t.Fatalf("Unexpected error at index %d: %v", i, err)
		}
		expected := float64(i+1) + float64(i+4)
		if val != expected {
			t.Errorf("Expected %f at index %d, got %f", expected, i, val)
		}
	}
}

func TestAddDimensionMismatch(t *testing.T) {
	calc := NewVectorCalculator()

	v1 := models.NewVector([]float64{1.0, 2.0})
	v2 := models.NewVector([]float64{1.0, 2.0, 3.0})

	_, err := calc.Add(v1, v2)
	if err == nil {
		t.Error("Expected dimension mismatch error")
	}

	if _, ok := err.(*errors.DimensionMismatchError); !ok {
		t.Errorf("Expected DimensionMismatchError, got %T", err)
	}
}

func TestAddNilVectors(t *testing.T) {
	calc := NewVectorCalculator()

	// Test nil left vector
	_, err := calc.Add(nil, models.NewVector([]float64{1.0, 2.0}))
	if err == nil {
		t.Error("Expected error for nil left vector")
	}

	// Test nil right vector
	_, err = calc.Add(models.NewVector([]float64{1.0, 2.0}), nil)
	if err == nil {
		t.Error("Expected error for nil right vector")
	}
}

func TestSubtract(t *testing.T) {
	calc := NewVectorCalculator()

	v1 := models.NewVector([]float64{5.0, 3.0, 1.0})
	v2 := models.NewVector([]float64{2.0, 1.0, 0.0})

	result, err := calc.Subtract(v1, v2)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Test values
	expected := []float64{3.0, 2.0, 1.0}
	for i, exp := range expected {
		val, err := result.Get(i)
		if err != nil {
			t.Fatalf("Unexpected error at index %d: %v", i, err)
		}
		if val != exp {
			t.Errorf("Expected %f at index %d, got %f", exp, i, val)
		}
	}
}

func TestMultiply(t *testing.T) {
	calc := NewVectorCalculator()

	v1 := models.NewVector([]float64{2.0, 3.0, 4.0})
	v2 := models.NewVector([]float64{1.0, 2.0, 3.0})

	result, err := calc.Multiply(v1, v2)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Test values
	expected := []float64{2.0, 6.0, 12.0}
	for i, exp := range expected {
		val, err := result.Get(i)
		if err != nil {
			t.Fatalf("Unexpected error at index %d: %v", i, err)
		}
		if val != exp {
			t.Errorf("Expected %f at index %d, got %f", exp, i, val)
		}
	}
}

func TestScalarMultiply(t *testing.T) {
	calc := NewVectorCalculator()

	v1 := models.NewVector([]float64{1.0, 2.0, 3.0})
	scalar := 2.5

	result, err := calc.ScalarMultiply(v1, scalar)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Test values
	expected := []float64{2.5, 5.0, 7.5}
	for i, exp := range expected {
		val, err := result.Get(i)
		if err != nil {
			t.Fatalf("Unexpected error at index %d: %v", i, err)
		}
		if val != exp {
			t.Errorf("Expected %f at index %d, got %f", exp, i, val)
		}
	}
}

func TestScalarMultiplyNilVector(t *testing.T) {
	calc := NewVectorCalculator()

	_, err := calc.ScalarMultiply(nil, 2.0)
	if err == nil {
		t.Error("Expected error for nil vector")
	}

	if _, ok := err.(*errors.InvalidVectorError); !ok {
		t.Errorf("Expected InvalidVectorError, got %T", err)
	}
}

func TestChainingOperations(t *testing.T) {
	calc := NewVectorCalculator()

	v1 := models.NewVector([]float64{1.0, 2.0, 3.0})
	v2 := models.NewVector([]float64{4.0, 5.0, 6.0})
	v3 := models.NewVector([]float64{2.0, 2.0, 2.0})

	// Chain: (v1 + v2) * v3
	r1, err := calc.Add(v1, v2)
	if err != nil {
		t.Fatalf("Unexpected error in first operation: %v", err)
	}

	r2, err := calc.Multiply(r1, v3)
	if err != nil {
		t.Fatalf("Unexpected error in second operation: %v", err)
	}

	// Test values: ((1+4)*2, (2+5)*2, (3+6)*2) = (10, 14, 18)
	expected := []float64{10.0, 14.0, 18.0}
	for i, exp := range expected {
		val, err := r2.Get(i)
		if err != nil {
			t.Fatalf("Unexpected error at index %d: %v", i, err)
		}
		if val != exp {
			t.Errorf("Expected %f at index %d, got %f", exp, i, val)
		}
	}
}
