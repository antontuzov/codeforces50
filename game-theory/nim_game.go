package main

import (
	"fmt"
)

// canWinNim determines if the first player can win the Nim game
// In the Nim game, players take turns removing 1-3 stones from a heap
// The player who removes the last stone wins
// Time Complexity: O(1)
// Space Complexity: O(1)
func canWinNim(n int) bool {
	// If the number of stones is divisible by 4, the first player cannot win
	// This is because whatever move the first player makes (1, 2, or 3 stones),
	// the second player can always make a move that brings the total removed to 4
	// This pattern continues until the end, ensuring the second player takes the last stone
	return n%4 != 0
}

// stoneGame determines if Alice can win the stone game
// Players take turns picking stones from either end of a row of piles
// Both players play optimally
// Time Complexity: O(1) - Mathematical solution
// Space Complexity: O(1)
func stoneGame(piles []int) bool {
	// In this specific version of the game where the number of piles is even
	// and the sum of all stones is odd, Alice (the first player) always wins
	// This is because Alice can always choose to take all even-indexed or all odd-indexed piles
	return true
}

// predictTheWinner determines if Player 1 can win the game
// Players take turns picking numbers from either end of an array
// Player 1 starts first, and both play optimally
// Time Complexity: O(n²)
// Space Complexity: O(n²)
func predictTheWinner(nums []int) bool {
	// Use dynamic programming to calculate the maximum score difference
	// dp[i][j] represents the maximum score difference the current player can achieve
	// over the other player in the subarray nums[i:j+1]
	n := len(nums)
	dp := make([][]int, n)
	for i := range dp {
		dp[i] = make([]int, n)
	}

	// Base case: when there's only one element, the current player takes it
	for i := 0; i < n; i++ {
		dp[i][i] = nums[i]
	}

	// Fill the DP table for subarrays of increasing length
	for length := 2; length <= n; length++ {
		for i := 0; i <= n-length; i++ {
			j := i + length - 1
			// The current player can either take nums[i] or nums[j]
			// The score difference is the value taken minus what the opponent can achieve
			// in the remaining subarray
			dp[i][j] = max(nums[i]-dp[i+1][j], nums[j]-dp[i][j-1])
		}
	}

	// If the score difference is non-negative, Player 1 wins or ties
	return dp[0][n-1] >= 0
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// canIWin determines if the first player can force a win in the "1 to maxChoosableInteger" game
// Players take turns choosing numbers from 1 to maxChoosableInteger without replacement
// The first player to reach a total >= desiredTotal wins
// Time Complexity: O(2^n × n) where n = maxChoosableInteger
// Space Complexity: O(2^n)
func canIWin(maxChoosableInteger int, desiredTotal int) bool {
	// If the sum of all numbers is less than desiredTotal, no one can win
	if (maxChoosableInteger*(maxChoosableInteger+1))/2 < desiredTotal {
		return false
	}

	// Use memoization to avoid recalculating the same states
	memo := make(map[int]bool)
	return canIWinHelper(maxChoosableInteger, desiredTotal, 0, memo)
}

// canIWinHelper is the recursive helper function with memoization
func canIWinHelper(maxChoosableInteger, desiredTotal, used int, memo map[int]bool) bool {
	// If we've already calculated this state, return the result
	if result, exists := memo[used]; exists {
		return result
	}

	// Try each unused number
	for i := 0; i < maxChoosableInteger; i++ {
		// Check if the number (i+1) is not used
		if (used & (1 << i)) == 0 {
			// If choosing this number wins the game, or if the opponent cannot win after this move
			if i+1 >= desiredTotal || !canIWinHelper(maxChoosableInteger, desiredTotal-i-1, used|(1<<i), memo) {
				memo[used] = true
				return true
			}
		}
	}

	// If no move leads to a win, current player loses
	memo[used] = false
	return false
}

func main() {
	// Test cases for Nim game
	fmt.Println("Nim Game:")
	fmt.Println("=========")
	nimTestCases := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Println("Stones\tCan First Player Win?")
	fmt.Println("---------------------------")
	for _, n := range nimTestCases {
		result := canWinNim(n)
		fmt.Printf("%d\t%t\n", n, result)
	}

	// Test cases for stone game
	fmt.Println("\nStone Game:")
	fmt.Println("===========")
	piles := []int{5, 3, 7, 10}
	result := stoneGame(piles)
	fmt.Printf("Piles: %v\n", piles)
	fmt.Printf("Alice can win: %t\n", result)

	// Test cases for predict the winner
	fmt.Println("\nPredict the Winner:")
	fmt.Println("===================")
	nums := []int{1, 5, 2}
	result2 := predictTheWinner(nums)
	fmt.Printf("Array: %v\n", nums)
	fmt.Printf("Player 1 can win: %t\n", result2)

	// Additional test case
	nums2 := []int{1, 5, 233, 7}
	result3 := predictTheWinner(nums2)
	fmt.Printf("Array: %v\n", nums2)
	fmt.Printf("Player 1 can win: %t\n", result3)

	// Test cases for can I win
	fmt.Println("\nCan I Win:")
	fmt.Println("==========")
	maxChoosable := 10
	desiredTotal := 11
	result4 := canIWin(maxChoosable, desiredTotal)
	fmt.Printf("Max choosable integer: %d, Desired total: %d\n", maxChoosable, desiredTotal)
	fmt.Printf("First player can force a win: %t\n", result4)

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Nim Game: Mathematical solution based on modulo 4 property")
	fmt.Println("2. Stone Game: First player always wins in the standard version")
	fmt.Println("3. Predict the Winner: Dynamic programming solution calculating score differences")
	fmt.Println("4. Can I Win: Bitmask DP with memoization for state space search")
	fmt.Println("5. Game Theory: Optimal play assumes both players make the best possible moves")
}
