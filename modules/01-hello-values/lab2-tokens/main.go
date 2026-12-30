package main

import "fmt"

// TODO: add a constant for the price of a token, in cents.
const CENTS_PER_TOKEN = 25

// TokensFor returns how many whole tokens you can buy with this many cents.
func TokensFor(cents int) int {
	return cents / CENTS_PER_TOKEN
}

// Change returns the cents left over after buying as many tokens as possible.
func Change(cents int) int {
	return cents % CENTS_PER_TOKEN
}

// AverageScore returns total divided by games, with decimals: 7 over 2 games is
// 3.5. With no games played, the average is 0.
func AverageScore(total, games int) float64 {
	if games == 0 {
		return 0
	}
	return float64(total) / float64(games)
}

// PriceLabel turns cents into a price tag: 1205 is "$12.05" and 5 is "$0.05".
func PriceLabel(cents int) string {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}

func main() {
	paid := 1090
	fmt.Println("You paid", PriceLabel(paid))
	fmt.Println("Tokens: ", TokensFor(paid))
	fmt.Println("Change: ", PriceLabel(Change(paid)))
	fmt.Println("Average:", AverageScore(1337, 4))
}
