package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Alex-Waring/AoC/utils"
)

func squaresInArea(x, y int) int {
	xRoundedDown := x - x%3
	yRoundedDown := y - y%3

	return yRoundedDown / 3 * xRoundedDown / 3
}

func part1(input []byte) {
	defer utils.Timer("part1")()

	sections := strings.Split(string(input), "\n\n")

	problems := strings.Split(sections[len(sections)-1], "\n")
	total := 0
	for _, problem := range problems {
		if problem == "" {
			continue
		}
		size := strings.Split(problem, ":")[0]
		maxSquares := squaresInArea(utils.IntegerOf(strings.Split(size, "x")[0]), utils.IntegerOf(strings.Split(size, "x")[1]))

		squares := 0
		squaresString := strings.Fields(strings.Split(problem, ":")[1])
		for _, square := range squaresString {
			squares += utils.IntegerOf(square)
		}

		if maxSquares >= squares {
			total++
		}
	}
	fmt.Println(total)
}

func part2(input []byte) {
	defer utils.Timer("part2")()
}

func main() {
	raw_input, err := os.ReadFile("input.txt")
	utils.Check(err)

	part1(raw_input)
	part2(raw_input)
}
