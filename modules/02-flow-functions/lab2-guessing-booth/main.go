package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
)

const maxGuesses = 5

// Judge compares a guess with the secret number. The hint is "too low",
// "too high" or "correct", and correct is true only for the right number.
func Judge(secret, guess int) (hint string, correct bool) {
	switch {
		case guess > secret:
			return "too high", false
		case guess < secret:
			return "too low", false
		default:
			return "correct", true
	}
}

// Play runs one game with the given guesses. It stops at the first right guess,
// or after maxGuesses guesses, or when the guesses run out. It returns how many
// guesses were used and whether the player won.
func Play(secret int, guesses ...int) (used int, won bool) {
	for i, guess := range guesses {
		if i+1 > maxGuesses {
			return i, false
		}
		_, correct := Judge(secret, guess)
		if correct == true {
			return i+1, true
		}
	}
	return len(guesses), false
}

// NewCounter returns a function that returns 1 the first time you call it, then
// 2, then 3. Each counter keeps its own count.
func NewCounter() func() int {
	count := 0
	return func() int {
		count += 1
		return count
 	}
}

// RunRound logs "lights on", runs play, then logs "lights off". The lights must
// go off even if play panics. Don't try to stop the panic: just clean up.
func RunRound(log func(message string), play func()) {
	log("lights on")
	defer log("lights off")
	play()
}

func main() {
	secret := rand.IntN(100) + 1
	count := NewCounter()
	input := bufio.NewScanner(os.Stdin)

	RunRound(func(message string) { fmt.Println("~", message, "~") }, func() {
		fmt.Printf("I'm thinking of a number from 1 to 100. You get %d guesses.\n", maxGuesses)
		for range maxGuesses {
			fmt.Print("> ")
			if !input.Scan() {
				return
			}
			// Atoi returns a number and an error. Module 6 is all about these.
			guess, err := strconv.Atoi(input.Text())
			if err != nil {
				fmt.Println("That's not a number, but it still costs you a guess!")
				count()
				continue
			}
			hint, correct := Judge(secret, guess)
			fmt.Printf("guess %d: %s\n", count(), hint)
			if correct {
				fmt.Println("DING DING DING!")
				return
			}
		}
		fmt.Println("Out of guesses. It was", secret)
	})
}
