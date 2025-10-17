package main

import (
	"fmt"
	"math"
)

// sieveOfEratosthenes generates all prime numbers up to n using the Sieve of Eratosthenes
// Time Complexity: O(n log log n)
// Space Complexity: O(n)
func sieveOfEratosthenes(n int) []int {
	// Create a boolean array and initialize all entries as true
	prime := make([]bool, n+1)
	for i := 2; i <= n; i++ {
		prime[i] = true
	}

	// Mark non-primes
	for p := 2; p*p <= n; p++ {
		// If prime[p] is not changed, then it is a prime
		if prime[p] {
			// Update all multiples of p
			for i := p * p; i <= n; i += p {
				prime[i] = false
			}
		}
	}

	// Collect all prime numbers
	primes := []int{}
	for i := 2; i <= n; i++ {
		if prime[i] {
			primes = append(primes, i)
		}
	}

	return primes
}

// primeFactors finds all prime factors of a number
// Time Complexity: O(sqrt(n))
// Space Complexity: O(log n)
func primeFactors(n int) []int {
	factors := []int{}

	// Print the number of 2s that divide n
	for n%2 == 0 {
		factors = append(factors, 2)
		n = n / 2
	}

	// n must be odd at this point
	for i := 3; i <= int(math.Sqrt(float64(n))); i += 2 {
		// While i divides n, add i and divide n
		for n%i == 0 {
			factors = append(factors, i)
			n = n / i
		}
	}

	// This condition is to handle the case when n is a prime number
	// greater than 2
	if n > 2 {
		factors = append(factors, n)
	}

	return factors
}

// gcdExtended finds gcd of two numbers and also finds coefficients x and y
// such that ax + by = gcd(a, b)
func gcdExtended(a, b int) (int, int, int) {
	// Base case
	if a == 0 {
		return b, 0, 1
	}

	gcd, x1, y1 := gcdExtended(b%a, a)

	// Update x and y using results of recursive call
	x := y1 - (b/a)*x1
	y := x1

	return gcd, x, y
}

// modInverse finds modular multiplicative inverse of 'a' under modulo 'm'
// Returns -1 if inverse doesn't exist
func modInverse(a, m int) int {
	gcd, x, _ := gcdExtended(a, m)
	if gcd != 1 {
		return -1 // Modular inverse doesn't exist
	}

	// Make sure the result is positive
	return (x%m + m) % m
}

// powerMod calculates (base^exp) % mod efficiently using binary exponentiation
// Time Complexity: O(log exp)
// Space Complexity: O(1)
func powerMod(base, exp, mod int) int {
	result := 1
	base = base % mod

	for exp > 0 {
		// If exp is odd, multiply base with result
		if exp%2 == 1 {
			result = (result * base) % mod
		}

		// Now exp must be even
		exp = exp >> 1 // exp = exp/2
		base = (base * base) % mod
	}

	return result
}

// fibonacciMatrix computes nth Fibonacci number using matrix exponentiation
// Time Complexity: O(log n)
// Space Complexity: O(log n)
func fibonacciMatrix(n int) int {
	if n <= 1 {
		return n
	}

	// Matrix multiplication function
	multiply := func(F, M [2][2]int) [2][2]int {
		x := F[0][0]*M[0][0] + F[0][1]*M[1][0]
		y := F[0][0]*M[0][1] + F[0][1]*M[1][1]
		z := F[1][0]*M[0][0] + F[1][1]*M[1][0]
		w := F[1][0]*M[0][1] + F[1][1]*M[1][1]
		return [2][2]int{{x, y}, {z, w}}
	}

	// Matrix power function (iterative approach to avoid recursion issues)
	power := func(F [2][2]int, n int) [2][2]int {
		if n == 1 {
			return F
		}

		// Initialize result as identity matrix
		result := [2][2]int{{1, 0}, {0, 1}}
		base := F

		// Binary exponentiation
		for n > 0 {
			if n%2 == 1 {
				result = multiply(result, base)
			}
			base = multiply(base, base)
			n = n / 2
		}

		return result
	}

	F := [2][2]int{{1, 1}, {1, 0}}
	result := power(F, n)
	return result[0][0]
}

func main() {
	// Test cases for Sieve of Eratosthenes
	fmt.Println("Sieve of Eratosthenes:")
	fmt.Println("=====================")
	primes := sieveOfEratosthenes(30)
	fmt.Printf("Prime numbers up to 30: %v\n", primes)

	// Test cases for prime factors
	fmt.Println("\nPrime Factors:")
	fmt.Println("=============")
	n := 315
	factors := primeFactors(n)
	fmt.Printf("Prime factors of %d: %v\n", n, factors)

	// Test cases for extended GCD
	fmt.Println("\nExtended GCD:")
	fmt.Println("============")
	a, b := 35, 15
	gcd, x, y := gcdExtended(a, b)
	fmt.Printf("GCD of %d and %d: %d\n", a, b, gcd)
	fmt.Printf("Coefficients: %d * %d + %d * %d = %d\n", a, x, b, y, gcd)

	// Test cases for modular inverse
	fmt.Println("\nModular Inverse:")
	fmt.Println("===============")
	a, m := 3, 11
	inverse := modInverse(a, m)
	fmt.Printf("Modular inverse of %d under modulo %d: %d\n", a, m, inverse)

	// Test cases for modular exponentiation
	fmt.Println("\nModular Exponentiation:")
	fmt.Println("======================")
	base, exp, mod := 2, 10, 1000
	result := powerMod(base, exp, mod)
	fmt.Printf("(%d^%d) mod %d = %d\n", base, exp, mod, result)

	// Test cases for Fibonacci using matrix exponentiation
	fmt.Println("\nFibonacci (Matrix Method):")
	fmt.Println("========================")
	for i := 0; i <= 10; i++ {
		fib := fibonacciMatrix(i)
		fmt.Printf("F(%d) = %d\n", i, fib)
	}

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Sieve of Eratosthenes: Efficient algorithm to find all primes up to n")
	fmt.Println("2. Prime Factors: Finding all prime factors of a number")
	fmt.Println("3. Extended GCD: Finding GCD and coefficients for linear combination")
	fmt.Println("4. Modular Inverse: Finding multiplicative inverse under modulo")
	fmt.Println("5. Modular Exponentiation: Efficiently computing (base^exp) mod m")
	fmt.Println("6. Fibonacci Matrix: Computing Fibonacci numbers using matrix exponentiation")
}
