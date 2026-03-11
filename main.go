package main

import (
	"fmt"
	"github.com/sawnannmon671/go-lib-demo/mathlib"
)

func main() {

	result1 := mathlib.Add(5, 3)
	result2 := mathlib.Multiply(4, 6)

	fmt.Println("Add:", result1)
	fmt.Println("Multiply:", result2)

}