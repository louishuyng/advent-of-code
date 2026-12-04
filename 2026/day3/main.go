package main

import (
	"fmt"
	"os"
	"strings"
)

type Tile int

const (
	Tree Tile = iota
	Ground
)

type Matrix [][]Tile

func main() {
	matrix, err := readMatrix("input")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(matrix)
	xBound := len(matrix)
	yBound := len(matrix[0])
	fmt.Println("xBound", xBound)
	fmt.Println("yBound", yBound)

	// Debug Line
	// fmt.Println(howManySquareHere(matrix, 0, 0, xBound, yBound))

	var result int

	for x := range xBound {
		for y := range yBound {
			result += howManySquareHere(matrix, x, y, xBound, yBound)
		}

	}

	fmt.Println(result)
}

func howManySquareHere(matrix Matrix, x, y, xBound, yBound int) int {
	var result int
	if matrix[x][y] != Tree {
		return result
	}

	for base := y + 1; base < yBound; base++ {
		if matrix[x][base] != Tree {
			continue
		}
		factor := base - y
		if x+factor > xBound-1 {
			break
		}

		if matrix[x+factor][base] == Tree && matrix[x+factor][y] == Tree {
			fmt.Println(x, y)
			fmt.Println(x, factor)
			fmt.Println(x+factor, factor)
			fmt.Println(x+factor, y)
			fmt.Println("=========")
			result++
		}
	}

	return result
}

func readMatrix(filename string) (Matrix, error) {
	fileContent, err := os.ReadFile(filename)
	var matrix Matrix

	if err != nil {
		return nil, err
	}

	content := strings.ReplaceAll(string(fileContent), "\r\n", "\n")
	rows := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	matrix = make(Matrix, len(rows))

	for x, row := range rows {
		elements := strings.Split(string(row), "")

		matrix[x] = make([]Tile, len(elements))

		for y, element := range elements {
			if element == "#" {
				matrix[x][y] = Tree
			} else {
				matrix[x][y] = Ground
			}
		}
	}

	return matrix, nil
}
