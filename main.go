package main

import "fmt"

type bot interface {
	getGreeting() string
}

type englishBot struct{}
type ukrainianBot struct{}

func main() {
	eb := englishBot{}
	ub := ukrainianBot{}

	printGreeting(eb)
	printGreeting(ub)
}

func printGreeting(b bot) {
	fmt.Println(b.getGreeting())
}

func (englishBot) getGreeting() string {
	// custom logic for generating an english greeting
	return "Hi there!"
}

func (ukrainianBot) getGreeting() string {
	// custom logic for generating a ukrainian greeting
	return "Привіт!"
}
