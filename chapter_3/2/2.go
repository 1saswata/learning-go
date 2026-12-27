package main

import "fmt"

func main() {
	message := "Hi 👩 and 👨"
	messageRune := []rune(message)
	fmt.Println(string(messageRune[3]))
}
