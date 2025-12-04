package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <day>")
		fmt.Println("Example: go run main.go day01")
		os.Exit(1)
	}

	day := os.Args[1]

	switch day {
	case "day01":
		// Run day 1 solution
		fmt.Println("Day 1 solution not yet implemented")
	default:
		fmt.Printf("Day %s not found. Available days: day01\n", day)
		os.Exit(1)
	}
}

