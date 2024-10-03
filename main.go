package main

import "fmt"

type englishBot struct{}
type ukrainianBot struct{}

func main() {
	eb := englishBot{}
	ub := ukrainianBot{}

	printGreeting(eb)
	printGreeting(ub)
}

func printGreeting(eb englishBot) {
	fmt.Println(eb.getGreeting())
}

func printGreeting(ub ukrainianBot) {
	fmt.Println(ub.getGreeting())
}

func (englishBot) getGreeting() string {
	// custom logic for generating an english greeting
	return "Hi there!"
}

func (ukrainianBot) getGreeting() string {
	// custom logic for generating a ukrainian greeting
	return "Привіт!"
}
