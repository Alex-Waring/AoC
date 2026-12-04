package main

import (
	"fmt"

	"github.com/Alex-Waring/AoC/utils"
)

// ROYGBV

func findNoInstruction(input string) int {
	for i := range len(input) {
		if isValidLength(input, i+1) {
			return i + 1
		}
	}
	panic("oops")
}

func isValidLength(input string, length int) bool {
	seen := make([]rune, length)

	for i, char := range input {
		if char == '?' {
			continue
		}
		column := i % length
		if seen[column] == 0 {
			seen[column] = char
		} else {
			if seen[column] != char {
				return false
			}
		}
	}
	return true
}

func part1(input []string) {
	defer utils.Timer("part1")()
	instructions := 0

	for _, line := range input {
		instructions += findNoInstruction(line)
	}
	fmt.Println(instructions)
}

func part2(input []string) {
	defer utils.Timer("part2")()
	actualInput := ""

	for _, line := range input {
		actualInput += line
	}

	fmt.Println(findNoInstruction(actualInput))
}

func main() {
	input := utils.ReadInput("input.txt")
	part1(input)
	part2(input)
}
