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

// AddEdge adds a directed edge from u to v
func (g *Graph) AddEdge(u, v int) {
	g.adjList[u] = append(g.adjList[u], v)
}

// DFS performs depth-first search from a given vertex
// Returns the order of visited vertices
func (g *Graph) DFS(start int) []int {
	visited := make([]bool, g.vertices)
	result := []int{}

	// Recursive helper function
	var dfsHelper func(int)
	dfsHelper = func(v int) {
		visited[v] = true
		result = append(result, v)

		// Visit all neighbors
		for _, neighbor := range g.adjList[v] {
			if !visited[neighbor] {
				dfsHelper(neighbor)
			}
		}
	}

	dfsHelper(start)
	return result
}

// BFS performs breadth-first search from a given vertex
// Returns the order of visited vertices
func (g *Graph) BFS(start int) []int {
	visited := make([]bool, g.vertices)
	queue := []int{start}
	visited[start] = true
	result := []int{}

	for len(queue) > 0 {
		// Dequeue vertex
		v := queue[0]
		queue = queue[1:]
		result = append(result, v)

		// Enqueue all unvisited neighbors
		for _, neighbor := range g.adjList[v] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return result
}

// hasCycle detects if there is a cycle in a directed graph using DFS
// Returns true if a cycle exists, false otherwise
func (g *Graph) hasCycle() bool {
	// 0: unvisited, 1: visiting (in recursion stack), 2: visited
	state := make([]int, g.vertices)

	// Helper function for DFS
	var isCyclic func(int) bool
	isCyclic = func(v int) bool {
		if state[v] == 1 {
			// Back edge found - cycle detected
			return true
		}

		if state[v] == 2 {
			// Already processed
			return false
		}

		// Mark as being processed
		state[v] = 1

		// Visit all neighbors
		for _, neighbor := range g.adjList[v] {
			if isCyclic(neighbor) {
				return true
			}
		}

		// Mark as processed
		state[v] = 2
		return false
	}

	// Check for cycles starting from each unvisited vertex
	for i := 0; i < g.vertices; i++ {
		if state[i] == 0 {
			if isCyclic(i) {
				return true
			}
		}
	}

	return false
}

// topologicalSort performs topological sort on a directed acyclic graph (DAG)
// Returns the topological order or nil if the graph has a cycle
func (g *Graph) topologicalSort() []int {
	// Check if graph has cycle
	if g.hasCycle() {
		return nil // Cannot perform topological sort on cyclic graph
	}

	visited := make([]bool, g.vertices)
	stack := []int{}

	// Helper function for DFS
	var dfs func(int)
	dfs = func(v int) {
		visited[v] = true

		// Visit all neighbors first
		for _, neighbor := range g.adjList[v] {
			if !visited[neighbor] {
				dfs(neighbor)
			}
		}

		// Push current vertex to stack after visiting neighbors
		stack = append(stack, v)
	}

	// Perform DFS from all unvisited vertices
	for i := 0; i < g.vertices; i++ {
		if !visited[i] {
			dfs(i)
		}
	}

	// Reverse the stack to get topological order
	result := make([]int, len(stack))
	for i := 0; i < len(stack); i++ {
		result[i] = stack[len(stack)-1-i]
	}

	return result
}

func main() {
	// Create a sample graph
	// 0 -> 1 -> 3
	// |    |
	// v    v
	// 2 -> 4
	graph := NewGraph(5)
	graph.AddEdge(0, 1)
	graph.AddEdge(0, 2)
	graph.AddEdge(1, 3)
	graph.AddEdge(1, 4)
	graph.AddEdge(2, 4)

	fmt.Println("Graph Traversal Algorithms:")
	fmt.Println("==========================")

	// Test DFS
	dfsResult := graph.DFS(0)
	fmt.Printf("DFS from vertex 0: %v\n", dfsResult)

	// Test BFS
	bfsResult := graph.BFS(0)
	fmt.Printf("BFS from vertex 0: %v\n", bfsResult)

	// Test cycle detection
	hasCycle := graph.hasCycle()
	fmt.Printf("Graph has cycle: %t\n", hasCycle)

	// Test topological sort
	topoSort := graph.topologicalSort()
	fmt.Printf("Topological sort: %v\n", topoSort)

	// Create a cyclic graph for testing
	// 0 -> 1 -> 2
	// ^         |
	// |_________|
	cyclicGraph := NewGraph(3)
	cyclicGraph.AddEdge(0, 1)
	cyclicGraph.AddEdge(1, 2)
	cyclicGraph.AddEdge(2, 0)

	fmt.Println("\nCyclic Graph Tests:")
	cyclicHasCycle := cyclicGraph.hasCycle()
	fmt.Printf("Cyclic graph has cycle: %t\n", cyclicHasCycle)

	cyclicTopoSort := cyclicGraph.topologicalSort()
	fmt.Printf("Topological sort of cyclic graph: %v\n", cyclicTopoSort)

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. DFS: Depth-First Search explores as far as possible along each branch before backtracking")
	fmt.Println("2. BFS: Breadth-First Search explores all neighbors at the present depth before going deeper")
	fmt.Println("3. Cycle Detection: Uses three states (unvisited, visiting, visited) to detect back edges")
	fmt.Println("4. Topological Sort: Linear ordering of vertices such that for every directed edge uv, u comes before v")
}
