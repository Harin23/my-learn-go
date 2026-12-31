package main

import (
	"fmt"
	"slices"
)

// TopScores returns the n highest scores, highest first. If there are fewer than
// n scores, it returns all of them. It must not change the scores slice.
func TopScores(scores []int, n int) []int {
	scoresCopy := slices.Clone(scores)
	slices.Sort(scoresCopy)
	slices.Reverse(scoresCopy)

	if n > len(scoresCopy) || n < 0 {
		return scoresCopy
	}
	return scoresCopy[:n]
}

// RemoveAt returns the scores without the one at index i. If i is out of range,
// it returns all the scores. It must not change the scores slice.
func RemoveAt(scores []int, i int) []int {
	scoresCopy := slices.Clone(scores)
	if i >= len(scoresCopy) || i < 0 {
		return scoresCopy
	}

	return append(scoresCopy[:i], scoresCopy[i+1:]...)
}

func main() {
	board := []int{420, 9001, 128, 777, 3000}
	fmt.Println("All scores:     ", board)
	fmt.Println("Top 3:          ", TopScores(board, 3))
	fmt.Println("Cheater removed:", RemoveAt(board, 1))
	fmt.Println("All scores:     ", board, "<- should look just like the first line")
}
