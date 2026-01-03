package main

import (
	"fmt"
	"strings"

	"github.com/Alex-Waring/AoC/utils"
)

type reactor struct {
	name         string
	destinations []string
}

// func (r *reactor) toHash() string {
// 	return fmt.Sprintf("%s:%s", r.name, strings.Join(r.destinations, ","))
// }

func part1(input []string) {
	defer utils.Timer("part1")()
	reactors := map[string]reactor{}

	for _, line := range input {
		name := strings.Split(line, ":")[0]
		destinations := strings.Split(line, ":")[1]

		destinationStrings := strings.Fields(destinations)
		reactors[name] = reactor{
			name:         name,
			destinations: destinationStrings,
		}
	}

	q := utils.Queue[reactor]{}
	q.Push(reactors["you"])
	total := 0

	for !q.IsEmpty() {
		current := q.Pop()
		for _, dest := range current.destinations {
			if dest == "out" {
				total++
			} else {

				q.Push(reactors[dest])
			}
		}
	}
	fmt.Println(total)
}

type path struct {
	start string
	end   string
}

func cached(f func(string, string, map[string]reactor, int) int) func(string, string, map[string]reactor, int) int {
	cache := make(map[path]int)
	return func(start string, end string, reactors map[string]reactor, currentPaths int) int {
		if _, ok := cache[path{start, end}]; ok {
			fmt.Println("Cache hit", start, end, cache[path{start, end}])
			return cache[path{start, end}]
		}
		result := f(start, end, reactors, currentPaths)
		cache[path{start, end}] = result
		return result
	}
}

func part2(input []string) {
	defer utils.Timer("part2")()
	// dac, fft
	// srv -> out
	reactors := map[string]reactor{}

	for _, line := range input {
		name := strings.Split(line, ":")[0]
		destinations := strings.Split(line, ":")[1]

		destinationStrings := strings.Fields(destinations)
		reactors[name] = reactor{
			name:         name,
			destinations: destinationStrings,
		}
	}

	// Two possible paths:
	// srv -> dac -> fft -> out
	// srv -> fft -> dac -> out
	// 6 Sections

	var countRoutesToDestCached func(start, end string, reactors map[string]reactor, currentPaths int) int

	countRoutesToDest := func(start, end string, reactors map[string]reactor, currentPaths int) int {
		if start == end {
			return 1
		}
		total := 0
		for _, dest := range reactors[start].destinations {
			total += countRoutesToDestCached(dest, end, reactors, currentPaths)
		}
		return total
	}
	countRoutesToDestCached = cached(countRoutesToDest)

	sec1 := countRoutesToDest("svr", "dac", reactors, 0)
	sec2 := countRoutesToDest("svr", "fft", reactors, 0)
	sec3 := countRoutesToDest("fft", "dac", reactors, 0)
	sec4 := countRoutesToDest("fft", "out", reactors, 0)
	sec5 := countRoutesToDest("dac", "fft", reactors, 0)
	sec6 := countRoutesToDest("dac", "out", reactors, 0)

	fmt.Println(sec1*sec5*sec4 + sec2*sec3*sec6)
}

func main() {
	input := utils.ReadInput("input.txt")
	part1(input)
	// input = utils.ReadInput("example2.txt")
	part2(input)
}
