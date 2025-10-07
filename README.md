# Vector Calculator Package

A high-performance, memory-efficient vector calculator package written in Go with lazy evaluation and concurrent processing.

## Features

- **High Performance**: Optimized for speed with concurrent evaluation
- **Memory Efficient**: Lazy evaluation with per-index LRU caching
- **Pure Go**: No external dependencies beyond standard library
- **Concurrent Safe**: Thread-safe operations with proper synchronization
- **Lazy Evaluation**: Only compute values when accessed
- **Operation Chaining**: Support for complex operation chains
- **Performance Monitoring**: Built-in warnings for deep operation trees
- **Materialization**: Convert lazy results to raw vectors when needed

## Operations

- **Add**: Element-wise addition of two vectors
- **Subtract**: Element-wise subtraction of two vectors
- **Multiply**: Element-wise multiplication of two vectors
- **Scalar Multiply**: Multiply vector by a scalar value

## Quick Start

```go
package main

import (
    "fmt"
    "vector-calculator/src/pkg/vectorcalc"
)

func main() {
    // Create a new vector calculator
    vc := vectorcalc.NewVectorCalc()

    // Create vectors
    v1 := vc.NewVector([]float64{1.0, 2.0, 3.0})
    v2 := vc.NewVector([]float64{4.0, 5.0, 6.0})

    // Basic operations
    result, err := vc.Add(v1, v2)
    if err != nil {
        panic(err)
    }

    fmt.Println(result.ToSlice()) // [5 7 9]

    // Chaining operations
    v3 := vc.NewVector([]float64{2.0, 2.0, 2.0})
    chain, err := vc.Multiply(result, v3)
    if err != nil {
        panic(err)
    }

    fmt.Println(chain.ToSlice()) // [10 14 18]
}
```

## Architecture

### Core Components

- **SimpleVector**: Basic vector with data storage
- **ResultVector**: Lazy-evaluated vector with operation tree
- **VectorCalculator**: Performs vector operations
- **Validator**: Validates vector dimensions and operations

### Design Principles

1. **Lazy Evaluation**: Operations are not computed until values are accessed
2. **Concurrent Processing**: Root-level operations use goroutines for parallel evaluation
3. **Memory Efficiency**: Shared tree nodes and per-index LRU caching
4. **Performance Limits**: Warnings at 500 operations, errors at 1000 operations
5. **Materialization**: `GetRaw()` method to convert lazy results to raw vectors

## Performance

### Benchmarks (Apple M3 Pro)

```
BenchmarkBasicOperations-11         	  318625	      3762 ns/op
BenchmarkChainingOperations-11      	  149928	      7922 ns/op
BenchmarkLargeVectors-11            	   16113	     74418 ns/op
BenchmarkScalarMultiplication-11    	  314077	      3853 ns/op
BenchmarkMaterialization-11         	19627633	        63.85 ns/op
```

### Memory Usage

- **SimpleVector**: O(dims) - linear with vector size
- **ResultVector**: O(operations) - linear with operation count
- **Caching**: O(cached_indices) - only cached elements (LRU caching)

### Time Complexity
- **Get(index)**: O(depth) - tree traversal depth but the root left and right side are concurrent
- **At(index)**: O(depth) - tree traversal depth
- **GetRaw()**: O(dims × depth) - materialize entire vector
- **Operations**: O(1) - constant time operation creation

## Usage Examples

### Basic Operations

```go
vc := vectorcalc.NewVectorCalc()

v1 := vc.NewVector([]float64{1.0, 2.0, 3.0})
v2 := vc.NewVector([]float64{4.0, 5.0, 6.0})

// Addition
sum, _ := vc.Add(v1, v2)

// Subtraction
diff, _ := vc.Subtract(v1, v2)

// Multiplication
product, _ := vc.Multiply(v1, v2)

// Scalar multiplication
scaled, _ := vc.ScalarMultiply(v1, 2.5)
```

### Chaining Operations

```go
// Chain: (v1 + v2) * v3
r1, _ := vc.Add(v1, v2)
r2, _ := vc.Multiply(r1, v3)

// More complex: ((v1 + v2) * v3) - v4
r3, _ := vc.Subtract(r2, v4)
```

### Lazy Evaluation

```go
// Operations are not computed until accessed
result, _ := vc.Add(v1, v2)

// Only compute when needed
val, _ := result.Get(0) // Computes only index 0
val, _ := result.Get(1) // Computes only index 1

// Materialize entire vector
raw := result.GetRaw()
```

### Performance Management

```go
// Check operation count
if result.OperationCount() > 500 {
    fmt.Println("Performance warning!")
}

// Check if performance warning is active
if result.IsPerformanceWarning() {
    fmt.Println("Consider calling GetRaw() for better performance")
}

// Materialize when needed
if result.OperationCount() > 1000 {
    raw := result.GetRaw()
    // Continue with raw vector
}
```

## Error Handling

The package provides comprehensive error handling:

- **DimensionMismatchError**: When vector dimensions don't match
- **IndexOutOfBoundsError**: When accessing invalid indices
- **TooManyOperationsError**: When operation count exceeds limits
- **InvalidVectorError**: When vectors are invalid or nil

## Installation

```bash
git clone <repository-url>
cd vector-calculator
go mod tidy
```

## Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run benchmarks
go test -bench=. ./benchmarks/...

# Run examples
go run src/examples/basic_usage.go
go run src/examples/performance_demo.go
```

## Project Structure

```
vector-calculator/
├── go.mod
├── src/
│   ├── internal/
│   │   ├── models/          # Core data structures
│   │   ├── calculator/      # Vector operations
│   │   └── errors/          # Custom error types
│   ├── pkg/
│   │   ├── validation/      # Validation utilities
│   │   └── vectorcalc/      # Public API
│   └── examples/            # Usage examples
├── benchmarks/              # Performance benchmarks
└── README.md
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Write tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

## License

This project is licensed under the MIT License.

## Performance Notes

- **Concurrent Evaluation**: Root-level operations use goroutines for parallel left/right evaluation
- **Caching**: Results are cached per index using LRU caching to avoid recomputation
- **Memory Efficiency**: Shared tree nodes prevent duplication
- **Lazy Evaluation**: Only compute values when actually accessed
- **Materialization**: Use `GetRaw()` for better performance with deep operation trees

## Limitations

- Maximum 1000 operations per vector (configurable)
- Performance warnings at 500 operations
- Memory usage grows with operation count
- Deep operation trees may impact performance

## Future Enhancements

- [ ] More vector operations (dot product, cross product, etc.)
- [ ] Vector normalization and magnitude calculation
- [ ] Matrix operations
- [ ] SIMD optimizations
- [ ] GPU acceleration support
