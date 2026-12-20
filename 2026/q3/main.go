package main

import (
	"fmt"
	"log"
	"os"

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
	return -1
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
