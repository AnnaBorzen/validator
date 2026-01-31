package main

import (
	"fmt"
	"testing"
)

func TestValidate(t *testing.T) {
	if err := Validate(User{Name: "Ив", Age: 18, Email: "test@example.com"}); err != nil {
		fmt.Println("Validation error:", err)
	}

	if err := Validate(User{Name: "Иван", Age: 70, Email: "test@example.com"}); err != nil {
		fmt.Println("Validation error:", err)
	}

	if err := Validate(User{Name: "Иван", Age: 35, Email: "invalidemail"}); err != nil {
		fmt.Println("Validation error:", err)
	}

	if err := Validate(User{Name: "Иван", Age: 35, Email: "test@example.com"}); err != nil {
		fmt.Println("Validation error:", err)
	}
}
