package main

import "fmt"

func RevereString(str string) string {
	reversed := ""
	strLen := len(str)

	for i := strLen - 1; i >= 0; i-- {
		reversed += string(str[i])
	}

	return reversed
}

func main() {
	result := RevereString("mekari")
	fmt.Println("reverse of mekari is: ", result)

	/* Problem 1: Reverse String
	Description:

	Write a function that reverses a given string.

	Example:

	Input: "mekari"
	Output: "irakem" */
}
