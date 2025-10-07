package models

// OperationType represents the type of vector operation
type OperationType int

const (
	AddOp OperationType = iota
	SubOp
	MultOp
	ScalarMultOp
)

// Apply applies the operation to two float64 values
func (op OperationType) Apply(left, right float64) float64 {
	switch op {
	case AddOp:
		return left + right
	case SubOp:
		return left - right
	case MultOp:
		return left * right
	case ScalarMultOp:
		return left * right
	default:
		return 0
	}
}

// String returns the string representation of the operation
func (op OperationType) String() string {
	switch op {
	case AddOp:
		return "+"
	case SubOp:
		return "-"
	case MultOp:
		return "*"
	case ScalarMultOp:
		return "*"
	default:
		return "unknown"
	}
}
