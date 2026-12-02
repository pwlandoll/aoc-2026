package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	fmt.Println(Day1Part1(loadIntsFromFile("input/day1.txt")))
	fmt.Println(Day1Part2(loadIntsFromFile("input/day1.txt")))
}

func loadIntsFromFile(path string) []int {
	data_file, _ := os.Open(path)
	defer data_file.Close()

	result := make([]int, 0)

	scanner := bufio.NewScanner(data_file)
	for scanner.Scan() {
		line := scanner.Text()
		value, _ := strconv.Atoi(line)
		result = append(result, value)
	}

	if err := scanner.Err(); err != nil {
		return result
	}

	return result
}
