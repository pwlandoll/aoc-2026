package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadIntsFromFile(t *testing.T) {
	expected := []int{
		57,
		57,
		55,
		57,
		76,
		78,
		57,
		45,
		43,
		78,
		43,
		76,
		43,
		78,
		57,
		45,
		57,
		76,
		43,
		43,
		76,
	}
	result := loadIntsFromFile("input/test_day1.txt")
	assert.EqualValues(t, expected, result)
}

func TestLoadStringFromFile(t *testing.T) {
	expected := "roygbv"
	result := loadStringFromFile("input/test_day2_1.txt")
	assert.Equal(t, expected, result)
}
