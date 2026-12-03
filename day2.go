package main

import (
	"slices"
)

var ORDER []rune = []rune("roygbv")

func distance(a, b rune) int {
	if a == 0 || b == 0 {
		return 0
	}
	apos := slices.Index(ORDER, a)
	bpos := slices.Index(ORDER, b)
	for {
		if apos == -1 || bpos == -1 {
			return 0
		}
		if bpos > apos {
			break
		}
		bpos += 6
	}
	return (bpos - apos)
}

func Day2Part1(input string) int {
	result := 0
	var prev rune
	var current rune = []rune("r")[0]
	for _, char := range input {
		prev = current
		current = char
		result += distance(prev, current)
	}

	return result
}

func Day2Part2(input string) int {
	result := 0
	runes := []rune(input)
	start := runes[0]
	counts := make(map[rune]int)
	for _, r := range runes {
		if _, ok := counts[r]; !ok {
			counts[r] = 0
		}
		counts[r] += 1
	}
	if counts[start] != 0 {
		result += 6 * (counts[start] - 1)
	}

	return result
}
