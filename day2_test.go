package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDistance(t *testing.T) {
	assert.Equal(t, 1, distance(ORDER[0], ORDER[1]))
	assert.Equal(t, 3, distance(ORDER[1], ORDER[4]))
	assert.Equal(t, 6, distance(ORDER[4], ORDER[4]))
	assert.Equal(t, 1, distance(ORDER[4], ORDER[5]))
	assert.Equal(t, 5, distance(ORDER[5], ORDER[4]))
}

func TestDay2Part1(t *testing.T) {
	assert.Equal(t, 11, Day2Part1(loadStringFromFile("input/test_day2_1.txt")))
	assert.Equal(t, 30, Day2Part1(loadStringFromFile("input/test_day2_2.txt")))
	assert.Equal(t, 35, Day2Part1(loadStringFromFile("input/test_day2_3.txt")))
}

// func TestDay2Part2(t *testing.T) {
// 	assert.Equal(t, 33, Day2Part2("vrvbvg"))
// 	assert.Equal(t, 55, Day2Part2("groovyyoyo"))
// 	assert.Equal(t, 103, Day2Part2("roygbvroygbvroygbv"))
// }
