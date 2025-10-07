package calculator

import (
	"log"
	"vector-calculator/src/internal/errors"
	"vector-calculator/src/internal/models"
)

// VectorCalculator provides vector operations
type VectorCalculator struct {
	// Stateless - can be used concurrently
}

// NewVectorCalculator creates a new VectorCalculator
func NewVectorCalculator() *VectorCalculator {
	return &VectorCalculator{}
}

// Add adds two vectors
func (c *VectorCalculator) Add(left, right models.Vector) (*models.ResultVector, error) {
	if err := c.validateDimensions(left, right); err != nil {
		return nil, err
	}

	leftResult := c.getResultVector(left)
	rightResult := c.getResultVector(right)

	operationCount := c.maxOperationCount(leftResult, rightResult) + 1

	// Performance warning
	if operationCount > models.PERFORMANCE_WARNING_THRESHOLD {
		log.Printf("WARNING: Vector has %d operations. Consider calling GetRaw() for better performance.", operationCount)
	}

	vectors := c.combineVectors(leftResult, rightResult)

	return models.NewResultVector(leftResult, rightResult, models.AddOp, vectors, operationCount), nil
}

// Subtract subtracts two vectors
func (c *VectorCalculator) Subtract(left, right models.Vector) (*models.ResultVector, error) {
	if err := c.validateDimensions(left, right); err != nil {
		return nil, err
	}

	leftResult := c.getResultVector(left)
	rightResult := c.getResultVector(right)

	operationCount := c.maxOperationCount(leftResult, rightResult) + 1

	// Performance warning
	if operationCount > models.PERFORMANCE_WARNING_THRESHOLD {
		log.Printf("WARNING: Vector has %d operations. Consider calling GetRaw() for better performance.", operationCount)
	}

	vectors := c.combineVectors(leftResult, rightResult)

	return models.NewResultVector(leftResult, rightResult, models.SubOp, vectors, operationCount), nil
}

// Multiply multiplies two vectors
func (c *VectorCalculator) Multiply(left, right models.Vector) (*models.ResultVector, error) {
	if err := c.validateDimensions(left, right); err != nil {
		return nil, err
	}

	leftResult := c.getResultVector(left)
	rightResult := c.getResultVector(right)

	operationCount := c.maxOperationCount(leftResult, rightResult) + 1

	// Performance warning
	if operationCount > models.PERFORMANCE_WARNING_THRESHOLD {
		log.Printf("WARNING: Vector has %d operations. Consider calling GetRaw() for better performance.", operationCount)
	}

	vectors := c.combineVectors(leftResult, rightResult)

	return models.NewResultVector(leftResult, rightResult, models.MultOp, vectors, operationCount), nil
}

// ScalarMultiply multiplies a vector by a scalar
func (c *VectorCalculator) ScalarMultiply(vector models.Vector, scalar float64) (*models.ResultVector, error) {
	if vector == nil {
		return nil, errors.NewInvalidVectorError("vector cannot be nil")
	}

	vectorResult := c.getResultVector(vector)

	// Create a scalar vector
	scalarData := make([]float64, vector.Dims())
	for i := range scalarData {
		scalarData[i] = scalar
	}
	scalarVector := models.NewVector(scalarData)

	operationCount := c.getOperationCount(vectorResult) + 1

	// Performance warning
	if operationCount > models.PERFORMANCE_WARNING_THRESHOLD {
		log.Printf("WARNING: Vector has %d operations. Consider calling GetRaw() for better performance.", operationCount)
	}

	vectors := c.getVectors(vectorResult)
	vectors = append(vectors, scalarVector)

	return models.NewResultVector(vectorResult, scalarVector, models.ScalarMultOp, vectors, operationCount), nil
}

// validateDimensions checks if two vectors have the same dimensions
func (c *VectorCalculator) validateDimensions(left, right models.Vector) error {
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

// getResultVector converts a Vector to a ResultVector if needed
func (c *VectorCalculator) getResultVector(v models.Vector) models.Vector {
	// If it's already a ResultVector, return as is
	if resultVec, ok := v.(*models.ResultVector); ok {
		return resultVec
	}

	// If it's a SimpleVector, return as is (it already implements Vector)
	return v
}

// maxOperationCount returns the maximum operation count between two vectors
func (c *VectorCalculator) maxOperationCount(left, right models.Vector) int {
	leftCount := 0
	rightCount := 0

	if leftResult, ok := left.(*models.ResultVector); ok {
		leftCount = leftResult.OperationCount()
	}

	if rightResult, ok := right.(*models.ResultVector); ok {
		rightCount = rightResult.OperationCount()
	}

	if leftCount > rightCount {
		return leftCount
	}
	return rightCount
}

// combineVectors combines vectors from two ResultVectors
func (c *VectorCalculator) combineVectors(left, right models.Vector) []*models.SimpleVector {
	var vectors []*models.SimpleVector

	// Add vectors from left
	if leftResult, ok := left.(*models.ResultVector); ok {
		vectors = append(vectors, leftResult.Vectors()...)
	} else if leftSimple, ok := left.(*models.SimpleVector); ok {
		vectors = append(vectors, leftSimple)
	}

	// Add vectors from right
	if rightResult, ok := right.(*models.ResultVector); ok {
		vectors = append(vectors, rightResult.Vectors()...)
	} else if rightSimple, ok := right.(*models.SimpleVector); ok {
		vectors = append(vectors, rightSimple)
	}

	return vectors
}

// getOperationCount returns the operation count for a vector
func (c *VectorCalculator) getOperationCount(v models.Vector) int {
	if resultVec, ok := v.(*models.ResultVector); ok {
		return resultVec.OperationCount()
	}
	return 0 // SimpleVector has 0 operations
}

// getVectors returns the vectors for a vector
func (c *VectorCalculator) getVectors(v models.Vector) []*models.SimpleVector {
	if resultVec, ok := v.(*models.ResultVector); ok {
		return resultVec.Vectors()
	} else if simpleVec, ok := v.(*models.SimpleVector); ok {
		return []*models.SimpleVector{simpleVec}
	}
	return []*models.SimpleVector{}
}
