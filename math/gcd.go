package main

import (
	"fmt"
)

// gcd calculates the Greatest Common Divisor of two numbers using Euclidean algorithm
// The Euclidean algorithm is based on the principle that the GCD of two numbers
// does not change if the larger number is replaced by its difference with the smaller number
//
// Time Complexity: O(log(min(a,b)))
// Space Complexity: O(1)
func gcd(a, b int) int {
	// Handle negative numbers
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}

	// Euclidean algorithm
	for b != 0 {
		temp := b
		b = a % b
		a = temp
	}
	return a
}

// gcdRecursive calculates GCD using recursive approach
// This is a more intuitive implementation of the same algorithm
func gcdRecursive(a, b int) int {
	// Handle negative numbers
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}

	// Base case
	if b == 0 {
		return a
	}

	// Recursive case
	return gcdRecursive(b, a%b)
}

// lcm calculates the Least Common Multiple using the relationship: LCM(a,b) = |a*b| / GCD(a,b)
func lcm(a, b int) int {
	// Handle edge cases
	if a == 0 || b == 0 {
		return 0
	}

	// Calculate LCM using GCD
	return (a * b) / gcd(a, b)
}

// extendedGCD implements the Extended Euclidean Algorithm
// It returns gcd(a,b) and coefficients x,y such that ax + by = gcd(a,b)
func extendedGCD(a, b int) (int, int, int) {
	// Handle negative numbers
	if a < 0 || b < 0 {
		// For simplicity, we'll work with positive numbers
		origA, origB := a, b
		if a < 0 {
			a = -a
		}
		if b < 0 {
			b = -b
		}

		g, x, y := extendedGCDHelper(a, b)

		// Adjust coefficients based on original signs
		if origA < 0 {
			x = -x
		}
		if origB < 0 {
			y = -y
		}
		return g, x, y
	}

	return extendedGCDHelper(a, b)
}

// extendedGCDHelper is the core implementation of Extended Euclidean Algorithm
func extendedGCDHelper(a, b int) (int, int, int) {
	// Base case
	if b == 0 {
		return a, 1, 0
	}

	// Recursive call
	g, x1, y1 := extendedGCDHelper(b, a%b)

	// Update coefficients
	x := y1
	y := x1 - (a/b)*y1

	return g, x, y
}

func main() {
	// Test cases for GCD
	gcdTestCases := [][2]int{
		{48, 18},    // Expected: 6
		{100, 25},   // Expected: 25
		{17, 13},    // Expected: 1 (coprime)
		{0, 5},      // Expected: 5
		{-12, 8},    // Expected: 4
		{1071, 462}, // Expected: 21
	}

	fmt.Println("GCD Calculations:")
	fmt.Println("a\tb\tIterative\tRecursive")
	fmt.Println("--------------------------------")

	for _, tc := range gcdTestCases {
		iterative := gcd(tc[0], tc[1])
		recursive := gcdRecursive(tc[0], tc[1])
		fmt.Printf("%d\t%d\t%d\t\t%d\n", tc[0], tc[1], iterative, recursive)
	}

	// Test cases for LCM
	lcmTestCases := [][2]int{
		{12, 18}, // Expected: 36
		{4, 6},   // Expected: 12
		{17, 13}, // Expected: 221 (coprime numbers)
		{0, 5},   // Expected: 0
	}

	fmt.Println("\nLCM Calculations:")
	fmt.Println("a\tb\tLCM")
	fmt.Println("----------------")
	for _, tc := range lcmTestCases {
		result := lcm(tc[0], tc[1])
		fmt.Printf("%d\t%d\t%d\n", tc[0], tc[1], result)
	}

	// Test cases for Extended GCD
	extendedGCDTestCases := [][2]int{
		{30, 18}, // 30*(-1) + 18*2 = 6
		{35, 15}, // 35*1 + 15*(-2) = 5
		{17, 13}, // 17*3 + 13*(-4) = 1
	}

	fmt.Println("\nExtended GCD (ax + by = gcd):")
	fmt.Println("a\tb\tgcd\tx\ty\tVerification")
	fmt.Println("----------------------------------------")
	for _, tc := range extendedGCDTestCases {
		g, x, y := extendedGCD(tc[0], tc[1])
		verification := tc[0]*x + tc[1]*y
		fmt.Printf("%d\t%d\t%d\t%d\t%d\t%d\n", tc[0], tc[1], g, x, y, verification)
	}

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. GCD (Greatest Common Divisor): The largest positive integer that divides both numbers without remainder.")
	fmt.Println("2. LCM (Least Common Multiple): The smallest positive integer that is divisible by both numbers.")
	fmt.Println("3. Extended GCD: Finds coefficients x,y such that ax + by = gcd(a,b).")
}
