package main

import (
	"fmt"
)

// coinChange finds the minimum number of coins needed to make up a given amount
// Uses dynamic programming for optimal solution
//
// Time Complexity: O(amount * len(coins))
// Space Complexity: O(amount)
func coinChange(coins []int, amount int) int {
	// Handle edge cases
	if amount == 0 {
		return 0
	}

	// Create DP array where dp[i] represents minimum coins needed for amount i
	// Initialize with amount+1 (a value larger than any possible solution)
	dp := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		dp[i] = amount + 1 // Use amount+1 as infinity
	}

	// Base case: 0 coins needed to make amount 0
	dp[0] = 0

	// Fill the DP array
	for i := 1; i <= amount; i++ {
		// Try each coin denomination
		for _, coin := range coins {
			// If coin value is not greater than current amount
			if coin <= i {
				// Update with minimum coins needed
				dp[i] = min(dp[i], dp[i-coin]+1)
			}
		}
	}

	// If dp[amount] is still amount+1, it means it's impossible to make that amount
	if dp[amount] > amount {
		return -1
	}

	return dp[amount]
}

// min returns the smaller of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func coinChangeMain() {
	// Test cases
	testCases := []struct {
		coins  []int
		amount int
	}{
		{[]int{1, 3, 4}, 6},      // Expected: 2 (3+3)
		{[]int{2}, 3},            // Expected: -1 (impossible)
		{[]int{1}, 0},            // Expected: 0
		{[]int{1, 2, 5}, 11},     // Expected: 3 (5+5+1)
		{[]int{2, 5, 10, 1}, 27}, // Expected: 4 (10+10+5+2)
	}

	fmt.Println("Coin Change Problem:")
	fmt.Println("Coins\t\tAmount\tResult")
	fmt.Println("--------------------------------")

	for _, tc := range testCases {
		result := coinChange(tc.coins, tc.amount)
		fmt.Printf("%v\t%d\t%d\n", tc.coins, tc.amount, result)
	}

	// Additional example with detailed explanation
	coins := []int{1, 3, 4}
	amount := 6
	result := coinChange(coins, amount)
	fmt.Printf("\nDetailed example:\n")
	fmt.Printf("Coins: %v, Amount: %d\n", coins, amount)
	fmt.Printf("Minimum coins needed: %d\n", result)
	fmt.Printf("One possible solution: ", result)

	// Show one possible combination (this is additional logic not required for the problem)
	if result != -1 && result != 0 {
		tempAmount := amount
		for tempAmount > 0 {
			for _, coin := range coins {
				if coin <= tempAmount && coinChange(coins, tempAmount) == coinChange(coins, tempAmount-coin)+1 {
					fmt.Printf("%d ", coin)
					tempAmount -= coin
					break
				}
			}
		}
		fmt.Printf("\n")
	}
}
