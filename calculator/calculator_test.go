package calculator

import "testing"

func TestAdd(t *testing.T) {
	result := Add(10, 5)
	expected := 15.0

	if result != expected {
		t.Errorf("Add(10,5) = %v; want %v", result, expected)
	}
}

func TestSub(t *testing.T) {
	result := Sub(10, 5)
	expected := 5.0

	if result != expected {
		t.Errorf("Sub(10,5) = %v; want %v", result, expected)
	}
}

func TestMul(t *testing.T) {
	result := Mul(10, 5)
	expected := 50.0

	if result != expected {
		t.Errorf("Mul(10,5) = %v; want %v", result, expected)
	}
}

func TestDiv(t *testing.T) {
	result, err := Div(10, 5)
	expected := 2.0

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("Div(10,5) = %v; want %v", result, expected)
	}
}

func TestDivByZero(t *testing.T) {
	_, err := Div(10, 0)

	if err == nil {
		t.Error("Expected error for division by zero, got nil")
	}
}

func TestInvalidOperation(t *testing.T) {
	_, err := Calculate("mod", 10, 5)

	if err == nil {
		t.Error("Expected error for invalid operation, got nil")
	}
}
