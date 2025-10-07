package vectorcalc

import (
	"vector-calculator/src/internal/calculator"
	"vector-calculator/src/internal/models"
)

// VectorCalc provides the public API for vector operations
type VectorCalc struct {
	calculator *calculator.VectorCalculator
}

// NewVectorCalc creates a new VectorCalc instance
func NewVectorCalc() *VectorCalc {
	return &VectorCalc{
		calculator: calculator.NewVectorCalculator(),
	}
}

// NewVector creates a new vector from a slice of float64
func (vc *VectorCalc) NewVector(data []float64) *models.SimpleVector {
	return models.NewVector(data)
}

// Add adds two vectors
func (vc *VectorCalc) Add(left, right models.Vector) (*models.ResultVector, error) {
	return vc.calculator.Add(left, right)
}

// Subtract subtracts two vectors
func (vc *VectorCalc) Subtract(left, right models.Vector) (*models.ResultVector, error) {
	return vc.calculator.Subtract(left, right)
}

// Multiply multiplies two vectors
func (vc *VectorCalc) Multiply(left, right models.Vector) (*models.ResultVector, error) {
	return vc.calculator.Multiply(left, right)
}

// ScalarMultiply multiplies a vector by a scalar
func (vc *VectorCalc) ScalarMultiply(vector models.Vector, scalar float64) (*models.ResultVector, error) {
	return vc.calculator.ScalarMultiply(vector, scalar)
}
