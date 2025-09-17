package main

import "fmt"

func scoreTracker(playerName string) func(int) int {
	score := 0
	return func(points int) int {
		score += points
		fmt.Printf("%s's current score: %d\n", playerName, score)
		return score
	}
}

func main() {
	player := scoreTracker("Sohag")

	player(10)
	player(10)
	player(10)
}
