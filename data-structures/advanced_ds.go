package main

import (
	"fmt"
)

// TreeNode represents a node in a binary tree
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// ListNode represents a node in a singly linked list
type ListNode struct {
	Val  int
	Next *ListNode
}

// Queue represents a queue data structure
type Queue struct {
	items []int
}

// NewQueue creates a new empty queue
func NewQueue() *Queue {
	return &Queue{items: make([]int, 0)}
}

// Enqueue adds an element to the rear of the queue
func (q *Queue) Enqueue(item int) {
	q.items = append(q.items, item)
}

// Dequeue removes and returns the front element from the queue
func (q *Queue) Dequeue() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

// IsEmpty checks if the queue is empty
func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

// Size returns the number of elements in the queue
func (q *Queue) Size() int {
	return len(q.items)
}

// Heap represents a min-heap data structure
type Heap struct {
	items []int
}

// NewHeap creates a new empty heap
func NewHeap() *Heap {
	return &Heap{items: make([]int, 0)}
}

// Insert adds an element to the heap
func (h *Heap) Insert(value int) {
	h.items = append(h.items, value)
	h.heapifyUp(len(h.items) - 1)
}

// heapifyUp maintains the heap property by moving an element up
func (h *Heap) heapifyUp(index int) {
	for index > 0 {
		parentIndex := (index - 1) / 2
		if h.items[index] >= h.items[parentIndex] {
			break
		}
		h.items[index], h.items[parentIndex] = h.items[parentIndex], h.items[index]
		index = parentIndex
	}
}

// ExtractMin removes and returns the minimum element from the heap
func (h *Heap) ExtractMin() (int, bool) {
	if len(h.items) == 0 {
		return 0, false
	}

	min := h.items[0]
	lastIndex := len(h.items) - 1
	h.items[0] = h.items[lastIndex]
	h.items = h.items[:lastIndex]

	if len(h.items) > 0 {
		h.heapifyDown(0)
	}

	return min, true
}

// heapifyDown maintains the heap property by moving an element down
func (h *Heap) heapifyDown(index int) {
	lastIndex := len(h.items) - 1
	for {
		leftChildIndex := 2*index + 1
		rightChildIndex := 2*index + 2
		smallestIndex := index

		if leftChildIndex <= lastIndex && h.items[leftChildIndex] < h.items[smallestIndex] {
			smallestIndex = leftChildIndex
		}

		if rightChildIndex <= lastIndex && h.items[rightChildIndex] < h.items[smallestIndex] {
			smallestIndex = rightChildIndex
		}

		if smallestIndex == index {
			break
		}

		h.items[index], h.items[smallestIndex] = h.items[smallestIndex], h.items[index]
		index = smallestIndex
	}
}

// Trie represents a trie (prefix tree) data structure
type Trie struct {
	children map[rune]*Trie
	isEnd    bool
}

// NewTrie creates a new empty trie
func NewTrie() *Trie {
	return &Trie{children: make(map[rune]*Trie)}
}

// Insert adds a word to the trie
func (t *Trie) Insert(word string) {
	node := t
	for _, char := range word {
		if node.children[char] == nil {
			node.children[char] = NewTrie()
		}
		node = node.children[char]
	}
	node.isEnd = true
}

// Search checks if a word exists in the trie
func (t *Trie) Search(word string) bool {
	node := t
	for _, char := range word {
		if node.children[char] == nil {
			return false
		}
		node = node.children[char]
	}
	return node.isEnd
}

// StartsWith checks if there is any word in the trie that starts with the given prefix
func (t *Trie) StartsWith(prefix string) bool {
	node := t
	for _, char := range prefix {
		if node.children[char] == nil {
			return false
		}
		node = node.children[char]
	}
	return true
}

func main() {
	// Test Queue
	fmt.Println("Queue Implementation:")
	fmt.Println("====================")
	queue := NewQueue()
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	fmt.Printf("Queue size: %d\n", queue.Size())

	for !queue.IsEmpty() {
		item, _ := queue.Dequeue()
		fmt.Printf("Dequeued: %d\n", item)
	}

	// Test Heap
	fmt.Println("\nMin-Heap Implementation:")
	fmt.Println("=======================")
	heap := NewHeap()
	heap.Insert(3)
	heap.Insert(1)
	heap.Insert(4)
	heap.Insert(1)
	heap.Insert(5)

	fmt.Println("Extracting elements in sorted order:")
	for {
		min, ok := heap.ExtractMin()
		if !ok {
			break
		}
		fmt.Printf("Extracted: %d\n", min)
	}

	// Test Trie
	fmt.Println("\nTrie Implementation:")
	fmt.Println("===================")
	trie := NewTrie()
	trie.Insert("apple")
	trie.Insert("app")
	trie.Insert("application")

	fmt.Printf("Search 'app': %t\n", trie.Search("app"))
	fmt.Printf("Search 'apple': %t\n", trie.Search("apple"))
	fmt.Printf("Search 'appl': %t\n", trie.Search("appl"))
	fmt.Printf("Starts with 'appl': %t\n", trie.StartsWith("appl"))
	fmt.Printf("Starts with 'ban': %t\n", trie.StartsWith("ban"))

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Queue: FIFO (First In, First Out) data structure with enqueue and dequeue operations")
	fmt.Println("2. Min-Heap: Complete binary tree where parent nodes are smaller than children")
	fmt.Println("3. Trie: Tree-like data structure for efficient retrieval of string keys")
	fmt.Println("4. All implementations include proper error handling and edge case management")
}
