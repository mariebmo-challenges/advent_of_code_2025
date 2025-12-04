package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run create_day.go <day_number>")
		fmt.Println("Example: go run create_day.go 2")
		os.Exit(1)
	}

	dayNum := os.Args[1]
	dayDir := fmt.Sprintf("day%02s", dayNum)

	// Check if directory already exists
	if _, err := os.Stat(dayDir); err == nil {
		fmt.Printf("Directory %s already exists!\n", dayDir)
		os.Exit(1)
	}

	// Create directory
	if err := os.Mkdir(dayDir, 0755); err != nil {
		fmt.Printf("Error creating directory: %v\n", err)
		os.Exit(1)
	}

	// Create main.go
	mainContent := fmt.Sprintf(`package main

import (
	"fmt"
	"log"
	"os"

	"advent_of_code_2025/utils"
)

func main() {
	// Read input file
	inputFile := "%s/input.txt"
	if len(os.Args) > 1 && os.Args[1] == "test" {
		inputFile = "%s/test.txt"
	}

	lines, err := utils.ReadLines(inputFile)
	if err != nil {
		log.Fatalf("Error reading input: %%v", err)
	}

	// Part 1
	part1 := solvePart1(lines)
	fmt.Printf("Part 1: %%d\n", part1)

	// Part 2
	part2 := solvePart2(lines)
	fmt.Printf("Part 2: %%d\n", part2)
}

func solvePart1(lines []string) int {
	// TODO: Implement Part 1 solution
	return 0
}

func solvePart2(lines []string) int {
	// TODO: Implement Part 2 solution
	return 0
}
`, dayDir, dayDir)

	mainPath := filepath.Join(dayDir, "main.go")
	if err := os.WriteFile(mainPath, []byte(mainContent), 0644); err != nil {
		fmt.Printf("Error creating main.go: %v\n", err)
		os.Exit(1)
	}

	// Create input.txt
	inputPath := filepath.Join(dayDir, "input.txt")
	if err := os.WriteFile(inputPath, []byte("// Place your input here\n"), 0644); err != nil {
		fmt.Printf("Error creating input.txt: %v\n", err)
		os.Exit(1)
	}

	// Create test.txt
	testPath := filepath.Join(dayDir, "test.txt")
	if err := os.WriteFile(testPath, []byte("// Place your test input here\n"), 0644); err != nil {
		fmt.Printf("Error creating test.txt: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created day %s structure!\n", dayNum)
	fmt.Printf("Directory: %s/\n", dayDir)
	fmt.Printf("Files created:\n")
	fmt.Printf("  - %s/main.go\n", dayDir)
	fmt.Printf("  - %s/input.txt\n", dayDir)
	fmt.Printf("  - %s/test.txt\n", dayDir)
	fmt.Printf("\nTo run: go run %s/main.go\n", dayDir)
}

