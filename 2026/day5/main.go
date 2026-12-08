package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Button func(value int) int

func main() {
	buttons, err := readButtons("input")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", sumReachable(buttons, 3))
}

func sumReachable(buttons []Button, presses int) int {
	seen := map[int]bool{0: true}
	current := []int{0}
	for range presses {
		var next []int
		for _, value := range current {
			for _, press := range buttons {
				result := press(value)
				if !seen[result] {
					seen[result] = true
					next = append(next, result)
				}
			}
		}
		current = next
	}

	total := 0
	for value := range seen {
		total += value
	}
	return total
}

func readButtons(filename string) ([]Button, error) {
	fileContent, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var buttons []Button
	for _, field := range strings.Fields(string(fileContent)) {
		button, err := parseButton(strings.Trim(field, "[]"))
		if err != nil {
			return nil, err
		}
		buttons = append(buttons, button)
	}
	return buttons, nil
}

func parseButton(label string) (Button, error) {
	if label == "oct" {
		return func(value int) int { return toInt(strconv.FormatInt(int64(value), 8)) }, nil
	}
	if label == "bksp" {
		return func(value int) int { return value / 10 }, nil
	}
	if from, to, found := strings.Cut(label, "->"); found {
		return func(value int) int { return toInt(strings.ReplaceAll(strconv.Itoa(value), from, to)) }, nil
	}

	number, err := strconv.Atoi(strings.TrimLeft(label, "*/"))
	if err != nil {
		return nil, fmt.Errorf("unknown button [%s]", label)
	}
	switch label[0] {
	case '*':
		return func(value int) int { return value * number }, nil
	case '/':
		if number == 0 {
			return nil, fmt.Errorf("button [%s] divides by zero", label)
		}
		return func(value int) int { return value / number }, nil
	}
	// Appending to "0" gives "0A"; toInt drops the leading zero, which is the "replace 0" rule.
	return func(value int) int { return toInt(strconv.Itoa(value) + label) }, nil
}

func toInt(digits string) int {
	value, err := strconv.Atoi(digits)
	if err != nil {
		panic(err)
	}
	return value
}
