# Dynamic Programming Problems

This folder contains solutions to dynamic programming problems from Codeforces.

## Problems

1. **Fibonacci Sequence** ([fibonacci.go](fibonacci.go)) - Classic DP problem demonstrating memoization and space optimization techniques.

2. **Coin Change** ([coin_change_main.go](coin_change_main.go)) - Find the minimum number of coins needed to make a given amount.

3. **String DP Algorithms** ([string_dp.go](string_dp.go)) - Longest common subsequence, longest common substring, and edit distance.

## Techniques Covered

- **Memoization**: Storing results of expensive function calls and returning the cached result when the same inputs occur again.
- **Tabulation**: Bottom-up approach building solutions from smaller subproblems.
- **Space Optimization**: Reducing space complexity by only keeping necessary information.
- **2D Dynamic Programming**: Solving string algorithms with 2D tables.

## Running Solutions

```bash
# Fibonacci
go run fibonacci.go

# Coin Change
go run coin_change_main.go

# String DP Algorithms
go run string_dp.go
```