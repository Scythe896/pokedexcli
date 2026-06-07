package main

import "strings"

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	cleanInput := strings.Fields(text)
	return cleanInput
}
