// You can edit this code!
// Click here and start typing.
package main

import "fmt"

func MergedIntervals(intervals [][]int) [][]int {
	var mergedIntervals [][]int
	skipIdx := map[int]bool{}

	for i := 0; i < len(intervals); i++ {
		if i < len(intervals)-1 && intervals[i][1] > intervals[i+1][0] {
			mergedInterval := []int{intervals[i][0], intervals[i+1][1]}
			skipIdx[i+1] = true

			mergedIntervals = append(mergedIntervals, mergedInterval)
		} else if !skipIdx[i] {
			mergedIntervals = append(mergedIntervals, intervals[i])
		}
	}

	return mergedIntervals
}

func main() {
	fmt.Println("Hello, 世界")

	intervals := [][]int{{1, 2}, {2, 6}, {7, 10}, {15, 18}}
	fmt.Println("intervals before: ", intervals)
	result := MergedIntervals(intervals)
	fmt.Println("merged intervals are: ", result)

	/* Problem 3: Merge Intervals
	Description:

	Given an array of intervals where intervals[i] = [starti, endi], merge all overlapping intervals,
	and return an array of the non-overlapping intervals that cover all the intervals in the input.

	Example:

	Input: [[1,3],[2,6],[8,10],[15,18]]
	Output: [[1,6],[8,10],[15,18]]
	Explanation: Intervals [1,3] and [2,6] overlap, so merge them into [1,6]. */
}
