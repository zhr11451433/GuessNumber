package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"
)

const (
	easy   int = 10
	medium int = 5
	hard   int = 3
)

const scoreFile = "highscore.json"

func getRoundNumber() int {
	return rand.Intn(100) + 1
}

// 读取文件，文件不存在就是没有记录
func loadScores() map[string]int {
	scores := map[string]int{"easy": 0, "medium": 0, "hard": 0}
	data, err := os.ReadFile(scoreFile)
	if err == nil {
		json.Unmarshal(data, &scores) //json->map
	}
	return scores
}

// 写入
func saveScores(scores map[string]int) {
	data, _ := json.MarshalIndent(scores, "", " ")
	os.WriteFile(scoreFile, data, 0644)
}

func main() {
table3:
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
	var difficulty string
	switch choice {
	case 1:
		guesschoice = easy
		difficulty = "easy"
		fmt.Println("Great! You have selected the Easy difficulty level.\nLet's start the game!")
	case 2:
		guesschoice = medium
		difficulty = "medium"
		fmt.Println("Great! You have selected the Medium difficulty level.\nLet's start the game!")
	case 3:
		guesschoice = hard
		difficulty = "hard"
		fmt.Println("Great! You have selected the Hard difficulty level.\nLet's start the game!")
	default:
		fmt.Println("invalid input")
		goto table
	}
	target := getRoundNumber()
	attempts := 0
	start := time.Now()
	for {
		if guesschoice == 0 {
			fmt.Println("you lose!!! time:", time.Since(start))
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
			attempts++
			elapsed := time.Since(start)
			scores := loadScores()
			if scores[difficulty] == 0 || attempts < scores[difficulty] {
				scores[difficulty] = attempts
				saveScores(scores)
				fmt.Printf("New high score for %s: %d attempts!\n", difficulty, attempts)
			}
			fmt.Println("Congratulations! You guessed the correct number in ", attempts, "attempts.", "time:", elapsed)
			break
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
	var s string
table2:
	fmt.Println("you want try again?\ny is continue n is break")
	_, err = fmt.Scan(&s)
	if err != nil {
		fmt.Println("invalid input")
		goto table2
	}
	if s == "y" {
		goto table3
	} else if s == "n" {
		fmt.Println("欢迎你的下次游玩")
	} else {
		fmt.Println("请输入y/n")
		goto table2
	}
}
