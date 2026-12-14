package day1

import (
	"testing"
)

func TestSolve(t *testing.T) {
	result, err := Solve("example.txt")
	if err != nil {
		t.Fatalf("Solve returned an error: %v", err)
	}
	if result != 193050 {
		t.Errorf("Expected 193050, but got %v", result)
	}
}
