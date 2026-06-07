package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		clean := cleanInput(userInput)
		fmt.Printf("Your command was: %s\n", clean[0])
		commands := getCommands()
		command, exists := commands[clean[0]]
		if exists {
			command.callback()
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	cleanInput := strings.Fields(text)
	return cleanInput
}
