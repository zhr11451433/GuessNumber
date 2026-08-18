package main

import (
	"fmt"
	"math/rand"
)

const (
	easy   int = 10
	medium int = 5
	hard   int = 3
)

func getRoundNumber() int {
	return rand.Intn(100) + 1
}

func main() {
	fmt.Println("Welcome to the Number Guessing Game!\nI'm thinking of a number between 1 and 100.")
	fmt.Println()
	fmt.Println("Please select the difficulty level:\n1. Easy (10 chances)\n2. Medium (5 chances)\n3. Hard (3 chances)")
	var choice int
table:
	fmt.Println("Enter your choice:")
	_, err := fmt.Scan(&choice)
	if err != nil {
		fmt.Println("invalid input")
		goto table
	}
	var guesschoice int
	switch choice {
	case 1:
		guesschoice = easy
		fmt.Println("Great! You have selected the Easy difficulty level.\nLet's start the game!")
	case 2:
		guesschoice = medium
		fmt.Println("Great! You have selected the Medium difficulty level.\nLet's start the game!")
	case 3:
		guesschoice = hard
		fmt.Println("Great! You have selected the Hard difficulty level.\nLet's start the game!")
	default:
		fmt.Println("invalid input")
		goto table
	}
	target := getRoundNumber()
	attempts := 0
	for {
		if guesschoice == 0 {
			fmt.Println("you lose!!!")
			break
		}
	table1:
		fmt.Println("Enter your guess:")
		var guessnumber int
		_, err := fmt.Scan(&guessnumber)
		if err != nil {
			fmt.Println("invalid input")
			goto table1
		}
		if guessnumber == target {
			fmt.Println("Congratulations! You guessed the correct number in ", attempts, "attempts.")
			return
		} else if guessnumber > target {
			fmt.Println("Incorrect! The number is less than ", guessnumber, ".")
			guesschoice--
			attempts++
			fmt.Println("你还有", guesschoice, "次机会")
		} else if guessnumber < target {
			fmt.Println("Incorrect! The number is greater than ", guessnumber, ".")
			guesschoice--
			attempts++
			fmt.Println("你还有", guesschoice, "次机会")
		}
	}
}
