package main

import (
	"fmt"
)

// countSetBits counts the number of set bits (1s) in the binary representation of a number
// Also known as population count or Hamming weight
// Time Complexity: O(log n) or O(number of bits)
// Space Complexity: O(1)
func countSetBits(n int) int {
	count := 0
	for n > 0 {
		count += n & 1 // Check if last bit is set
		n >>= 1        // Right shift by 1
	}
	return count
}

// countSetBitsBrianKernighan counts set bits using Brian Kernighan's algorithm
// More efficient as it only loops for the number of set bits
// Time Complexity: O(number of set bits)
// Space Complexity: O(1)
func countSetBitsBrianKernighan(n int) int {
	count := 0
	for n > 0 {
		n &= n - 1 // This operation removes the rightmost set bit
		count++
	}
	return count
}

// isPowerOfTwo checks if a number is a power of two
// A number is a power of two if it has exactly one bit set
// Time Complexity: O(1)
// Space Complexity: O(1)
func isPowerOfTwo(n int) bool {
	// Handle edge case: 0 is not a power of two
	if n <= 0 {
		return false
	}
	// For powers of two, n & (n-1) will be 0
	return (n & (n - 1)) == 0
}

// findSingleNumber finds the single number in an array where every other element appears twice
// Uses XOR property: a ^ a = 0 and a ^ 0 = a
// Time Complexity: O(n)
// Space Complexity: O(1)
func findSingleNumber(nums []int) int {
	result := 0
	for _, num := range nums {
		result ^= num // XOR all numbers
	}
	return result // The result will be the single number
}

// swapNumbers swaps two numbers without using temporary variable
// Uses XOR properties
// Time Complexity: O(1)
// Space Complexity: O(1)
func swapNumbers(a, b int) (int, int) {
	// a = a ^ b
	// b = a ^ b = (a ^ b) ^ b = a
	// a = a ^ b = (a ^ b) ^ a = b
	a = a ^ b
	b = a ^ b
	a = a ^ b
	return a, b
}

// reverseBits reverses the bits of a 32-bit unsigned integer
// Time Complexity: O(1) - 32 iterations
// Space Complexity: O(1)
func reverseBits(n uint32) uint32 {
	var result uint32 = 0
	for i := 0; i < 32; i++ {
		// Shift result left and add the least significant bit of n
		result = (result << 1) | (n & 1)
		// Right shift n to process next bit
		n >>= 1
	}
	return result
}

func main() {
	// Test cases for counting set bits
	fmt.Println("Counting Set Bits:")
	fmt.Println("==================")
	testNumbers := []int{0, 1, 7, 8, 15, 16, 255}

	fmt.Println("Number\tBinary\t\tSet Bits (Standard)\tSet Bits (Brian Kernighan)")
	fmt.Println("-----------------------------------------------------------------")
	for _, num := range testNumbers {
		binary := fmt.Sprintf("%b", num)
		standard := countSetBits(num)
		bk := countSetBitsBrianKernighan(num)
		fmt.Printf("%d\t%08s\t\t%d\t\t\t%d\n", num, binary, standard, bk)
	}

	// Test cases for power of two
	fmt.Println("\nPower of Two Check:")
	fmt.Println("==================")
	powerOfTwoTest := []int{1, 2, 3, 4, 8, 16, 17, 32, 64, 100}

	fmt.Println("Number\tIs Power of Two")
	fmt.Println("---------------------")
	for _, num := range powerOfTwoTest {
		result := isPowerOfTwo(num)
		fmt.Printf("%d\t%t\n", num, result)
	}

	// Test case for finding single number
	fmt.Println("\nFinding Single Number:")
	fmt.Println("=====================")
	nums := []int{4, 1, 2, 1, 2} // 4 appears once, others appear twice
	single := findSingleNumber(nums)
	fmt.Printf("Array: %v\n", nums)
	fmt.Printf("Single number: %d\n", single)

	// Test case for swapping numbers
	fmt.Println("\nSwapping Numbers:")
	fmt.Println("=================")
	a, b := 10, 20
	fmt.Printf("Before swap: a = %d, b = %d\n", a, b)
	a, b = swapNumbers(a, b)
	fmt.Printf("After swap: a = %d, b = %d\n", a, b)

	// Test case for reversing bits
	fmt.Println("\nReversing Bits:")
	fmt.Println("===============")
	var n uint32 = 43261596 // Binary: 00000010100101000001111010011100
	reversed := reverseBits(n)
	fmt.Printf("Original: %032b (%d)\n", n, n)
	fmt.Printf("Reversed: %032b (%d)\n", reversed, reversed)

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Set Bits Counting: Two approaches - standard (check each bit) and Brian Kernighan (remove set bits)")
	fmt.Println("2. Power of Two: Numbers with exactly one bit set, using n & (n-1) == 0 property")
	fmt.Println("3. XOR Properties: a ^ a = 0, a ^ 0 = a, used for finding single number")
	fmt.Println("4. Bit Swapping: Using XOR to swap without temporary variables")
	fmt.Println("5. Bit Reversal: Processing each bit and building the result in reverse order")
}
