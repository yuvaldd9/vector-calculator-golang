package vectorcalc

import (
	"testing"
)

func TestNewVectorCalc(t *testing.T) {
	vc := NewVectorCalc()
	if vc == nil {
		t.Error("Expected non-nil VectorCalc")
	}
}

func TestNewVector(t *testing.T) {
	vc := NewVectorCalc()

	data := []float64{1.0, 2.0, 3.0}
	vec := vc.NewVector(data)

	if vec.Dims() != 3 {
		t.Errorf("Expected 3 dimensions, got %d", vec.Dims())
	}

	for i, expected := range data {
		val, err := vec.Get(i)
		if err != nil {
			t.Fatalf("Unexpected error at index %d: %v", i, err)
		}
		if val != expected {
			t.Errorf("Expected %f at index %d, got %f", expected, i, val)
		}
	}
}

func TestAdd(t *testing.T) {
	vc := NewVectorCalc()

	v1 := vc.NewVector([]float64{1.0, 2.0, 3.0})
	v2 := vc.NewVector([]float64{4.0, 5.0, 6.0})

	result, err := vc.Add(v1, v2)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expected := []float64{5.0, 7.0, 9.0}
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

func TestSubtract(t *testing.T) {
	vc := NewVectorCalc()

	v1 := vc.NewVector([]float64{5.0, 3.0, 1.0})
	v2 := vc.NewVector([]float64{2.0, 1.0, 0.0})

	result, err := vc.Subtract(v1, v2)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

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
	vc := NewVectorCalc()

	v1 := vc.NewVector([]float64{2.0, 3.0, 4.0})
	v2 := vc.NewVector([]float64{1.0, 2.0, 3.0})

	result, err := vc.Multiply(v1, v2)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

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
	vc := NewVectorCalc()

	v1 := vc.NewVector([]float64{1.0, 2.0, 3.0})
	scalar := 2.5

	result, err := vc.ScalarMultiply(v1, scalar)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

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

func TestChainingOperations(t *testing.T) {
	vc := NewVectorCalc()

	v1 := vc.NewVector([]float64{1.0, 2.0, 3.0})
	v2 := vc.NewVector([]float64{4.0, 5.0, 6.0})
	v3 := vc.NewVector([]float64{2.0, 2.0, 2.0})

	// Chain: (v1 + v2) * v3
	r1, err := vc.Add(v1, v2)
	if err != nil {
		t.Fatalf("Unexpected error in first operation: %v", err)
	}

	r2, err := vc.Multiply(r1, v3)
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
