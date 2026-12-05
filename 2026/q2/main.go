package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"advent.of.code/list"
	"advent.of.code/util"
)

const pattern = "roygbv"

var store = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var storelist = []rune{'o', 'y', 'g', 'b', 'v', 'r'}

type InputType = []string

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
	for _, instruction := range inp {
		current := 'r'
		distance := 0
		for _, command := range instruction {
			ld := strings.IndexRune(pattern[store[current]+1:], command)
			if ld >= 0 {
				distance += ld + 1
			} else {
				distance += len(pattern) - store[current] + store[command]
			}
			current = command
		}
		fmt.Printf("%s: %d\n", instruction, distance)
	}
	return 0
}

func Q2(inp InputType) int {
	updatedInstructions := make([]string, 0, len(inp))
	for _, instruction := range inp {
		freqs := list.Frequency([]rune(instruction))
		fmt.Println(freqs)
		updatedInstruction := ""
		for i := len(pattern) - 1; i >= 0; i-- {
			v := freqs[storelist[i]]
			if v > 0 {
				updatedInstruction += strings.Repeat(string(storelist[i]), v)
				freqs[storelist[i]] = 0
			}
		}
		updatedInstructions = append(updatedInstructions, updatedInstruction)
	}

	_ = Q1(updatedInstructions)
	return 0
}

func parseInput(filename string) (InputType, error) {
	lines, err := util.GetFileAsListOfStrings(filename)
	if err != nil {
		return nil, err
	}

	return lines, nil
}
