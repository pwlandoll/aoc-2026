package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay1Part1(t *testing.T) {
	expected := 186276
	data := loadIntsFromFile("input/test_day1.txt")
	result := Day1Part1(data)
	assert.Equal(t, expected, result)
}

func TestDay1Part2(t *testing.T) {
	expected := 193050
	data := loadIntsFromFile("input/test_day1.txt")
	result := Day1Part2(data)
	assert.Equal(t, expected, result)
}
