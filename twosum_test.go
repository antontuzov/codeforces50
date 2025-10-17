package main

import (
	"testing"
)

// TestTwoSum runs unit tests for the twoSum function
func TestTwoSum(t *testing.T) {
	// Define test cases as structs
	tests := []struct {
		name     string
		nums     []int
		target   int
		expected []int
	}{
		{
			name:     "Basic case",
			nums:     []int{2, 7, 11, 15},
			target:   9,
			expected: []int{0, 1},
		},
		{
			name:     "Different positions",
			nums:     []int{3, 2, 4},
			target:   6,
			expected: []int{1, 2},
		},
		{
			name:     "Duplicate numbers",
			nums:     []int{3, 3},
			target:   6,
			expected: []int{0, 1},
		},
		{
			name:     "Negative numbers",
			nums:     []int{-1, -2, -3, -4, -5},
			target:   -8,
			expected: []int{2, 4},
		},
		{
			name:     "Large numbers",
			nums:     []int{1000000000, 1000000000, 999999999, 1},
			target:   1999999999,
			expected: []int{1, 2},
		},
	}

	// Run each test case
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := twoSum(tt.nums, tt.target)

			// Validate that we got exactly 2 indices
			if len(result) != 2 {
				t.Errorf("Expected 2 indices, got %d", len(result))
				return
			}

			// Validate that the indices are within bounds
			if result[0] < 0 || result[0] >= len(tt.nums) || result[1] < 0 || result[1] >= len(tt.nums) {
				t.Errorf("Indices out of bounds: %v for array of length %d", result, len(tt.nums))
				return
			}

			// Validate that the values at those indices sum to target
			sum := tt.nums[result[0]] + tt.nums[result[1]]
			if sum != tt.target {
				t.Errorf("Values at indices %v sum to %d, expected %d", result, sum, tt.target)
				return
			}

			// Validate that the indices are different
			if result[0] == result[1] {
				t.Errorf("Same index used twice: %v", result)
				return
			}
		})
	}
}

// BenchmarkTwoSum runs a benchmark for the twoSum function
func BenchmarkTwoSum(b *testing.B) {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	target := 15

	for i := 0; i < b.N; i++ {
		twoSum(nums, target)
	}
}
