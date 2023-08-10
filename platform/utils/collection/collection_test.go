package collection

import (
	"testing"
)

type Person struct {
	Name     string
	Age      int
	Status   bool
	Friends  []string
	password string // unexported
}
type Person2 struct {
	Name     string
	Age      int
	Status   bool
	Friends  []string
	password string // unexported
	Balance  float64
}

func TestStructEqual(t *testing.T) {
	a := Person{
		Name:     "John",
		Age:      13,
		Status:   false,
		Friends:  []string{"Teddy", "Zack"},
		password: "1234",
	}
	b := Person2{
		Name:     "John",
		Age:      13,
		Status:   false,
		Friends:  []string{"Teddy", "Zack"},
		Balance:  234.2,
		password: "1234",
	}

	if err := StructEqual(a, b, []string{"Name", "Age", "Status", "Friends"}); err != nil {
		t.Error(err)
	}
}
