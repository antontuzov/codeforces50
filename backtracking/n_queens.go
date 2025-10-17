package main

import (
	"fmt"
)

// solveNQueens solves the N-Queens problem using backtracking
// Returns all possible distinct solutions
// Time Complexity: O(N!)
// Space Complexity: O(N²)
func solveNQueens(n int) [][]string {
	// Result to store all valid board configurations
	result := [][]string{}

	// Create an empty board
	board := make([][]rune, n)
	for i := range board {
		board[i] = make([]rune, n)
		for j := range board[i] {
			board[i][j] = '.'
		}
	}

	// Start backtracking from row 0
	backtrackNQueens(board, 0, &result)

	return result
}

// backtrackNQueens is the recursive backtracking function
func backtrackNQueens(board [][]rune, row int, result *[][]string) {
	// Base case: if we've placed queens in all rows, we found a solution
	if row == len(board) {
		// Convert board to string representation and add to result
		solution := make([]string, len(board))
		for i, row := range board {
			solution[i] = string(row)
		}
		*result = append(*result, solution)
		return
	}

	// Try placing a queen in each column of the current row
	for col := 0; col < len(board); col++ {
		// Check if it's safe to place a queen at board[row][col]
		if isSafe(board, row, col) {
			// Place the queen
			board[row][col] = 'Q'

			// Recursively place queens in the next row
			backtrackNQueens(board, row+1, result)

			// Backtrack: remove the queen (restore the board)
			board[row][col] = '.'
		}
	}
}

// isSafe checks if it's safe to place a queen at board[row][col]
func isSafe(board [][]rune, row, col int) bool {
	// Check column (vertical)
	for i := 0; i < row; i++ {
		if board[i][col] == 'Q' {
			return false
		}
	}

	// Check upper-left diagonal
	for i, j := row-1, col-1; i >= 0 && j >= 0; i, j = i-1, j-1 {
		if board[i][j] == 'Q' {
			return false
		}
	}

	// Check upper-right diagonal
	for i, j := row-1, col+1; i >= 0 && j < len(board); i, j = i-1, j+1 {
		if board[i][j] == 'Q' {
			return false
		}
	}

	return true
}

// generateParentheses generates all combinations of well-formed parentheses
// Time Complexity: O(4^n / sqrt(n)) - Catalan number
// Space Complexity: O(4^n / sqrt(n))
func generateParentheses(n int) []string {
	result := []string{}
	backtrackParentheses(n, 0, 0, "", &result)
	return result
}

// backtrackParentheses is the recursive backtracking function for parentheses
func backtrackParentheses(n, open, close int, current string, result *[]string) {
	// Base case: if we've used all parentheses
	if len(current) == 2*n {
		*result = append(*result, current)
		return
	}

	// Add opening parenthesis if we haven't used all
	if open < n {
		backtrackParentheses(n, open+1, close, current+"(", result)
	}

	// Add closing parenthesis if it won't exceed opening ones
	if close < open {
		backtrackParentheses(n, open, close+1, current+")", result)
	}
}

// permute generates all possible permutations of an array
// Time Complexity: O(n! × n)
// Space Complexity: O(n)
func permute(nums []int) [][]int {
	result := [][]int{}
	backtrackPermute(nums, 0, &result)
	return result
}

// backtrackPermute is the recursive backtracking function for permutations
func backtrackPermute(nums []int, start int, result *[][]int) {
	// Base case: if we've fixed all positions
	if start == len(nums) {
		// Make a copy of the current permutation
		perm := make([]int, len(nums))
		copy(perm, nums)
		*result = append(*result, perm)
		return
	}

	// Try each element at the current position
	for i := start; i < len(nums); i++ {
		// Swap elements at start and i
		nums[start], nums[i] = nums[i], nums[start]

		// Recursively generate permutations for the rest
		backtrackPermute(nums, start+1, result)

		// Backtrack: restore the original order
		nums[start], nums[i] = nums[i], nums[start]
	}
}

func main() {
	// Test case for N-Queens (4-Queens)
	fmt.Println("N-Queens Problem (N=4):")
	fmt.Println("======================")
	solutions := solveNQueens(4)
	fmt.Printf("Found %d solutions:\n\n", len(solutions))

	for i, solution := range solutions {
		fmt.Printf("Solution %d:\n", i+1)
		for _, row := range solution {
			fmt.Println(row)
		}
		fmt.Println()
	}

	// Test case for generating parentheses
	fmt.Println("Generate Parentheses (n=3):")
	fmt.Println("==========================")
	parentheses := generateParentheses(3)
	fmt.Printf("Found %d combinations:\n", len(parentheses))
	for i, p := range parentheses {
		fmt.Printf("%d. %s\n", i+1, p)
	}

	// Test case for permutations
	fmt.Println("\nPermutations:")
	fmt.Println("=============")
	nums := []int{1, 2, 3}
	perms := permute(nums)
	fmt.Printf("Permutations of %v:\n", nums)
	for i, perm := range perms {
		fmt.Printf("%d. %v\n", i+1, perm)
	}

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. N-Queens: Place N queens on an N×N chessboard such that no two queens attack each other")
	fmt.Println("2. Parentheses Generation: Generate all valid combinations of n pairs of parentheses")
	fmt.Println("3. Permutations: Generate all possible arrangements of elements in an array")
	fmt.Println("4. Backtracking: Try partial solutions and abandon them if they cannot lead to a valid solution")
}
