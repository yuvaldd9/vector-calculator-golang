package models

import (
	"fmt"
	"sync"

	lru "github.com/hashicorp/golang-lru"
)

const (
	MAX_OPERATIONS                = 1000
	PERFORMANCE_WARNING_THRESHOLD = 500
	LRU_CACHE_SIZE                = 100 // Maximum number of cached indices
)

// ResultVector represents a vector that is the result of operations
type ResultVector struct {
	dims           int
	left, right    Vector
	operation      OperationType
	vectors        []*SimpleVector
	cache          *lru.Cache
	cacheMutex     sync.RWMutex
	operationCount int
}

// NewResultVector creates a new ResultVector
func NewResultVector(left, right Vector, operation OperationType, vectors []*SimpleVector, operationCount int) *ResultVector {
	cache, _ := lru.New(LRU_CACHE_SIZE) // Create an LRU cache with a fixed size
	return &ResultVector{
		dims:           left.Dims(),
		left:           left,
		right:          right,
		operation:      operation,
		vectors:        vectors,
		cache:          cache,
		operationCount: operationCount,
	}
}

// Get initiates the recursion and handles concurrent evaluation at the root level
func (r *ResultVector) Get(index int) (float64, error) {
	// Check cache
	if cached, exists := r.cache.Get(index); exists {
		return cached.(float64), nil
	}

	// Performance check
	if r.operationCount > MAX_OPERATIONS {
		return 0, fmt.Errorf("too many operations (%d). Call GetRaw() to materialize result", r.operationCount)
	}

	// Concurrent evaluation for root level only
	result, err := r.evaluateConcurrently(index)
	if err != nil {
		return 0, err
	}

	// Cache result
	r.cache.Add(index, result)

	return result, nil
}

// At returns the value at the specified index
func (r *ResultVector) At(index int) (float64, error) {
	// Directly call the left and right vectors' At() methods
	leftVal, leftErr := r.left.At(index)
	if leftErr != nil {
		return 0, leftErr
	}

	rightVal, rightErr := r.right.At(index)
	if rightErr != nil {
		return 0, rightErr
	}

	// Apply operation
	return r.operation.Apply(leftVal, rightVal), nil
}

// Dims returns the number of dimensions
func (r *ResultVector) Dims() int {
	return r.dims
}

// ToSlice materializes the entire vector
func (r *ResultVector) ToSlice() []float64 {
	result := make([]float64, r.dims)
	for i := 0; i < r.dims; i++ {
		val, _ := r.At(i)
		result[i] = val
	}
	return result
}

// GetRaw materializes the result as a SimpleVector
func (r *ResultVector) GetRaw() *SimpleVector {
	data := r.ToSlice()
	return NewVector(data)
}

// evaluateConcurrently evaluates the operation with concurrent left/right evaluation
func (r *ResultVector) evaluateConcurrently(index int) (float64, error) {
	var leftVal, rightVal float64
	var leftErr, rightErr error

	var wg sync.WaitGroup
	wg.Add(2)

	// Evaluate left side concurrently
	go func() {
		defer wg.Done()
		leftVal, leftErr = r.left.At(index)
	}()

	// Evaluate right side concurrently
	go func() {
		defer wg.Done()
		rightVal, rightErr = r.right.At(index)
	}()

	wg.Wait()

	// Handle errors
	if leftErr != nil {
		return 0, leftErr
	}
	if rightErr != nil {
		return 0, rightErr
	}

	// Apply operation
	return r.operation.Apply(leftVal, rightVal), nil
}

// OperationCount returns the number of operations in this vector
func (r *ResultVector) OperationCount() int {
	return r.operationCount
}

// IsPerformanceWarning returns true if this vector has too many operations
func (r *ResultVector) IsPerformanceWarning() bool {
	return r.operationCount > PERFORMANCE_WARNING_THRESHOLD
}

// Vectors returns the underlying vectors
func (r *ResultVector) Vectors() []*SimpleVector {
	return r.vectors
}
