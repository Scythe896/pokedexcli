package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		clean := cleanInput(userInput)
		fmt.Printf("Your command was: %s\n", clean[0])
		command, exists := commands[clean[0]]
		if exists {
			command.callback()
		} else {
			fmt.Println("Unknown command")
		}
	}
}
