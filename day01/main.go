package main

import (
	"fmt"
	"log"
	"os"

	"advent_of_code_2025/utils"
)

func main() {
	// Read input file
	// Input files are typically named like: day01/input.txt or day01/test.txt
	inputFile := "day01/input.txt"
	if len(os.Args) > 1 && os.Args[1] == "test" {
		inputFile = "day01/test.txt"
	}

	lines, err := utils.ReadLines(inputFile)
	if err != nil {
		log.Fatalf("Error reading input: %v", err)
	}

	// Part 1
	part1 := solvePart1(lines)
	fmt.Printf("Part 1: %d\n", part1)

	// Part 2
	part2 := solvePart2(lines)
	fmt.Printf("Part 2: %d\n", part2)
}

func solvePart1(lines []string) int {
	// TODO: Implement Part 1 solution
	// Example: return the number of lines
	return len(lines)
}

func solvePart2(lines []string) int {
	// TODO: Implement Part 2 solution
	// Example: return the number of lines
	return len(lines)
}

