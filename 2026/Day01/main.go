package main

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/Alex-Waring/AoC/utils"
)

func part1(input []string) {
	defer utils.Timer("part1")()

	counts := map[int]int{}

	for _, line := range input {
		i, _ := strconv.Atoi(line)
		if _, exists := counts[i]; exists {
			counts[i] = counts[i] + 1
		} else {
			counts[i] = 1
		}
	}

	keys := make([]int, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return counts[keys[i]] > counts[keys[j]] })

	fmt.Println(keys[0] * keys[1] * keys[2])
}

func part2(input []string) {
	defer utils.Timer("part2")()

	counts := map[int]int{}

	for _, line := range input {
		i, _ := strconv.Atoi(line)
		if _, exists := counts[i]; exists {
			counts[i] = counts[i] + 1
		} else {
			counts[i] = 1
		}
	}

	keys := make([]int, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return counts[keys[i]] < counts[keys[j]] })

	fmt.Println(keys[0] * keys[1] * keys[2])
}

func main() {
	input := utils.ReadInput("input.txt")
	part1(input)
	part2(input)
}
