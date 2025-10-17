package greedy
package main

import (
	"fmt"
	"sort"
)

// Activity represents an activity with start and finish times
type Activity struct {
	start, finish int
	index         int // To keep track of original index
}

// activitySelection solves the activity selection problem using greedy approach
// Goal: Select maximum number of non-overlapping activities
//
// Time Complexity: O(n log n) due to sorting
// Space Complexity: O(1) if we don't count the output array
func activitySelection(activities []Activity) []Activity {
	// Handle edge cases
	if len(activities) == 0 {
		return []Activity{}
	}

	// Sort activities by their finish times (greedy choice)
	// This is the key insight - always pick the activity that finishes earliest
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].finish < activities[j].finish
	})

	// Initialize result with the first activity (which finishes earliest)
	selected := []Activity{activities[0]}
	lastSelected := 0

	// Iterate through remaining activities
	for i := 1; i < len(activities); i++ {
		// If current activity starts after the last selected activity finishes,
		// then select it (no overlap)
		if activities[i].start >= activities[lastSelected].finish {
			selected = append(selected, activities[i])
			lastSelected = i
		}
	}

	return selected
}

func main() {
	// Test cases
	testCases := []struct {
		name       string
		activities []Activity
	}{
		{
			"Basic example",
			[]Activity{
				{1, 4, 0}, // Activity 0: start=1, finish=4
				{3, 5, 1}, // Activity 1: start=3, finish=5
				{0, 6, 2}, // Activity 2: start=0, finish=6
				{5, 7, 3}, // Activity 3: start=5, finish=7
				{3, 9, 4}, // Activity 4: start=3, finish=9
				{5, 9, 5}, // Activity 5: start=5, finish=9
				{6, 10, 6}, // Activity 6: start=6, finish=10
				{8, 11, 7}, // Activity 7: start=8, finish=11
				{8, 12, 8}, // Activity 8: start=8, finish=12
				{2, 14, 9}, // Activity 9: start=2, finish=14
				{12, 16, 10}, // Activity 10: start=12, finish=16
			},
		},
		{
			"Overlapping activities",
			[]Activity{
				{1, 2, 0},
				{3, 4, 1},
				{0, 6, 2},
				{5, 7, 3},
				{8, 9, 4},
				{5, 9, 5},
			},
		},
		{
			"All same time",
			[]Activity{
				{2, 3, 0},
				{2, 3, 1},
				{2, 3, 2},
			},
		},
	}

	fmt.Println("Activity Selection Problem (Greedy Algorithm):")
	fmt.Println("==============================================")

	for _, tc := range testCases {
		fmt.Printf("\n%s:\n", tc.name)
		fmt.Println("Original activities (start, finish):")
		for _, act := range tc.activities {
			fmt.Printf("  Activity %d: (%d, %d)\n", act.index, act.start, act.finish)
		}

		selected := activitySelection(tc.activities)
		fmt.Println("Selected activities (start, finish):")
		for _, act := range selected {
			fmt.Printf("  Activity %d: (%d, %d)\n", act.index, act.start, act.finish)
		}
		fmt.Printf("Total selected: %d\n", len(selected))
	}

	// Detailed example
	fmt.Println("\nDetailed explanation:")
	fmt.Println("The greedy strategy is to always pick the activity that finishes first.")
	fmt.Println("This leaves maximum room for remaining activities.")
}