// Nashir Nizamudeen 251ADB122
// Resources used: A Tour of Go - https://go.dev/tour/

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	StudentName    = "Nashir"
	StudentSurname = "Nizamudeen"
	StudentID      = "251ADB122"
)

// Reference: Type conversions
// https://go.dev/tour/basics/13
func ChunkCount(n int) int {
	count := int(math.Ceil(math.Sqrt(float64(n))))

	if count < 4 {
		return 4
	}

	return count
}

// Reference: Slices
// https://go.dev/tour/moretypes/8
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		end := start + size

		// Give the extra numbers to the first chunks.
		if i < extra {
			end++
		}

		chunks[i] = nums[start:end]
		start = end
	}

	return chunks
}

// Reference: Appending to a slice
// https://go.dev/tour/moretypes/15
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	// Add any remaining numbers.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// Merge the sorted chunks in pairs.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	for len(chunks) > 1 {
		merged := make([][]int, 0)

		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				pair := MergeTwo(chunks[i], chunks[i+1])
				merged = append(merged, pair)
			} else {
				merged = append(merged, chunks[i])
			}
		}

		chunks = merged
	}

	return chunks[0]
}

// Reference: Goroutines and channels
// https://go.dev/tour/concurrency/1
// https://go.dev/tour/concurrency/2
func SortChunks(chunks [][]int, sortFn func([]int)) {
	done := make(chan bool)

	for _, chunk := range chunks {
		go func(part []int) {
			sortFn(part)
			done <- true
		}(chunk)
	}

	// Wait until every chunk has finished sorting.
	for range chunks {
		<-done
	}
}

// Reference: Creating a slice with make
// https://go.dev/tour/moretypes/13
func ConcurrentSort(nums []int) []int {
	// Copy the numbers to keep the original slice unchanged.
	numbers := make([]int, len(nums))
	copy(numbers, nums)

	k := ChunkCount(len(numbers))
	chunks := SplitChunks(numbers, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// Reference: Errors
// https://go.dev/tour/methods/19
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := make([]int, 0)

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q", i+1, line,
			)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
