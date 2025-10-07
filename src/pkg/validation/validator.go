package validation

import (
	"vector-calculator/src/internal/errors"
	"vector-calculator/src/internal/models"
)

// Validator provides validation functions for vectors
type Validator struct{}

// NewValidator creates a new Validator
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateDimensions checks if two vectors have the same dimensions
func (v *Validator) ValidateDimensions(left, right models.Vector) error {
	if left == nil {
		return errors.NewInvalidVectorError("left vector cannot be nil")
	}
	if right == nil {
		return errors.NewInvalidVectorError("right vector cannot be nil")
	}

	if left.Dims() != right.Dims() {
		return errors.NewDimensionMismatchError(left.Dims(), right.Dims())
	}

	return nil
}

// ValidateIndex checks if an index is valid for a vector
func (v *Validator) ValidateIndex(vector models.Vector, index int) error {
	if vector == nil {
		return errors.NewInvalidVectorError("vector cannot be nil")
	}

	if index < 0 || index >= vector.Dims() {
		return errors.NewIndexOutOfBoundsError(index, vector.Dims())
	}

	return nil
}

// ValidateVector checks if a vector is valid
func (v *Validator) ValidateVector(vector models.Vector) error {
	if vector == nil {
		return errors.NewInvalidVectorError("vector cannot be nil")
	}

	if vector.Dims() <= 0 {
		return errors.NewInvalidVectorError("vector must have at least one dimension")
	}

	return nil
}

// ValidateOperationCount checks if the operation count is within limits
func (v *Validator) ValidateOperationCount(operationCount int) error {
	if operationCount > models.MAX_OPERATIONS {
		return errors.NewTooManyOperationsError(operationCount)
	}

	return nil
}
