package main

import (
	"fmt"

	"github.com/Alex-Waring/AoC/utils"
)

// ROYGBV

func part1(input []string) {
	defer utils.Timer("part1")()

	waypoints := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	waypointValues := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	location := 0
	loops := 0

	for _, nextChar := range input[0] {
		if waypointValues[nextChar] > waypointValues[waypoints[location]] {
			location += waypointValues[nextChar] - waypointValues[waypoints[location]]
		} else {
			// When equal this is just zero so it works
			location += waypointValues[nextChar] - waypointValues[waypoints[location]]
			loops++
		}
	}
	fmt.Println(loops*6 + location)
}

func part2(input []string) {
	defer utils.Timer("part2")()

	numberOfInstructions := map[rune]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}

	for _, char := range input[0] {
		numberOfInstructions[char]++
	}

	// For some reason there are no Ys in my input, doens't matter though
	result := numberOfInstructions['r']*6 + numberOfInstructions['v']*6 + numberOfInstructions['b']*6 + numberOfInstructions['g']*6 + numberOfInstructions['y']*6 + numberOfInstructions['o']*6 - 5
	fmt.Println(result)
}

func main() {
	input := utils.ReadInput("input.txt")
	part1(input)
	part2(input)
}
