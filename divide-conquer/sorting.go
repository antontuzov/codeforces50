package main

import (
	"fmt"
)

// mergeSort sorts an array using the merge sort algorithm
// Time Complexity: O(n log n)
// Space Complexity: O(n)
func mergeSort(arr []int) []int {
	// Base case: arrays with 0 or 1 elements are already sorted
	if len(arr) <= 1 {
		return arr
	}

	// Divide: split the array into two halves
	mid := len(arr) / 2
	left := mergeSort(arr[:mid])
	right := mergeSort(arr[mid:])

	// Conquer: merge the sorted halves
	return merge(left, right)
}

// merge merges two sorted arrays into one sorted array
func merge(left, right []int) []int {
	// Create result array with combined length
	result := make([]int, 0, len(left)+len(right))

	// Pointers for left and right arrays
	i, j := 0, 0

	// Compare elements and merge in sorted order
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	// Add remaining elements from left array (if any)
	for i < len(left) {
		result = append(result, left[i])
		i++
	}

	// Add remaining elements from right array (if any)
	for j < len(right) {
		result = append(result, right[j])
		j++
	}

	return result
}

// quickSort sorts an array using the quick sort algorithm
// Average Time Complexity: O(n log n)
// Worst Time Complexity: O(n²)
// Space Complexity: O(log n) average case
func quickSort(arr []int) []int {
	// Create a copy to avoid modifying the original array
	result := make([]int, len(arr))
	copy(result, arr)

	// Call the recursive helper function
	quickSortHelper(result, 0, len(result)-1)
	return result
}

// quickSortHelper is the recursive helper function for quick sort
func quickSortHelper(arr []int, low, high int) {
	if low < high {
		// Partition the array and get the pivot index
		pivotIndex := partition(arr, low, high)

		// Recursively sort elements before and after partition
		quickSortHelper(arr, low, pivotIndex-1)
		quickSortHelper(arr, pivotIndex+1, high)
	}
}

// partition partitions the array around a pivot element
func partition(arr []int, low, high int) int {
	// Choose the rightmost element as pivot
	pivot := arr[high]

	// Index of smaller element (indicates right position of pivot)
	i := low - 1

	for j := low; j < high; j++ {
		// If current element is smaller than or equal to pivot
		if arr[j] <= pivot {
			i++                             // Increment index of smaller element
			arr[i], arr[j] = arr[j], arr[i] // Swap elements
		}
	}

	// Place pivot in correct position
	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

// binarySearchInRotatedArray searches for a target in a rotated sorted array
// Time Complexity: O(log n)
// Space Complexity: O(1)
func binarySearchInRotatedArray(arr []int, target int) int {
	left, right := 0, len(arr)-1

	for left <= right {
		mid := left + (right-left)/2

		// Found target
		if arr[mid] == target {
			return mid
		}

		// Left half is sorted
		if arr[left] <= arr[mid] {
			// Target is in left half
			if arr[left] <= target && target < arr[mid] {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else {
			// Right half is sorted
			// Target is in right half
			if arr[mid] < target && target <= arr[right] {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}

	return -1 // Target not found
}

func main() {
	// Test cases for merge sort
	fmt.Println("Merge Sort:")
	fmt.Println("===========")
	arr1 := []int{64, 34, 25, 12, 22, 11, 90, 5}
	fmt.Printf("Original: %v\n", arr1)
	sorted1 := mergeSort(arr1)
	fmt.Printf("Sorted:   %v\n", sorted1)

	// Test cases for quick sort
	fmt.Println("\nQuick Sort:")
	fmt.Println("===========")
	arr2 := []int{64, 34, 25, 12, 22, 11, 90, 5}
	fmt.Printf("Original: %v\n", arr2)
	sorted2 := quickSort(arr2)
	fmt.Printf("Sorted:   %v\n", sorted2)

	// Test case for binary search in rotated array
	fmt.Println("\nBinary Search in Rotated Array:")
	fmt.Println("===============================")
	// Array rotated at index 3: [4, 5, 6, 7, 0, 1, 2]
	rotatedArr := []int{4, 5, 6, 7, 0, 1, 2}
	target := 0
	index := binarySearchInRotatedArray(rotatedArr, target)
	fmt.Printf("Array: %v\n", rotatedArr)
	fmt.Printf("Target: %d\n", target)
	fmt.Printf("Index: %d\n", index)

	// Additional test cases
	testCases := []struct {
		array  []int
		target int
	}{
		{[]int{4, 5, 6, 7, 0, 1, 2}, 3}, // Not found
		{[]int{1}, 1},                   // Single element found
		{[]int{1}, 0},                   // Single element not found
		{[]int{1, 3}, 3},                // Two elements found
	}

	fmt.Println("\nAdditional test cases:")
	for i, tc := range testCases {
		index := binarySearchInRotatedArray(tc.array, tc.target)
		fmt.Printf("Test %d: Array=%v, Target=%d, Index=%d\n", i+1, tc.array, tc.target, index)
	}

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Merge Sort: Divide array into halves, sort recursively, then merge sorted halves")
	fmt.Println("2. Quick Sort: Choose pivot, partition array, sort subarrays recursively")
	fmt.Println("3. Rotated Array Search: Modified binary search that handles rotation by checking which half is sorted")
	fmt.Println("4. Divide and Conquer: Break problem into smaller subproblems, solve recursively, combine solutions")
}
