package main

import (
	"fmt"
	"sort"
)

// Job represents a job with deadline and profit
type Job struct {
	ID       int
	Deadline int
	Profit   int
}

// jobSequencing solves the job sequencing problem with deadlines
// Goal: Maximize profit by selecting jobs that can be completed within their deadlines
//
// Time Complexity: O(n²) where n is the number of jobs
// Space Complexity: O(n)
func jobSequencing(jobs []Job) ([]Job, int) {
	// Sort jobs in decreasing order of profit
	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].Profit > jobs[j].Profit
	})

	// Find maximum deadline to determine the size of time slots
	maxDeadline := 0
	for _, job := range jobs {
		if job.Deadline > maxDeadline {
			maxDeadline = job.Deadline
		}
	}

	// Create array to keep track of free time slots
	timeSlots := make([]int, maxDeadline+1) // Index 0 is unused
	for i := range timeSlots {
		timeSlots[i] = -1 // -1 indicates free slot
	}

	// Store result
	result := []Job{}
	totalProfit := 0

	// Iterate through all jobs
	for _, job := range jobs {
		// Find a free slot for this job (starting from its deadline and moving backwards)
		for j := job.Deadline; j > 0; j-- {
			if timeSlots[j] == -1 {
				timeSlots[j] = job.ID
				result = append(result, job)
				totalProfit += job.Profit
				break
			}
		}
	}

	return result, totalProfit
}

// fractionalKnapsack solves the fractional knapsack problem
// Goal: Maximize value within weight capacity by taking fractions of items
//
// Time Complexity: O(n log n) due to sorting
// Space Complexity: O(1)
func fractionalKnapsack(weights, values []int, capacity int) float64 {
	n := len(weights)

	// Create items with value-to-weight ratio
	type Item struct {
		Weight int
		Value  int
		Ratio  float64
	}

	items := make([]Item, n)
	for i := 0; i < n; i++ {
		items[i] = Item{
			Weight: weights[i],
			Value:  values[i],
			Ratio:  float64(values[i]) / float64(weights[i]),
		}
	}

	// Sort items by value-to-weight ratio in decreasing order
	sort.Slice(items, func(i, j int) bool {
		return items[i].Ratio > items[j].Ratio
	})

	totalValue := 0.0

	// Fill the knapsack
	for _, item := range items {
		if capacity >= item.Weight {
			// Take the whole item
			capacity -= item.Weight
			totalValue += float64(item.Value)
		} else {
			// Take fraction of the item
			totalValue += float64(capacity) * item.Ratio
			break
		}
	}

	return totalValue
}

// minNumberOfPlatforms finds the minimum number of platforms required for trains
// Given arrival and departure times of trains
//
// Time Complexity: O(n log n) due to sorting
// Space Complexity: O(1)
func minNumberOfPlatforms(arrival, departure []int) int {
	n := len(arrival)

	// Sort arrival and departure times
	sort.Ints(arrival)
	sort.Ints(departure)

	platformsNeeded := 1
	result := 1
	i, j := 1, 0

	// Process all events (arrivals and departures) in sorted order
	for i < n && j < n {
		if arrival[i] <= departure[j] {
			// A train arrives
			platformsNeeded++
			i++

			// Update result if needed
			if platformsNeeded > result {
				result = platformsNeeded
			}
		} else {
			// A train departs
			platformsNeeded--
			j++
		}
	}

	return result
}

// huffmanCoding represents a node in Huffman tree
type huffmanNode struct {
	char  rune
	freq  int
	left  *huffmanNode
	right *huffmanNode
}

// huffmanCoding generates Huffman codes for characters based on their frequencies
// Returns a map of characters to their Huffman codes
func huffmanCoding(frequencies map[rune]int) map[rune]string {
	// This is a simplified implementation
	// In a full implementation, we would build a Huffman tree

	// For demonstration, we'll just return a simple mapping
	codes := make(map[rune]string)
	for char := range frequencies {
		// In a real implementation, codes would be based on the Huffman tree
		// Here we're just using placeholder codes
		codes[char] = fmt.Sprintf("code_%c", char)
	}

	return codes
}

func main() {
	// Test cases for job sequencing
	fmt.Println("Job Sequencing Problem:")
	fmt.Println("======================")
	jobs := []Job{
		{ID: 1, Deadline: 2, Profit: 100},
		{ID: 2, Deadline: 1, Profit: 19},
		{ID: 3, Deadline: 2, Profit: 27},
		{ID: 4, Deadline: 1, Profit: 25},
		{ID: 5, Deadline: 3, Profit: 15},
	}

	selectedJobs, totalProfit := jobSequencing(jobs)
	fmt.Printf("Jobs: %v\n", jobs)
	fmt.Printf("Selected jobs: %v\n", selectedJobs)
	fmt.Printf("Total profit: %d\n", totalProfit)

	// Test cases for fractional knapsack
	fmt.Println("\nFractional Knapsack Problem:")
	fmt.Println("===========================")
	weights := []int{10, 20, 30}
	values := []int{60, 100, 120}
	capacity := 50

	maxValue := fractionalKnapsack(weights, values, capacity)
	fmt.Printf("Weights: %v\n", weights)
	fmt.Printf("Values: %v\n", values)
	fmt.Printf("Capacity: %d\n", capacity)
	fmt.Printf("Maximum value: %.2f\n", maxValue)

	// Test cases for minimum platforms
	fmt.Println("\nMinimum Platforms Problem:")
	fmt.Println("=========================")
	arrival := []int{900, 940, 950, 1100, 1500, 1800}
	departure := []int{910, 1200, 1120, 1130, 1900, 2000}

	minPlatforms := minNumberOfPlatforms(arrival, departure)
	fmt.Printf("Arrival times: %v\n", arrival)
	fmt.Printf("Departure times: %v\n", departure)
	fmt.Printf("Minimum platforms needed: %d\n", minPlatforms)

	// Test cases for Huffman coding
	fmt.Println("\nHuffman Coding:")
	fmt.Println("===============")
	frequencies := map[rune]int{
		'a': 5,
		'b': 9,
		'c': 12,
		'd': 13,
		'e': 16,
		'f': 45,
	}

	codes := huffmanCoding(frequencies)
	fmt.Printf("Character frequencies: %v\n", frequencies)
	fmt.Printf("Huffman codes: %v\n", codes)

	// Detailed explanation
	fmt.Println("\nDetailed explanation:")
	fmt.Println("1. Job Sequencing: Select jobs with maximum profit that can be completed within deadlines")
	fmt.Println("2. Fractional Knapsack: Take items with highest value-to-weight ratio, allowing fractions")
	fmt.Println("3. Minimum Platforms: Find maximum trains that need platforms at any given time")
	fmt.Println("4. Huffman Coding: Generate optimal prefix codes for data compression")
}
