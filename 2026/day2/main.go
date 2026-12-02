package main

import (
	"fmt"
	"os"
	"strings"
)

type ColorInstr int

const (
	Red    ColorInstr = 1
	Organe            = 2
	Yellow            = 3
	Green             = 4
	Blue              = 5
	Violet            = 6
)

func main() {
	instructions, err := readInstructions("input")
	if err != nil {
		fmt.Println(err)
	}

	distances := calculateDistanceInstructions(
		rearrangeInstructions(instructions),
	)
	fmt.Println(distances)
}

func rearrangeInstructions(instructions []ColorInstr) []ColorInstr {
	fmt.Println("Before", instructions)
	current := Red
	newInstructions := make([]ColorInstr, len(instructions))
	position := 0

	hash := make(map[ColorInstr]int)

	for _, instruction := range instructions {
		hash[instruction] += 1
	}

	for position != len(instructions) {
		for {
			if hash[current] > 0 {
				newInstructions[position] = current
				hash[current] -= 1
				position++
				break
			} else {
				current -= 1
				if current < 0 {
					current = 6
				}
			}
		}
	}

	fmt.Println("After", newInstructions)
	return newInstructions
}

func calculateDistanceInstructions(instructions []ColorInstr) int {
	current := Red
	distances := 0

	for _, instruction := range instructions {
		var add int
		if instruction > current {
			add += int(instruction) - int(current)
		} else {
			add += (6 - int(current)) + int(instruction)
		}
		distances += add
		current = instruction

		// fmt.Println(distances, add, current)
	}

	return (distances)
}

func readInstructions(filename string) ([]ColorInstr, error) {
	fileContent, err := os.ReadFile(filename)
	var result []ColorInstr

	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(fileContent), "")
	for _, line := range lines {
		switch line {
		case "r":
			result = append(result, Red)
		case "o":
			result = append(result, Organe)
		case "y":
			result = append(result, Yellow)
		case "g":
			result = append(result, Green)
		case "b":
			result = append(result, Blue)
		case "v":
			result = append(result, Violet)
		}
	}

	return result, nil
}
