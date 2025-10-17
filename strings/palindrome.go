package main

import (
	"fmt"
)

// expandAroundCenter expands around the center to find the longest palindrome
// This is a helper function for the expand around centers approach
func expandAroundCenter(s string, left, right int) int {
	// Expand as long as characters match and indices are valid
	for left >= 0 && right < len(s) && s[left] == s[right] {
		left--
		right++
	}
	// Return length of palindrome (right-left-1)
	return right - left - 1
}

// longestPalindrome finds the longest palindromic substring using expand around centers approach
// Time Complexity: O(n²)
// Space Complexity: O(1)
func longestPalindrome(s string) string {
	// Handle edge cases
	if len(s) <= 1 {
		return s
	}

	start := 0
	maxLen := 1

	// Try each position as a potential center
	for i := 0; i < len(s); i++ {
		// Check for odd length palindromes (center is at i)
		len1 := expandAroundCenter(s, i, i)

		// Check for even length palindromes (center is between i and i+1)
		len2 := expandAroundCenter(s, i, i+1)

		// Get the maximum of the two
		currentMax := len1
		if len2 > len1 {
			currentMax = len2
		}

		// Update global maximum if needed
		if currentMax > maxLen {
			maxLen = currentMax
			// Calculate new start position
			start = i - (currentMax-1)/2
		}
	}

	return s[start : start+maxLen]
}

// isPalindrome checks if a string is a palindrome
// Time Complexity: O(n)
// Space Complexity: O(1)
func isPalindrome(s string) bool {
	left, right := 0, len(s)-1

	for left < right {
		if s[left] != s[right] {
			return false
		}
		left++
		right--
	}
	return true
}

// countPalindromes counts all palindromic substrings in a string
// Time Complexity: O(n²)
// Space Complexity: O(1)
func countPalindromes(s string) int {
	count := 0

	// For each possible center
	for i := 0; i < len(s); i++ {
		// Count odd length palindromes (center at i)
		count += countPalindromesAroundCenter(s, i, i)

		// Count even length palindromes (center between i and i+1)
		count += countPalindromesAroundCenter(s, i, i+1)
	}

	return count
}

// countPalindromesAroundCenter counts palindromes expanding around a center
func countPalindromesAroundCenter(s string, left, right int) int {
	count := 0

	// Expand as long as characters match
	for left >= 0 && right < len(s) && s[left] == s[right] {
		count++
		left--
		right++
	}

	return count
}

func main() {
	// Test cases for longest palindrome
	testCases := []string{
		"babad",    // Expected: "bab" or "aba"
		"cbbd",     // Expected: "bb"
		"a",        // Expected: "a"
		"ac",       // Expected: "a" or "c"
		"racecar",  // Expected: "racecar"
		"abcdef",   // Expected: "a" (or any single character)
		"abacabad", // Expected: "abacaba"
	}

	fmt.Println("Longest Palindromic Substring:")
	fmt.Println("==============================")
	for _, s := range testCases {
		result := longestPalindrome(s)
		fmt.Printf("Input: \"%s\" -> Output: \"%s\"\n", s, result)
	}

	// Test cases for palindrome checking
	palindromeTestCases := []string{
		"racecar",
		"hello",
		"madam",
		"a",
		"abcba",
		"abcd",
	}

	fmt.Println("\nPalindrome Checking:")
	fmt.Println("===================")
	for _, s := range palindromeTestCases {
		result := isPalindrome(s)
		fmt.Printf("\"%s\" is palindrome: %t\n", s, result)
	}

	// Test cases for counting palindromes
	countTestCases := []string{
		"abc",   // Expected: 3 (a, b, c)
		"aaa",   // Expected: 6 (a, a, a, aa, aa, aaa)
		"abcba", // Expected: 7 (a, b, c, b, a, bcb, abcba)
	}

	fmt.Println("\nCounting Palindromic Substrings:")
	fmt.Println("================================")
	for _, s := range countTestCases {
		count := countPalindromes(s)
		fmt.Printf("\"%s\" has %d palindromic substrings\n", s, count)
	}

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Expand Around Centers: For each possible center, expand outward while characters match")
	fmt.Println("2. Two Types of Centers: Odd length (single character) and even length (between characters)")
	fmt.Println("3. Palindrome Checking: Compare characters from both ends moving inward")
	fmt.Println("4. Counting Palindromes: For each center, count how many palindromes can be formed")
}
