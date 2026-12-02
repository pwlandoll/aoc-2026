package main

import (
	"cmp"
	"maps"
	"slices"
)

type Count struct {
	Key   int
	Value int
}

func day1(input []int, sortFunc func(a, b Count) int) int {
	var output = make(map[int]Count)

	for _, n := range input {
		// If there isn't a Count for this value, create one
		if _, ok := output[n]; !ok {
			output[n] = Count{
				Key:   n,
				Value: 0,
			}
		}
		c := output[n]
		c.Value += 1
		output[n] = c
	}

	counts := slices.Collect(maps.Values(output))

	slices.SortFunc(counts, sortFunc)

	result := 1

	for i := range 3 {
		result = result * counts[i].Key
	}

	return result
}

func Day1Part1(input []int) int {
	return day1(input, func(a, b Count) int {
		return cmp.Compare(a.Value, b.Value) * -1
	})
}

func Day1Part2(input []int) int {
	return day1(input, func(a, b Count) int {
		return cmp.Compare(a.Value, b.Value)
	})
}
