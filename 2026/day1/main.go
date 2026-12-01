package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	result := 1

	numbers, err := readFileLineByLine("input")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(numbers)
	frequency := make(map[int]int)

	for _, number := range numbers {
		frequency[number] += 1
	}

	fmt.Println(frequency)

	slot := 3
	stack := make([]int, 3)

	for slot != 0 {
		largest := findLargest(frequency)
		stack[slot-1] = largest
		frequency[largest] = 0
		slot -= 1
	}

	for _, number := range stack {
		result *= number
	}

	fmt.Println(result)
}

func readFileLineByLine(filename string) ([]int, error) {
	fileContent, err := os.ReadFile(filename)
	var result []int

	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(fileContent), "\n")
	for _, line := range lines {
		number, err := strconv.Atoi(line)
		if err != nil {
			continue
		}

		result = append(result, number)
	}

	return result, nil
}

func findLargest(numbers map[int]int) int {
	var max int
	var result int

	for key, number := range numbers {
		if number > max {
			max = number
			result = key
		}
	}

	return result
}
