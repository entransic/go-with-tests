package main

import (
	"fmt"
)

func Hello(name, lang string) string {

	if name == "" {
		return "Hello, World!"
	}

	return assignPrefix(lang) + name + "!"
}

func assignPrefix(lang string) string {
	var prefix string
	const englishHelloPrefix = "Hello, "
	const spanishHelloPrefix = "Hola, "
	const frenchHelloPrefix = "Bonjour, "

	switch lang {
	case "english":
		prefix = englishHelloPrefix
	case "spanish":
		prefix = spanishHelloPrefix
	case "french":
		prefix = frenchHelloPrefix
	default:
		prefix = englishHelloPrefix
	}
	return prefix
}
func main() {
	name := "Chris"
	response := Hello(name, "english")
	fmt.Printf("received %s", response)
}
