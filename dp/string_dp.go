package main

import (
	"fmt"
)

// longestCommonSubsequence finds the length of the longest common subsequence between two strings
// Time Complexity: O(m*n) where m and n are lengths of the two strings
// Space Complexity: O(m*n)
func longestCommonSubsequence(text1 string, text2 string) int {
	m, n := len(text1), len(text2)
	
	// Create a 2D DP array
	// dp[i][j] represents the length of LCS of text1[0:i] and text2[0:j]
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	
	// Fill the DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			// If characters match, add 1 to the LCS of the remaining substrings
			if text1[i-1] == text2[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				// If characters don't match, take the maximum of excluding either character
				dp[i][j] = max(dp[i-1][j], dp[i][j-1])
			}
		}
	}
	
	return dp[m][n]
}

// longestCommonSubstring finds the length of the longest common substring between two strings
// Time Complexity: O(m*n)
// Space Complexity: O(m*n)
func longestCommonSubstring(s1, s2 string) int {
	m, n := len(s1), len(s2)
	
	// Create a 2D DP array
	// dp[i][j] represents the length of longest common suffix ending at s1[i-1] and s2[j-1]
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	
	maxLength := 0
	
	// Fill the DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if s1[i-1] == s2[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
				maxLength = max(maxLength, dp[i][j])
			} else {
				dp[i][j] = 0
			}
		}
	}
	
	return maxLength
}

// editDistance calculates the minimum number of operations required to convert word1 to word2
// Operations allowed: insert, delete, replace
// Time Complexity: O(m*n)
// Space Complexity: O(m*n)
func editDistance(word1 string, word2 string) int {
	m, n := len(word1), len(word2)
	
	// Create a 2D DP array
	// dp[i][j] represents the minimum operations to convert word1[0:i] to word2[0:j]
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	
	// Initialize base cases
	// Converting empty string to word2[0:j] requires j insertions
	for j := 0; j <= n; j++ {
		dp[0][j] = j
	}
	
	// Converting word1[0:i] to empty string requires i deletions
	for i := 0; i <= m; i++ {
		dp[i][0] = i
	}
	
	// Fill the DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if word1[i-1] == word2[j-1] {
				// Characters match, no operation needed
				dp[i][j] = dp[i-1][j-1]
			} else {
				// Take minimum of three operations:
				// 1. Replace: dp[i-1][j-1] + 1
				// 2. Delete: dp[i-1][j] + 1
				// 3. Insert: dp[i][j-1] + 1
				dp[i][j] = 1 + min(dp[i-1][j-1], minDP(dp[i-1][j], dp[i][j-1]))
			}
		}
	}
	
	return dp[m][n]
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// min returns the minimum of two integers
func minDP(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	// Test cases for longest common subsequence
	fmt.Println("Longest Common Subsequence:")
	fmt.Println("===========================")
	text1 := "abcde"
	text2 := "ace"
	lcs := longestCommonSubsequence(text1, text2)
	fmt.Printf("Text1: \"%s\", Text2: \"%s\"\n", text1, text2)
	fmt.Printf("LCS Length: %d\n", lcs)

	// Additional test case
	text1 = "abc"
	text2 = "abc"
	lcs = longestCommonSubsequence(text1, text2)
	fmt.Printf("Text1: \"%s\", Text2: \"%s\"\n", text1, text2)
	fmt.Printf("LCS Length: %d\n", lcs)

	// Test cases for longest common substring
	fmt.Println("\nLongest Common Substring:")
	fmt.Println("========================")
	s1 := "abcdxyz"
	s2 := "xyzabcd"
	lcsstr := longestCommonSubstring(s1, s2)
	fmt.Printf("String1: \"%s\", String2: \"%s\"\n", s1, s2)
	fmt.Printf("LCS Substring Length: %d\n", lcsstr)

	// Test cases for edit distance
	fmt.Println("\nEdit Distance:")
	fmt.Println("==============")
	word1 := "horse"
	word2 := "ros"
	distance := editDistance(word1, word2)
	fmt.Printf("Word1: \"%s\", Word2: \"%s\"\n", word1, word2)
	fmt.Printf("Edit Distance: %d\n", distance)

	// Additional test case
	word1 = "intention"
	word2 = "execution"
	distance = editDistance(word1, word2)
	fmt.Printf("Word1: \"%s\", Word2: \"%s\"\n", word1, word2)
	fmt.Printf("Edit Distance: %d\n", distance)

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Longest Common Subsequence: Find the longest sequence common to both strings (not necessarily contiguous)")
	fmt.Println("2. Longest Common Substring: Find the longest substring common to both strings (contiguous)")
	fmt.Println("3. Edit Distance: Minimum operations (insert, delete, replace) to transform one string to another")
	fmt.Println("4. Dynamic Programming: All solutions use 2D DP tables to store intermediate results")
}