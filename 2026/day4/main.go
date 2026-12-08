package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

type Color int

const (
	Red Color = iota
	Organge
	Yellow
	Green
	Blue
	Violet
	Unknown
)

type BarCodeLine []Color

type BarCode []BarCodeLine

func main() {
	barCode, err := readBarCode("input")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	total := 0
	for _, line := range barCode {
		total += minInstructions(line)
	}
	fmt.Println("Part 1:", total)
	fmt.Println("Part 2:", minInstructions(slices.Concat(barCode...)))
}

func minInstructions(line BarCodeLine) int {
	for period := 1; period < len(line); period++ {
		if fits(line, period) {
			return period
		}
	}
	return len(line)
}

func fits(line BarCodeLine, period int) bool {
	for start := 0; start < period; start++ {
		seen := Unknown
		for i := start; i < len(line); i += period {
			if line[i] == Unknown {
				continue
			}
			// Compare with the last known color, not the previous cell: a ? between two colors hides a clash.
			if seen != Unknown && seen != line[i] {
				return false
			}
			seen = line[i]
		}
	}
	return true
}

func readBarCode(filename string) (BarCode, error) {
	fileContent, err := os.ReadFile(filename)

	if err != nil {
		return nil, err
	}

	content := strings.ReplaceAll(string(fileContent), "\r\n", "\n")
	rows := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	barCode := make(BarCode, len(rows))

	for x, row := range rows {
		elements := strings.Split(string(row), "")
		barCodeLine := make(BarCodeLine, len(elements))

		for y, element := range elements {
			switch element {
			case "r":
				barCodeLine[y] = Red
			case "o":
				barCodeLine[y] = Organge
			case "g":
				barCodeLine[y] = Green
			case "y":
				barCodeLine[y] = Yellow
			case "v":
				barCodeLine[y] = Violet
			case "b":
				barCodeLine[y] = Blue
			default:
				barCodeLine[y] = Unknown
			}
		}

		barCode[x] = barCodeLine
	}

	return barCode, nil
}
