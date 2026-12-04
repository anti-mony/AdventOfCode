package main

import (
	"fmt"
	"log"
	"os"
	"slices"

	"advent.of.code/list"
	"advent.of.code/util"
)

type InputType []int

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
	freqs := list.MapToKeyValuePairs(list.Frequency(inp))
	slices.SortFunc(freqs, func(a, b list.Pair[int, int]) int {
		return a.Value - b.Value
	})
	lenSorted := len(freqs)
	return freqs[lenSorted-1].Key * freqs[lenSorted-2].Key * freqs[lenSorted-3].Key
}

func Q2(inp InputType) int {
	freqs := list.MapToKeyValuePairs(list.Frequency(inp))
	slices.SortFunc(freqs, func(a, b list.Pair[int, int]) int {
		return a.Value - b.Value
	})
	return freqs[0].Key * freqs[1].Key * freqs[2].Key
}

func parseInput(filename string) (InputType, error) {
	lines, err := util.GetFileAsListOfStrings(filename)
	if err != nil {
		return nil, err
	}

	nums := make([]int, len(lines))
	for i, line := range lines {
		nums[i] = util.StringToNumber(line)
	}

	return nums, nil
}
