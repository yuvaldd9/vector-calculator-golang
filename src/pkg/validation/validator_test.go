package validation

import (
	"testing"
	"vector-calculator/src/internal/errors"
	"vector-calculator/src/internal/models"
)

func TestNewValidator(t *testing.T) {
	validator := NewValidator()
	if validator == nil {
		t.Error("Expected non-nil validator")
	}
}

func TestValidateDimensions(t *testing.T) {
	validator := NewValidator()

	v1 := models.NewVector([]float64{1.0, 2.0, 3.0})
	v2 := models.NewVector([]float64{4.0, 5.0, 6.0})
	v3 := models.NewVector([]float64{7.0, 8.0})

	// Test valid dimensions
	err := validator.ValidateDimensions(v1, v2)
	if err != nil {
		t.Errorf("Unexpected error for valid dimensions: %v", err)
	}

	// Test invalid dimensions
	err = validator.ValidateDimensions(v1, v3)
	if err == nil {
		t.Error("Expected error for invalid dimensions")
	}
	if _, ok := err.(*errors.DimensionMismatchError); !ok {
		t.Errorf("Expected DimensionMismatchError, got %T", err)
	}

	// Test nil vectors
	err = validator.ValidateDimensions(nil, v2)
	if err == nil {
		t.Error("Expected error for nil left vector")
	}

	err = validator.ValidateDimensions(v1, nil)
	if err == nil {
		t.Error("Expected error for nil right vector")
	}
}

func TestValidateIndex(t *testing.T) {
	validator := NewValidator()

	v := models.NewVector([]float64{1.0, 2.0, 3.0})

	// Test valid indices
	for i := 0; i < 3; i++ {
		err := validator.ValidateIndex(v, i)
		if err != nil {
			t.Errorf("Unexpected error for valid index %d: %v", i, err)
		}
	}

	// Test invalid indices
	err := validator.ValidateIndex(v, -1)
	if err == nil {
		t.Error("Expected error for negative index")
	}

	err = validator.ValidateIndex(v, 3)
	if err == nil {
		t.Error("Expected error for index out of bounds")
	}

	// Test nil vector
	err = validator.ValidateIndex(nil, 0)
	if err == nil {
		t.Error("Expected error for nil vector")
	}
}

func TestValidateVector(t *testing.T) {
	validator := NewValidator()

	// Test valid vector
	v := models.NewVector([]float64{1.0, 2.0, 3.0})
	err := validator.ValidateVector(v)
	if err != nil {
		t.Errorf("Unexpected error for valid vector: %v", err)
	}

	// Test nil vector
	err = validator.ValidateVector(nil)
	if err == nil {
		t.Error("Expected error for nil vector")
	}

	// Test empty vector
	empty := models.NewVector([]float64{})
	err = validator.ValidateVector(empty)
	if err == nil {
		t.Error("Expected error for empty vector")
	}
}

func TestValidateOperationCount(t *testing.T) {
	validator := NewValidator()

	// Test valid operation count
	err := validator.ValidateOperationCount(500)
	if err != nil {
		t.Errorf("Unexpected error for valid operation count: %v", err)
	}

	// Test invalid operation count
	err = validator.ValidateOperationCount(1500)
	if err == nil {
		t.Error("Expected error for too many operations")
	}
	if _, ok := err.(*errors.TooManyOperationsError); !ok {
		t.Errorf("Expected TooManyOperationsError, got %T", err)
	}
}
