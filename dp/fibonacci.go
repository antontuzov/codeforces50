package main

import (
	"fmt"
)

// fibonacci calculates the nth Fibonacci number using dynamic programming
// This is a classic DP problem demonstrating memoization
//
// Time Complexity: O(n)
// Space Complexity: O(n)
func fibonacci(n int) int {
	// Handle base cases
	if n <= 1 {
		return n
	}

	// Create a memoization array to store computed values
	// This prevents redundant calculations
	memo := make([]int, n+1)
	memo[0] = 0
	memo[1] = 1

	// Build the solution bottom-up
	// Each Fibonacci number is the sum of the two preceding ones
	for i := 2; i <= n; i++ {
		memo[i] = memo[i-1] + memo[i-2]
	}

	return memo[n]
}

// fibonacciOptimized calculates the nth Fibonacci number with optimized space
// Instead of storing all values, we only keep track of the last two
//
// Time Complexity: O(n)
// Space Complexity: O(1)
func fibonacciOptimized(n int) int {
	// Handle base cases
	if n <= 1 {
		return n
	}

	// Only store the last two values to optimize space
	prev2 := 0 // F(0)
	prev1 := 1 // F(1)

	// Calculate iteratively, keeping only the last two values
	for i := 2; i <= n; i++ {
		current := prev1 + prev2
		prev2 = prev1
		prev1 = current
	}

	return prev1
}

func main() {
	// Test cases
	testCases := []int{0, 1, 2, 3, 4, 5, 10, 15, 20}

	fmt.Println("Fibonacci Sequence:")
	fmt.Println("n\tStandard DP\tOptimized")
	fmt.Println("---------------------------")

	for _, n := range testCases {
		stdResult := fibonacci(n)
		optResult := fibonacciOptimized(n)
		fmt.Printf("%d\t%d\t\t%d\n", n, stdResult, optResult)
	}

	// Demonstrate the efficiency difference for larger numbers
	largeN := 40
	fmt.Printf("\nFibonacci(%d):\n", largeN)
	fmt.Printf("Standard DP: %d\n", fibonacci(largeN))
	fmt.Printf("Optimized: %d\n", fibonacciOptimized(largeN))
}
