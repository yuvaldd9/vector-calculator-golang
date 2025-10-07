package models

import (
	"testing"
)

func TestOperationTypeApply(t *testing.T) {
	tests := []struct {
		op       OperationType
		left     float64
		right    float64
		expected float64
	}{
		{AddOp, 2.0, 3.0, 5.0},
		{SubOp, 5.0, 2.0, 3.0},
		{MultOp, 2.0, 3.0, 6.0},
		{ScalarMultOp, 2.0, 3.0, 6.0},
	}

	for _, test := range tests {
		result := test.op.Apply(test.left, test.right)
		if result != test.expected {
			t.Errorf("Operation %s: expected %f, got %f", test.op.String(), test.expected, result)
		}
	}
}

func TestOperationTypeString(t *testing.T) {
	tests := []struct {
		op       OperationType
		expected string
	}{
		{AddOp, "+"},
		{SubOp, "-"},
		{MultOp, "*"},
		{ScalarMultOp, "*"},
	}

	for _, test := range tests {
		result := test.op.String()
		if result != test.expected {
			t.Errorf("Expected %s, got %s", test.expected, result)
		}
	}
}

func TestNewVector(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0}
	vec := NewVector(data)

	if vec.Dims() != 3 {
		t.Errorf("Expected 3 dimensions, got %d", vec.Dims())
	}

	if len(vec.Data()) != 3 {
		t.Errorf("Expected data length 3, got %d", len(vec.Data()))
	}
}

func TestSimpleVectorAt(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0}
	vec := NewVector(data)

	// Test valid indices
	for i, expected := range data {
		result, err := vec.At(i)
		if err != nil {
			t.Errorf("Unexpected error at index %d: %v", i, err)
		}
		if result != expected {
			t.Errorf("Expected %f at index %d, got %f", expected, i, result)
		}
	}

	// Test invalid indices
	_, err := vec.At(-1)
	if err == nil {
		t.Error("Expected error for negative index")
	}

	_, err = vec.At(3)
	if err == nil {
		t.Error("Expected error for index out of bounds")
	}
}

func TestSimpleVectorToSlice(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0}
	vec := NewVector(data)

	slice := vec.ToSlice()

	// Check that it's a copy
	if &slice[0] == &data[0] {
		t.Error("ToSlice should return a copy, not the original slice")
	}

	// Check values
	for i, expected := range data {
		if slice[i] != expected {
			t.Errorf("Expected %f at index %d, got %f", expected, i, slice[i])
		}
	}
}
