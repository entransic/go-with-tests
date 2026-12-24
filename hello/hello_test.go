package main

import (
	"testing"
)

func TestHello(t *testing.T) {

	t.Run("say hello with a name", func(t *testing.T) {
		name := "Chris"
		got := Hello(name, "english")
		want := "Hello, " + name + "!"

		assertCorrectMessage(t, got, want)
	})
	t.Run("say hello world when passed an empty string", func(t *testing.T) {
		name := ""
		assertCorrectMessage(t, Hello(name, "english"), "Hello, World!")

	})
	t.Run("spanish as param", func(t *testing.T) {
		name := "Juan"
		assertCorrectMessage(t, Hello(name, "spanish"), "Hola, Juan!")
	})

	t.Run("french language parameter", func(t *testing.T) {
		name := "Pierre"
		assertCorrectMessage(t, Hello(name, "french"), "Bonjour, Pierre!")
	})
}

func assertCorrectMessage(t *testing.T, got, want string) {
	if got != want {
		t.Errorf("got: %s, want: %s", got, want)
	}
}
