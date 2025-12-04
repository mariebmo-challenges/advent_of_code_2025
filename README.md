# Advent of Code 2025 - Go Solutions

This repository contains my solutions to the Advent of Code 2025 challenges, written in Go.

## Prerequisites

### Installing Go

1. **Download Go**: Visit [https://go.dev/dl/](https://go.dev/dl/) and download the installer for Windows
2. **Install**: Run the installer and follow the instructions
3. **Verify Installation**: Open a new terminal and run:
   ```bash
   go version
   ```
   You should see something like `go version go1.21.x windows/amd64`

### Setting up the Project

1. **Initialize the module** (if not already done):
   ```bash
   go mod init advent_of_code_2025
   ```

2. **Verify everything works**:
   ```bash
   go run day01/main.go
   ```

## Project Structure

```
advent_of_code_2025/
├── go.mod              # Go module file
├── main.go             # Main entry point (optional)
├── utils/              # Utility functions
│   ├── input.go        # File reading utilities
│   └── math.go         # Math helper functions
├── day01/              # Day 1 solution
│   ├── main.go         # Day 1 solution code
│   ├── input.txt       # Your puzzle input
│   └── test.txt        # Test input (optional)
└── dayXX/              # Template for future days
```

## How to Use

### Running a Solution

To run a day's solution:

```bash
# Run with actual input
go run day01/main.go

# Run with test input
go run day01/main.go test
```

### Creating a New Day

1. Create a new directory: `day02/`, `day03/`, etc.
2. Copy the structure from `day01/`:
   ```bash
   # On Windows PowerShell
   Copy-Item -Path day01 -Destination day02 -Recurse
   ```
3. Update the file paths in the new `main.go` file
4. Add your input to `dayXX/input.txt`

### Using Utility Functions

The `utils` package provides helpful functions:

```go
import "advent_of_code_2025/utils"

// Read all lines from a file
lines, err := utils.ReadLines("day01/input.txt")

// Read entire file as string
content, err := utils.ReadFile("day01/input.txt")

// Read lines as integers
numbers, err := utils.ReadLinesAsInts("day01/input.txt")

// Math utilities
max := utils.Max(5, 10)  // 10
min := utils.Min(5, 10)  // 5
abs := utils.Abs(-5)     // 5
sum := utils.Sum([]int{1, 2, 3})  // 6
```

## Go Basics for Advent of Code

### Common Patterns

**Reading Input:**
```go
lines, err := utils.ReadLines("input.txt")
if err != nil {
    log.Fatalf("Error: %v", err)
}
```

**Iterating over lines:**
```go
for _, line := range lines {
    // Process each line
}
```

**String manipulation:**
```go
// Split string
parts := strings.Split(line, ",")

// Trim whitespace
trimmed := strings.TrimSpace(line)

// Convert string to int
num, err := strconv.Atoi(line)
```

**Working with slices:**
```go
// Create slice
numbers := []int{1, 2, 3}

// Append
numbers = append(numbers, 4)

// Length
length := len(numbers)
```

**Maps (dictionaries):**
```go
// Create map
counts := make(map[string]int)

// Set value
counts["key"] = 1

// Get value
value := counts["key"]

// Check if key exists
if val, ok := counts["key"]; ok {
    // Key exists, val is the value
}
```

## Tips

- Start with the test input to verify your logic
- Use `fmt.Printf` for debugging: `fmt.Printf("Debug: %v\n", variable)`
- Go has excellent documentation: [https://pkg.go.dev/std](https://pkg.go.dev/std)
- Common packages you'll use:
  - `strings` - String manipulation
  - `strconv` - String conversions
  - `sort` - Sorting
  - `regexp` - Regular expressions
  - `math` - Math functions

## Resources

- [Go Tour](https://go.dev/tour/) - Interactive Go tutorial
- [Effective Go](https://go.dev/doc/effective_go) - Go best practices
- [Go by Example](https://gobyexample.com/) - Code examples
- [Advent of Code](https://adventofcode.com/2025) - The challenges

Happy coding! 🎄
