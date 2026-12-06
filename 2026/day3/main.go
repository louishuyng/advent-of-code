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
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	aligned, total := countSquares(matrix)
	fmt.Println("Part 1:", aligned)
	fmt.Println("Part 2:", total)
}

func countSquares(matrix Matrix) (aligned, total int) {
	height, width := len(matrix), len(matrix[0])
	for row, tiles := range matrix {
		for col, tile := range tiles {
			if tile != Tree {
				continue
			}
			// Start at the topmost corner (leftmost on ties), then walk clockwise.
			for dx := 1; col+dx < width && row+dx < height; dx++ {
				for dy := 0; dy <= col && row+dx+dy < height; dy++ {
					if matrix[row+dy][col+dx] != Tree ||
						matrix[row+dy+dx][col+dx-dy] != Tree ||
						matrix[row+dx][col-dy] != Tree {
						continue
					}
					total++
					if dy == 0 {
						aligned++
					}
				}
			}
		}
	}
	return aligned, total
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
