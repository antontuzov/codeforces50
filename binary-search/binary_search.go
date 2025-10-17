package main

import (
	"fmt"
)

// binarySearch finds the index of target in a sorted array using binary search
// Returns the index if found, -1 otherwise
//
// Time Complexity: O(log n)
// Space Complexity: O(1)
func binarySearch(arr []int, target int) int {
	left, right := 0, len(arr)-1

	// Continue while there's a valid search space
	for left <= right {
		// Calculate mid to avoid integer overflow
		mid := left + (right-left)/2

		// Found target
		if arr[mid] == target {
			return mid
		}

		// Target is in the right half
		if arr[mid] < target {
			left = mid + 1
		} else {
			// Target is in the left half
			right = mid - 1
		}
	}

	// Target not found
	return -1
}

// binarySearchRecursive finds the index of target in a sorted array using recursive binary search
// Returns the index if found, -1 otherwise
//
// Time Complexity: O(log n)
// Space Complexity: O(log n) due to recursion stack
func binarySearchRecursive(arr []int, target, left, right int) int {
	// Base case: search space exhausted
	if left > right {
		return -1
	}

	// Calculate mid to avoid integer overflow
	mid := left + (right-left)/2

	// Found target
	if arr[mid] == target {
		return mid
	}

	// Recursively search in appropriate half
	if arr[mid] < target {
		return binarySearchRecursive(arr, target, mid+1, right)
	}
	return binarySearchRecursive(arr, target, left, mid-1)
}

// lowerBound finds the first position where target can be inserted to keep array sorted
// Returns the index of first element >= target
func lowerBound(arr []int, target int) int {
	left, right := 0, len(arr)

	for left < right {
		mid := left + (right-left)/2
		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return left
}

// upperBound finds the last position where target can be inserted to keep array sorted
// Returns the index of first element > target
func upperBound(arr []int, target int) int {
	left, right := 0, len(arr)

	for left < right {
		mid := left + (right-left)/2
		if arr[mid] <= target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return left
}

func main() {
	// Test array (must be sorted for binary search)
	arr := []int{1, 3, 5, 7, 9, 11, 13, 15, 17, 19}

	fmt.Println("Binary Search Demo:")
	fmt.Println("==================")
	fmt.Printf("Array: %v\n\n", arr)

	// Test cases for binary search
	testCases := []int{1, 7, 15, 20, 0, 10}

	fmt.Println("Standard Binary Search:")
	fmt.Println("Target\tIndex\tFound")
	fmt.Println("-------------------")
	for _, target := range testCases {
		index := binarySearch(arr, target)
		found := index != -1
		fmt.Printf("%d\t%d\t%t\n", target, index, found)
	}

	// Test cases for recursive binary search
	fmt.Println("\nRecursive Binary Search:")
	fmt.Println("Target\tIndex\tFound")
	fmt.Println("-------------------")
	for _, target := range testCases {
		index := binarySearchRecursive(arr, target, 0, len(arr)-1)
		found := index != -1
		fmt.Printf("%d\t%d\t%t\n", target, index, found)
	}

	// Test cases for lower and upper bounds
	boundTestCases := []int{5, 6, 10, 20}

	fmt.Println("\nLower and Upper Bounds:")
	fmt.Println("Target\tLower\tUpper\tElements in range")
	fmt.Println("----------------------------------------")
	for _, target := range boundTestCases {
		lower := lowerBound(arr, target)
		upper := upperBound(arr, target)
		count := upper - lower
		fmt.Printf("%d\t%d\t%d\t%d\n", target, lower, upper, count)
	}

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Binary Search: Divide and conquer approach, eliminates half search space each iteration")
	fmt.Println("2. Lower Bound: First position where element >= target can be inserted")
	fmt.Println("3. Upper Bound: First position where element > target can be inserted")
	fmt.Println("4. Range Count: Number of elements equal to target = upperBound - lowerBound")
}
