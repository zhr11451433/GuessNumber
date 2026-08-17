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

func main() {
	target := rand.Intn(100) + 1 //生成1-100内的随机数
	// rand.Intn(n) 返回 [0, n) 之间的随机整数，即 0 到 n-1
	var guessChance int
	fmt.Println("Welcome to the Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")
	fmt.Println("Please select the difficulty level:\n1. Easy\n2. Medium\n3. Hard")
	fmt.Println("")
	fmt.Println("Enter your choice:")
	var number int
	fmt.Scanf("%d", &number)
	if number == 1 {
		fmt.Println("Great! You have selected the Easy difficulty level.")
		guessChance = easy
	} else if number == 2 {
		fmt.Println("Great! You have selected the Medium difficulty level.")
		guessChance = medium
	} else if number == 3 {
		fmt.Println("Great! You have selected the Hard difficulty level.")
		guessChance = hard
	}
	fmt.Println("Let's start the game!")
	fmt.Println("")
	var guessNumber int
	attempts := 0
	for {

		if guessChance == 0 {
			fmt.Println("Sorry,you lose!!!")
			break
		}
		fmt.Println("Enter your guess:")
		n, err := fmt.Scanf("%d", &guessNumber)
		if err != nil || n != 1 {
			fmt.Println("Invalid input, please enter a number.")
			continue
		}
		if guessNumber > target {
			fmt.Printf("Incorrect! The number is less than %d.\n", guessNumber)
			guessChance--
			attempts++
		} else if guessNumber < target {
			fmt.Printf("Incorrect! The number is greater than %d.\n", guessNumber)
			guessChance--
			attempts++
		} else {
			fmt.Printf("Congratulations! You guessed the correct number in %d attempts.\n", attempts)
			break
		}
	}
}
