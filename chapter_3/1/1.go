package main

import "fmt"

func main() {
	var s = []string{"Hello", "Hola", "नमस्कार", "こんにちは", "Привіт"}
	s1 := s[:2]
	s2 := s[1:4]
	s3 := s[3:]
	fmt.Println(s, s1, s2, s3)
}
