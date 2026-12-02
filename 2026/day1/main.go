package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	result := 1
	partTwo := true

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
		var found int
		if partTwo {
			found = findMinimum(frequency)
			frequency[found] = math.MaxInt
		} else {
			found = findLargest(frequency)
			frequency[found] = 0
		}

		stack[slot-1] = found
		slot -= 1
	}
	fmt.Println(stack)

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

func findMinimum(numbers map[int]int) int {
	min := math.MaxInt
	var result int

	for key, number := range numbers {
		if number < min {
			min = number
			result = key
		}
	}

	return result
}
