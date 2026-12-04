package main

import (
	"fmt"

	"github.com/Alex-Waring/AoC/utils"
)

func part1(input []string) {
	defer utils.Timer("part1")()
	forest := map[int]map[int]bool{}

	maxY := len(input) - 1
	maxX := len(input[0]) - 1

	for y, row := range input {
		forest[y] = map[int]bool{}
		for x, tree := range row {
			if tree == '#' {
				forest[y][x] = true
			} else {
				forest[y][x] = false
			}
		}
	}

	squares := 0

	for x := range maxX {
		for y := range maxY {
			if !forest[y][x] {
				continue
			}
			for sideLength := range maxX - x + 1 {
				// it's to early, this is a hack
				if sideLength == 0 {
					continue
				}
				if forest[y][x+sideLength] && forest[y+sideLength][x+sideLength] && forest[y+sideLength][x] {
					squares++
				}
			}
		}
	}

	fmt.Println(squares)
}

func part2(input []string) {
	defer utils.Timer("part2")()
	forest := map[int]map[int]bool{}

	maxY := len(input) - 1
	maxX := len(input[0]) - 1

	for y, row := range input {
		forest[y] = map[int]bool{}
		for x, tree := range row {
			if tree == '#' {
				forest[y][x] = true
			} else {
				forest[y][x] = false
			}
		}
	}

	squares := 0

	for x := range maxX {
		for y := range maxY {
			if !forest[y][x] {
				continue
			}
			for sideLength := range maxX - x + 1 {
				// it's to early, this is a hack
				if sideLength == 0 {
					continue
				}
				// To check all rotations, we also need to check however many positions the TR corner has dropped, lets call this
				// rotation factor
				for rotationFactor := range maxY - y + 1 {
					if forest[y+rotationFactor][x+sideLength] && forest[y+sideLength+rotationFactor][x+sideLength-rotationFactor] && forest[y+sideLength][x-rotationFactor] {
						squares++
					}
				}
			}
		}
	}
	fmt.Println(squares)
}

func main() {
	input := utils.ReadInput("input.txt")
	part1(input)
	part2(input)
}
