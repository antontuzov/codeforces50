#!/bin/bash

# Script to test all implemented solutions
echo "Testing all Codeforces solutions..."

# Test DP solutions
echo "Testing DP solutions..."
cd dp
echo "Testing fibonacci.go..."
go run fibonacci.go > /dev/null 2>&1 && echo "✅ fibonacci.go works" || echo "❌ fibonacci.go failed"
echo "Testing coin_change_main.go..."
go run coin_change_main.go > /dev/null 2>&1 && echo "✅ coin_change_main.go works" || echo "❌ coin_change_main.go failed"
echo "Testing string_dp.go..."
go run string_dp.go > /dev/null 2>&1 && echo "✅ string_dp.go works" || echo "❌ string_dp.go failed"
cd ..

# Test Graph solutions
echo "Testing Graph solutions..."
cd graph
echo "Testing bfs_shortest_path.go..."
go run bfs_shortest_path.go > /dev/null 2>&1 && echo "✅ bfs_shortest_path.go works" || echo "❌ bfs_shortest_path.go failed"
echo "Testing graph_traversal.go..."
go run graph_traversal.go > /dev/null 2>&1 && echo "✅ graph_traversal.go works" || echo "❌ graph_traversal.go failed"
cd ..

# Test Greedy solutions
echo "Testing Greedy solutions..."
cd greedy
echo "Testing activity_selection.go..."
go run activity_selection.go > /dev/null 2>&1 && echo "✅ activity_selection.go works" || echo "❌ activity_selection.go failed"
echo "Testing greedy_problems.go..."
go run greedy_problems.go > /dev/null 2>&1 && echo "✅ greedy_problems.go works" || echo "❌ greedy_problems.go failed"
cd ..

# Test Math solutions
echo "Testing Math solutions..."
cd math
echo "Testing gcd.go..."
go run gcd.go > /dev/null 2>&1 && echo "✅ gcd.go works" || echo "❌ gcd.go failed"
echo "Testing math_problems.go..."
go run math_problems.go > /dev/null 2>&1 && echo "✅ math_problems.go works" || echo "❌ math_problems.go failed"
cd ..

# Test Data Structures solutions
echo "Testing Data Structures solutions..."
cd data-structures
echo "Testing stack.go..."
go run stack.go > /dev/null 2>&1 && echo "✅ stack.go works" || echo "❌ stack.go failed"
echo "Testing advanced_ds.go..."
go run advanced_ds.go > /dev/null 2>&1 && echo "✅ advanced_ds.go works" || echo "❌ advanced_ds.go failed"
cd ..

# Test Binary Search solutions
echo "Testing Binary Search solutions..."
cd binary-search
echo "Testing binary_search.go..."
go run binary_search.go > /dev/null 2>&1 && echo "✅ binary_search.go works" || echo "❌ binary_search.go failed"
cd ..

# Test String solutions
echo "Testing String solutions..."
cd strings
echo "Testing palindrome.go..."
go run palindrome.go > /dev/null 2>&1 && echo "✅ palindrome.go works" || echo "❌ palindrome.go failed"
cd ..

# Test Bit Manipulation solutions
echo "Testing Bit Manipulation solutions..."
cd bit-manipulation
echo "Testing bit_operations.go..."
go run bit_operations.go > /dev/null 2>&1 && echo "✅ bit_operations.go works" || echo "❌ bit_operations.go failed"
cd ..

# Test Divide and Conquer solutions
echo "Testing Divide and Conquer solutions..."
cd divide-conquer
echo "Testing sorting.go..."
go run sorting.go > /dev/null 2>&1 && echo "✅ sorting.go works" || echo "❌ sorting.go failed"
cd ..

# Test Backtracking solutions
echo "Testing Backtracking solutions..."
cd backtracking
echo "Testing n_queens.go..."
go run n_queens.go > /dev/null 2>&1 && echo "✅ n_queens.go works" || echo "❌ n_queens.go failed"
cd ..

# Test Game Theory solutions
echo "Testing Game Theory solutions..."
cd game-theory
echo "Testing nim_game.go..."
go run nim_game.go > /dev/null 2>&1 && echo "✅ nim_game.go works" || echo "❌ nim_game.go failed"
cd ..

# Test Geometry solutions
echo "Testing Geometry solutions..."
cd geometry
echo "Testing convex_hull.go..."
go run convex_hull.go > /dev/null 2>&1 && echo "✅ convex_hull.go works" || echo "❌ convex_hull.go failed"
cd ..

# Test Two Sum solutions
echo "Testing Two Sum solutions..."
echo "Testing twosum.go..."
go run twosum.go > /dev/null 2>&1 && echo "✅ twosum.go works" || echo "❌ twosum.go failed"
echo "Testing twosum_test.go..."
go test -v > /dev/null 2>&1 && echo "✅ twosum_test.go works" || echo "❌ twosum_test.go failed"

echo "Testing complete!"