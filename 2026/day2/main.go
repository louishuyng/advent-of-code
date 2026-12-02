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

	fmt.Println(distances)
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
