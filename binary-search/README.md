# Binary Search Problems

This folder contains solutions to binary search problems from Codeforces.

## Problems

1. **Binary Search Implementation** ([binary_search.go](file:///Users/admin/Documents/Forbest/codeforces50/binary-search/binary_search.go)) - Implementation of binary search with variations including lower bound and upper bound.

## Techniques Covered

- **Divide and Conquer**: Binary search eliminates half of the search space with each iteration.
- **Bounds Searching**: Finding the first or last position where an element can be inserted while maintaining sorted order.
- **Overflow Prevention**: Using `left + (right-left)/2` instead of `(left+right)/2` to prevent integer overflow.
- **Iterative vs Recursive**: Both implementations with their respective time and space complexities.

## Running Solutions

```bash
# Binary search implementation
go run binary_search.go
```