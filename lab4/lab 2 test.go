
package calculator

import "testing"

func TestDivide(t *testing.T) {
	result, err := Divide(10, 2)

	if err != nil || result != 5 {
		t.Errorf("Expected 5, got %v", result)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(10, 0)

	if err == nil {
		t.Error("Expected division by zero error")
	}
}

func TestSquareRoot(t *testing.T) {
	result, err := SquareRoot(25)

	if err != nil || result != 5 {
		t.Errorf("Expected 5, got %v", result)
	}
}

func TestNegativeSquareRoot(t *testing.T) {
	_, err := SquareRoot(-25)

	if err == nil {
		t.Error("Expected negative square root error")
	}
}

func TestEmptyInput(t *testing.T) {
	_, err := ValidateInput("")

	if err == nil {
		t.Error("Expected empty input error")
	}
}

func TestValidInput(t *testing.T) {
	result, err := ValidateInput("25")

	if err != nil || result != 25 {
		t.Errorf("Expected 25, got %v", result)
	}
}
