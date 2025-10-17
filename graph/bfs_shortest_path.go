package main

import (
	"fmt"
)

// Graph represents an adjacency list representation of a graph
type Graph struct {
	vertices int
	adjList  [][]int
}

// NewGraph creates a new graph with v vertices
func NewGraph(v int) *Graph {
	return &Graph{
		vertices: v,
		adjList:  make([][]int, v),
	}
}

// AddEdge adds an undirected edge between vertices u and v
func (g *Graph) AddEdge(u, v int) {
	g.adjList[u] = append(g.adjList[u], v)
	g.adjList[v] = append(g.adjList[v], u)
}

// BFS finds the shortest path between source and destination using Breadth-First Search
// Returns the distance and the actual path
//
// Time Complexity: O(V + E) where V is vertices and E is edges
// Space Complexity: O(V)
func (g *Graph) BFS(src, dest int) (int, []int) {
	// Handle edge case
	if src == dest {
		return 0, []int{src}
	}

	// Initialize visited array, distance array, and parent array for path reconstruction
	visited := make([]bool, g.vertices)
	distance := make([]int, g.vertices)
	parent := make([]int, g.vertices)

	// Initialize all distances to -1 (unreachable)
	for i := 0; i < g.vertices; i++ {
		distance[i] = -1
		parent[i] = -1
	}

	// Initialize BFS queue with source vertex
	queue := []int{src}
	visited[src] = true
	distance[src] = 0

	// BFS traversal
	for len(queue) > 0 {
		// Dequeue vertex
		current := queue[0]
		queue = queue[1:]

		// Visit all neighbors
		for _, neighbor := range g.adjList[current] {
			// If not visited
			if !visited[neighbor] {
				visited[neighbor] = true
				distance[neighbor] = distance[current] + 1
				parent[neighbor] = current
				queue = append(queue, neighbor)

				// If we reached destination, reconstruct path and return
				if neighbor == dest {
					path := g.reconstructPath(parent, src, dest)
					return distance[dest], path
				}
			}
		}
	}

	// If destination is unreachable
	return -1, []int{}
}

// reconstructPath builds the actual path from source to destination using parent array
func (g *Graph) reconstructPath(parent []int, src, dest int) []int {
	path := []int{}
	current := dest

	// Backtrack from destination to source using parent array
	for current != -1 {
		path = append([]int{current}, path...)
		current = parent[current]
	}

	return path
}

func main() {
	// Create a sample graph
	//     0
	//    / \
	//   1   2
	//  /   / \
	// 3   4   5
	//
	// Expected shortest path from 0 to 5: 0 -> 2 -> 5 (distance: 2)

	graph := NewGraph(6)
	graph.AddEdge(0, 1)
	graph.AddEdge(0, 2)
	graph.AddEdge(1, 3)
	graph.AddEdge(2, 4)
	graph.AddEdge(2, 5)

	// Test cases
	testCases := []struct {
		src, dest int
	}{
		{0, 5}, // Expected: distance 2, path [0, 2, 5]
		{3, 4}, // Expected: distance 3, path [3, 1, 0, 2, 4]
		{1, 1}, // Expected: distance 0, path [1]
		{3, 5}, // Expected: distance 3, path [3, 1, 0, 2, 5]
	}

	fmt.Println("BFS Shortest Path in Graph:")
	fmt.Println("Source\tDestination\tDistance\tPath")
	fmt.Println("---------------------------------------------")

	for _, tc := range testCases {
		distance, path := graph.BFS(tc.src, tc.dest)
		fmt.Printf("%d\t%d\t\t%d\t\t%v\n", tc.src, tc.dest, distance, path)
	}

	// Detailed example
	fmt.Printf("\nDetailed example - Shortest path from 0 to 5:\n")
	distance, path := graph.BFS(0, 5)
	fmt.Printf("Distance: %d\n", distance)
	fmt.Printf("Path: %v\n", path)
}
