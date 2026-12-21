package main

import (
	"fmt"
	"log"
	"os"

	"advent.of.code/grid"
	"advent.of.code/util"
)

type InputType [][][]string

func main() {
	filename := "input.small.txt"
	if len(os.Args) > 1 {
		filename = os.Args[1]
	}

	inp, err := parseInput(filename)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Q1: ", Q1(inp))
	fmt.Println("Q2: ", Q2(inp))
}

func Q1(inp InputType) int {
	res := 0
	for _, matrix := range inp {
		res += findNumSquares(matrix)
	}
	return res
}

func findNumSquares(mat [][]string) int {
	result := 0
	for i := range len(mat) {
		for j := range len(mat[i]) {
			if mat[i][j] == "#" {
				result += countSq(mat, i, j)
			}
		}
	}

	return result
}

func countSq(mat [][]string, x, y int) int {
	result := 0
	for j := y + 1; j < len(mat[x]); j++ {
		if mat[x][j] == "#" {
			bottomX := x + j - y
			bottomlefty := y
			bottomrighty := j
			if bottomX < len(mat) && mat[bottomX][bottomlefty] == "#" && mat[bottomX][bottomrighty] == "#" {
				result++
			}
		}
	}
	return result
}

func Q2(inp InputType) int {
	res := 0
	for _, matrix := range inp {
		result, rows, cols := 0, len(matrix), len(matrix[0])
		for i := range len(matrix) {
			for j := range len(matrix[i]) {
				if matrix[i][j] == "#" {
					squares := GetPotentialSquares(rows, cols, i, j)
					for _, sq := range squares {
						if matrix[sq[0].X][sq[0].Y] == "#" && matrix[sq[1].X][sq[1].Y] == "#" && matrix[sq[2].X][sq[2].Y] == "#" && matrix[sq[3].X][sq[3].Y] == "#" {
							result += 1
						}
					}
				}
			}
		}
		res += result
	}
	return res
}

func parseInput(filename string) (InputType, error) {
	lines, err := util.GetFileAsListOfStrings(filename)
	if err != nil {
		return nil, err
	}
	result := make([][][]string, 0, 0)
	currentStart := 0
	for i := 0; i < len(lines)+1; i++ {
		if i == len(lines) || lines[i] == "" {
			matrix, err := util.MakeMatrixFromStringSlice(lines[currentStart:i])
			if err != nil {
				return nil, err
			}
			result = append(result, matrix)
			currentStart = i + 1
		}
	}

	return result, nil
}

func GetPotentialSquares(rows, cols, x, y int) [][]grid.Coordinate {
	squares := make([][]grid.Coordinate, 0, 0)
	maxSide := max(rows, cols)
	for side := 1; side < maxSide; side++ {
		for rotation := 0; rotation < side; rotation++ {
			square := make([]grid.Coordinate, 0, 4)

			if x < 0 || y-rotation < 0 || x+side >= rows || y-rotation+side >= cols {
				continue
			}

			square = append(square,
				grid.NewCoordinate(x, y),                        // Top Left
				grid.NewCoordinate(x+rotation, y+side-rotation), // Top Right
				grid.NewCoordinate(x+side, y+side-2*rotation),   // Bottom Right
				grid.NewCoordinate(x+side-rotation, y-rotation)) // Bottom Left
			squares = append(squares, square)
		}
	}
	return squares
}
