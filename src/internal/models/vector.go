package models

import (
	"fmt"
)

// Vector interface defines the contract for vector operations
type Vector interface {
	At(index int) (float64, error)
	Get(index int) (float64, error)
	Dims() int
	ToSlice() []float64
}

// SimpleVector represents a basic vector with data storage
type SimpleVector struct {
	data []float64
	dims int
}

// NewVector creates a new SimpleVector from a slice of float64
func NewVector(data []float64) *SimpleVector {
	return &SimpleVector{
		data: data,
		dims: len(data),
	}
}

// At returns the value at the specified index
func (v *SimpleVector) At(index int) (float64, error) {
	if index < 0 || index >= v.dims {
		return 0, fmt.Errorf("index %d out of bounds [0, %d)", index, v.dims)
	}
	return v.data[index], nil
}

// Get is an alias for At, provided to satisfy the Vector interface
// For ResultVector it implements concurrent evaluation
func (v *SimpleVector) Get(index int) (float64, error) {
	return v.At(index)
}

// Dims returns the number of dimensions
func (v *SimpleVector) Dims() int {
	return v.dims
}

// ToSlice returns a copy of the underlying data slice
func (v *SimpleVector) ToSlice() []float64 {
	result := make([]float64, len(v.data))
	copy(result, v.data)
	return result
}

// Data returns a reference to the underlying data (for internal use)
func (v *SimpleVector) Data() []float64 {
	return v.data
}
