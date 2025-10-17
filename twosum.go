package main

import "fmt"

// twoSum finds two distinct indices in nums that sum to target
// It uses a hash map to achieve O(n) time complexity
func twoSum(nums []int, target int) []int {
	// Create a hash map to store value -> index mappings
	// This allows O(1) lookup time for complements
	numToIndex := make(map[int]int)

	// Iterate through the array once
	for i, num := range nums {
		// Calculate the complement needed to reach target
		complement := target - num

		// Check if complement exists in our map
		// If it does, we found our pair
		if index, exists := numToIndex[complement]; exists {
			// Return the stored index and current index
			// Order doesn't matter according to problem statement
			return []int{index, i}
		}

		// Store current number and its index in the map
		// We do this after the check to avoid using the same element twice
		numToIndex[num] = i
	}

	// This should never happen according to problem constraints
	// which guarantee exactly one solution exists
	return []int{}
}

func main() {
	// Test case 1: Basic example
	nums1 := []int{2, 7, 11, 15}
	target1 := 9
	result1 := twoSum(nums1, target1)
	fmt.Printf("Input: nums = %v, target = %d\n", nums1, target1)
	fmt.Printf("Output: %v\n\n", result1)

	// Test case 2: With negative numbers
	nums2 := []int{3, 2, 4}
	target2 := 6
	result2 := twoSum(nums2, target2)
	fmt.Printf("Input: nums = %v, target = %d\n", nums2, target2)
	fmt.Printf("Output: %v\n\n", result2)

	// Test case 3: With duplicate numbers
	nums3 := []int{3, 3}
	target3 := 6
	result3 := twoSum(nums3, target3)
	fmt.Printf("Input: nums = %v, target = %d\n", nums3, target3)
	fmt.Printf("Output: %v\n\n", result3)

	// Test case 4: With negative numbers
	nums4 := []int{-1, -2, -3, -4, -5}
	target4 := -8
	result4 := twoSum(nums4, target4)
	fmt.Printf("Input: nums = %v, target = %d\n", nums4, target4)
	fmt.Printf("Output: %v\n\n", result4)

	// Test case 5: Larger numbers
	nums5 := []int{1000000000, 1000000000, 999999999, 1}
	target5 := 1999999999
	result5 := twoSum(nums5, target5)
	fmt.Printf("Input: nums = %v, target = %d\n", nums5, target5)
	fmt.Printf("Output: %v\n", result5)
}
