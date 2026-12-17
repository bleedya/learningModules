package moduletest

import (
	"errors"
	"strings"
)

func IsEven(nums []int) []int {
	var evens []int
	for _, v := range nums {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	return evens
}

func ReturnSpacePosition(stringslist []string) ([]int, error) {
	var positions []int
	for i, v := range stringslist {
		if strings.Contains(v, " ") {
			positions = append(positions, i)
		}
	}
	if len(positions) == 0 {
		return positions, errors.New("no spaces were found")
	}
	return positions, nil
}
