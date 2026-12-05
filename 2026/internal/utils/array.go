// Package utils handles array operations (sorting, convesting type, etc...)
package utils

import (
	"fmt"
	"strconv"
)

func StringArrayToInt(linesString []string) ([]int, error) {
	linesInt := make([]int, 0, len(linesString))
	for _, value := range linesString {
		if intValue, err := strconv.Atoi(value); err == nil {
			linesInt = append(linesInt, intValue)
		} else {
			fmt.Println("Error Converting String Array to Int Array:", err)
			return nil, err
		}
	}
	return linesInt, nil
}
