package day1

import (
	"testing"
)

func TestSolve(t *testing.T) {
	result, err := Solve("example.txt")
	if err != nil {
		t.Fatalf("Solve returned an error: %v", err)
	}
	if result != 186276 {
		t.Errorf("Expected 186276, but got %v", result)
	}
}
