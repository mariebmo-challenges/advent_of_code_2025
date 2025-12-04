package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ReadLines reads all lines from a file and returns them as a slice of strings
func ReadLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file %s: %w", filename, err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file %s: %w", filename, err)
	}

	return lines, nil
}

// ReadFile reads the entire file content as a single string
func ReadFile(filename string) (string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("error reading file %s: %w", filename, err)
	}
	return strings.TrimSpace(string(content)), nil
}

// ReadLinesAsInts reads lines from a file and converts them to integers
func ReadLinesAsInts(filename string) ([]int, error) {
	lines, err := ReadLines(filename)
	if err != nil {
		return nil, err
	}

	var ints []int
	for _, line := range lines {
		var num int
		if _, err := fmt.Sscanf(line, "%d", &num); err != nil {
			return nil, fmt.Errorf("error parsing line '%s' as int: %w", line, err)
		}
		ints = append(ints, num)
	}

	return ints, nil
}

