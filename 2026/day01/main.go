package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"

	"advent-2026/internal/utils"
)

//go:embed input.txt
var input string

func main() {
	lines, err := utils.StringArrayToInt(
		strings.Split(strings.TrimSpace(input), "\n"))
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func part1(lines []int) int {
	idCounts := make(map[int]int)
	for _, value := range lines {
		idCounts[value]++
	}

	keys := slices.Collect(maps.Keys(idCounts))

	slices.SortFunc(keys, func(a, b int) int {
		// To sort in descending order, swap a and b in cmp.Compare(scores[b], scores[a])
		return cmp.Compare(idCounts[b], idCounts[a])
	})

	totals := keys[0] * keys[1] * keys[2]

	return totals
}

func part2(lines []int) int {
	idCounts := make(map[int]int)
	for _, value := range lines {
		idCounts[value]++
	}

	keys := slices.Collect(maps.Keys(idCounts))

	slices.SortFunc(keys, func(a, b int) int {
		// To sort in descending order, swap a and b in cmp.Compare(scores[b], scores[a])
		return cmp.Compare(idCounts[a], idCounts[b])
	})

	totals := keys[0] * keys[1] * keys[2]

	return totals
}
