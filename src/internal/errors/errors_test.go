package errors

import (
	"testing"
)

func TestDimensionMismatchError(t *testing.T) {
	err := NewDimensionMismatchError(3, 5)
	expected := "dimension mismatch: left has 3 dimensions, right has 5 dimensions"
	if err.Error() != expected {
		t.Errorf("Expected %s, got %s", expected, err.Error())
	}
}

func TestIndexOutOfBoundsError(t *testing.T) {
	err := NewIndexOutOfBoundsError(10, 5)
	expected := "index 10 out of bounds [0, 5)"
	if err.Error() != expected {
		t.Errorf("Expected %s, got %s", expected, err.Error())
	}
}

func TestTooManyOperationsError(t *testing.T) {
	err := NewTooManyOperationsError(1500)
	expected := "too many operations (1500). Call GetRaw() to materialize result"
	if err.Error() != expected {
		t.Errorf("Expected %s, got %s", expected, err.Error())
	}
}

func TestInvalidVectorError(t *testing.T) {
	err := NewInvalidVectorError("empty vector")
	expected := "invalid vector: empty vector"
	if err.Error() != expected {
		t.Errorf("Expected %s, got %s", expected, err.Error())
	}
}
