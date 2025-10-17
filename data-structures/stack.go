package main

import (
	"errors"
	"fmt"
)

// Stack represents a stack data structure implemented using a slice
type Stack struct {
	items []int
}

// NewStack creates and returns a new empty stack
func NewStack() *Stack {
	return &Stack{
		items: make([]int, 0),
	}
}

// Push adds an element to the top of the stack
// Time Complexity: O(1) amortized
// Space Complexity: O(1)
func (s *Stack) Push(item int) {
	s.items = append(s.items, item)
}

// Pop removes and returns the top element from the stack
// Returns an error if the stack is empty
// Time Complexity: O(1) amortized
// Space Complexity: O(1)
func (s *Stack) Pop() (int, error) {
	// Check if stack is empty
	if s.IsEmpty() {
		return 0, errors.New("stack is empty")
	}

	// Get the last element
	index := len(s.items) - 1
	item := s.items[index]

	// Remove the last element
	s.items = s.items[:index]

	return item, nil
}

// Peek returns the top element without removing it
// Returns an error if the stack is empty
// Time Complexity: O(1)
// Space Complexity: O(1)
func (s *Stack) Peek() (int, error) {
	// Check if stack is empty
	if s.IsEmpty() {
		return 0, errors.New("stack is empty")
	}

	// Return the last element
	return s.items[len(s.items)-1], nil
}

// IsEmpty checks if the stack is empty
// Time Complexity: O(1)
// Space Complexity: O(1)
func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

// Size returns the number of elements in the stack
// Time Complexity: O(1)
// Space Complexity: O(1)
func (s *Stack) Size() int {
	return len(s.items)
}

// String returns a string representation of the stack
func (s *Stack) String() string {
	if s.IsEmpty() {
		return "[]"
	}

	result := "["
	for i, item := range s.items {
		if i > 0 {
			result += " "
		}
		result += fmt.Sprintf("%d", item)
	}
	result += "]"
	return result
}

func main() {
	// Create a new stack
	stack := NewStack()

	// Demonstrate stack operations
	fmt.Println("Stack Data Structure Demo:")
	fmt.Println("=========================")

	// Push operations
	fmt.Println("Pushing elements: 10, 20, 30, 40")
	stack.Push(10)
	stack.Push(20)
	stack.Push(30)
	stack.Push(40)

	fmt.Printf("Stack after pushes: %s\n", stack.String())
	fmt.Printf("Stack size: %d\n", stack.Size())

	// Peek operation
	if top, err := stack.Peek(); err == nil {
		fmt.Printf("Top element (peek): %d\n", top)
	} else {
		fmt.Printf("Error peeking: %v\n", err)
	}

	// Pop operations
	fmt.Println("\nPop operations:")
	for i := 0; i < 3; i++ {
		if item, err := stack.Pop(); err == nil {
			fmt.Printf("Popped: %d, Stack now: %s\n", item, stack.String())
		} else {
			fmt.Printf("Error popping: %v\n", err)
		}
	}

	// Final state
	fmt.Printf("\nFinal stack: %s\n", stack.String())
	fmt.Printf("Final size: %d\n", stack.Size())

	// Try to pop from empty stack
	fmt.Println("\nTrying to pop from nearly empty stack:")
	for i := 0; i < 3; i++ {
		if item, err := stack.Pop(); err == nil {
			fmt.Printf("Popped: %d\n", item)
		} else {
			fmt.Printf("Error: %v\n", err)
		}
	}
}
