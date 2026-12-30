package main

import (
	"fmt"
	"math/rand/v2"
)

// TicketsFor returns the payout for a score, and whether it was a jackpot.
//
//	a multiple of 777 (but not 0)   100 tickets, jackpot
//	1000 or more                     25 tickets
//	500 to 999                       12 tickets
//	100 to 499                        5 tickets
//	anything lower                    0 tickets
func TicketsFor(score int) (tickets int, jackpot bool) {
	switch {
		case score < 100:
			return 0, false
		case score % 777 == 0:
			return 100, true
		case score >= 1000:
			return 25, false
		case score >= 500:
			return 12, false
		default:
			return 5, false
	}
}

// Countdown returns "3... 2... 1... GO!" when from is 3, and just "GO!" when
// from is 0.
func Countdown(from int) string {
	message := "GO!"
	for i := 1; i <= from; i++{
		message = fmt.Sprintf("%d... ", i) + message
	}
	return message
}

// TotalTickets adds up all the payouts. With no payouts, the total is 0.
func TotalTickets(payouts ...int) int {
	total := 0
	for _, payout := range payouts {
		total += payout
	}
	return total
}

func main() {
	fmt.Println(Countdown(3))
	total := 0
	for range 5 {
		score := rand.IntN(2000)
		tickets, jackpot := TicketsFor(score)
		fmt.Printf("score %4d pays %3d tickets", score, tickets)
		if jackpot {
			fmt.Print("  *** JACKPOT ***")
		}
		fmt.Println()
		total = TotalTickets(total, tickets)
	}
	fmt.Println("You leave with", total, "tickets")
}
