package main

import (
	"fmt";
	"strings";
)

// Greeting returns "Welcome to the Gopher Arcade, Ada!" for the name "Ada".
// If name is empty, greet "player one" instead.
func Greeting(name string) string {
	if name == "" {
		name = "player one"
	}
	return "Welcome to the Gopher Arcade, " + name + "!"
}

// Marquee returns the title in upper case inside a box of stars. The box is
// exactly as wide as it needs to be, and there is no newline at the end:
//
//	***************
//	* ACORN DROP! *
//	***************
//
// Titles only use plain English letters, so len is safe here.
// note: len counts bytes and some non alphabetical ascii chars/runes take more than 1 byte
func Marquee(title string) string {
	line := strings.Repeat("*", len(title)+ 4)
	return line + "\n" + "* " + strings.ToUpper(title) + " *\n" + line
}

// PlayerCard returns a line like this one (the balance always has 2 decimals):
//
//	Ada | level 3 | $1.50 | vip: true
func PlayerCard(name string, level int, dollars float64, vip bool) string {
	separator := " | "
	return fmt.Sprintf("%s%slevel %d%s$%.2f%svip: %t", name, separator, level, separator, dollars, separator, vip )
}

func main() {
	fmt.Println(Marquee("Gopher Arcade"))
	fmt.Println(Greeting("Ada"))
	fmt.Println(Greeting(""))
	fmt.Println(PlayerCard("Ada", 3, 1.5, true))
}
