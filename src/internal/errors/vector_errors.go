package errors

import "fmt"

// DimensionMismatchError occurs when vector dimensions don't match
type DimensionMismatchError struct {
	LeftDims, RightDims int
}

func (e *DimensionMismatchError) Error() string {
	return fmt.Sprintf("dimension mismatch: left has %d dimensions, right has %d dimensions", e.LeftDims, e.RightDims)
}

// IndexOutOfBoundsError occurs when accessing an invalid index
type IndexOutOfBoundsError struct {
	Index, MaxIndex int
}

func (e *IndexOutOfBoundsError) Error() string {
	return fmt.Sprintf("index %d out of bounds [0, %d)", e.Index, e.MaxIndex)
}

// TooManyOperationsError occurs when there are too many operations
type TooManyOperationsError struct {
	OperationCount int
}

func (e *TooManyOperationsError) Error() string {
	return fmt.Sprintf("too many operations (%d). Call GetRaw() to materialize result", e.OperationCount)
}

// InvalidVectorError occurs when a vector is invalid
type InvalidVectorError struct {
	Message string
}

func (e *InvalidVectorError) Error() string {
	return fmt.Sprintf("invalid vector: %s", e.Message)
}

// NewDimensionMismatchError creates a new DimensionMismatchError
func NewDimensionMismatchError(leftDims, rightDims int) *DimensionMismatchError {
	return &DimensionMismatchError{
		LeftDims:  leftDims,
		RightDims: rightDims,
	}
}

// NewIndexOutOfBoundsError creates a new IndexOutOfBoundsError
func NewIndexOutOfBoundsError(index, maxIndex int) *IndexOutOfBoundsError {
	return &IndexOutOfBoundsError{
		Index:    index,
		MaxIndex: maxIndex,
	}
}

// NewTooManyOperationsError creates a new TooManyOperationsError
func NewTooManyOperationsError(operationCount int) *TooManyOperationsError {
	return &TooManyOperationsError{
		OperationCount: operationCount,
	}
}

// NewInvalidVectorError creates a new InvalidVectorError
func NewInvalidVectorError(message string) *InvalidVectorError {
	return &InvalidVectorError{
		Message: message,
	}
}
