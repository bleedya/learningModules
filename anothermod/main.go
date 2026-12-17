package main

import (
	"fmt"

	moduletest "github.com/bleedya/goLearning"
)

func main() {
	numlist := []int{5, 7, 8, 976, 4, 56, 7}
	stringListTest := []string{" ola", "ola", "o l a "}
	fmt.Println(moduletest.IsEven(numlist))
	fmt.Println(moduletest.ReturnSpacePosition(stringListTest))
}
