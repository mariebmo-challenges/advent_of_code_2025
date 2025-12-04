# Go Quick Reference for Advent of Code

## Common Operations

### String Operations
```go
import "strings"

// Split by delimiter
parts := strings.Split("a,b,c", ",")  // ["a", "b", "c"]

// Join strings
joined := strings.Join([]string{"a", "b", "c"}, ",")  // "a,b,c"

// Trim whitespace
trimmed := strings.TrimSpace("  hello  ")  // "hello"

// Replace
replaced := strings.ReplaceAll("hello world", "world", "Go")  // "hello Go"

// Contains
if strings.Contains("hello", "ell") {  // true
    // ...
}

// HasPrefix / HasSuffix
if strings.HasPrefix("hello", "he") {  // true
    // ...
}
```

### Number Conversions
```go
import "strconv"

// String to int
num, err := strconv.Atoi("123")  // 123, nil

// String to int64
num64, err := strconv.ParseInt("123", 10, 64)

// Int to string
str := strconv.Itoa(123)  // "123"

// String to float
f, err := strconv.ParseFloat("3.14", 64)
```

### Slices (Arrays)
```go
// Create
nums := []int{1, 2, 3}
nums := make([]int, 0)  // Empty slice

// Append
nums = append(nums, 4)

// Length
length := len(nums)

// Access
first := nums[0]
last := nums[len(nums)-1]

// Slice
sub := nums[1:3]  // Elements from index 1 to 2 (exclusive)

// Iterate
for i, num := range nums {
    fmt.Printf("%d: %d\n", i, num)
}

// Iterate without index
for _, num := range nums {
    fmt.Println(num)
}
```

### Maps (Dictionaries)
```go
// Create
m := make(map[string]int)
m := map[string]int{"a": 1, "b": 2}

// Set
m["key"] = 42

// Get
value := m["key"]  // Returns zero value if key doesn't exist

// Check existence
if value, ok := m["key"]; ok {
    // Key exists, value is set
}

// Delete
delete(m, "key")

// Iterate
for key, value := range m {
    fmt.Printf("%s: %d\n", key, value)
}
```

### Sorting
```go
import "sort"

// Sort ints
nums := []int{3, 1, 4, 1, 5}
sort.Ints(nums)  // [1, 1, 3, 4, 5]

// Sort strings
strs := []string{"c", "a", "b"}
sort.Strings(strs)  // ["a", "b", "c"]

// Custom sort
sort.Slice(nums, func(i, j int) bool {
    return nums[i] > nums[j]  // Descending
})
```

### Regular Expressions
```go
import "regexp"

// Compile pattern
re := regexp.MustCompile(`\d+`)

// Find all matches
matches := re.FindAllString("abc123def456", -1)  // ["123", "456"]

// Find first match
match := re.FindString("abc123def")  // "123"

// Find submatches (groups)
re := regexp.MustCompile(`(\d+)-(\d+)`)
matches := re.FindStringSubmatch("123-456")  // ["123-456", "123", "456"]
```

### Common Algorithms

**GCD (Greatest Common Divisor)**
```go
func gcd(a, b int) int {
    for b != 0 {
        a, b = b, a%b
    }
    return a
}
```

**LCM (Least Common Multiple)**
```go
func lcm(a, b int) int {
    return a * b / gcd(a, b)
}
```

**Manhattan Distance**
```go
func manhattan(x1, y1, x2, y2 int) int {
    return utils.Abs(x1-x2) + utils.Abs(y1-y2)
}
```

**Set (using map)**
```go
set := make(map[int]bool)
set[1] = true
set[2] = true

// Check membership
if set[1] {
    // 1 is in set
}
```

### Grid/2D Array Operations
```go
// Create 2D slice
grid := make([][]int, height)
for i := range grid {
    grid[i] = make([]int, width)
}

// Access
value := grid[row][col]

// Directions (up, down, left, right)
directions := [][]int{
    {-1, 0},  // up
    {1, 0},   // down
    {0, -1},  // left
    {0, 1},   // right
}

// Check bounds
if row >= 0 && row < len(grid) && col >= 0 && col < len(grid[0]) {
    // Valid position
}
```

### Useful Patterns

**Parse line with multiple values**
```go
var a, b, c int
fmt.Sscanf(line, "%d %d %d", &a, &b, &c)
```

**Split and convert to ints**
```go
parts := strings.Split(line, ",")
var nums []int
for _, part := range parts {
    num, _ := strconv.Atoi(strings.TrimSpace(part))
    nums = append(nums, num)
}
```

**Count occurrences**
```go
counts := make(map[rune]int)
for _, char := range "hello" {
    counts[char]++
}
```

**Reverse slice**
```go
for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
    slice[i], slice[j] = slice[j], slice[i]
}
```

