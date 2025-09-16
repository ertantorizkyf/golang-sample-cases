package main

import "fmt"

func LongestSubstring(str string) string {
	longestSubstr := ""
	currentSubstr := ""

	for i := 0; i < len(str); i++ {
		if i == 0 {
			currentSubstr += string(str[i])
		} else if string(str[i]) == string(currentSubstr[0]) {
			if len(currentSubstr) > len(longestSubstr) {
				longestSubstr = currentSubstr
			}

			currentSubstr = string(str[i])
		} else if string(str[i]) == string(str[i-1]) {
			if len(currentSubstr) > len(longestSubstr) {
				longestSubstr = currentSubstr[0 : len(currentSubstr)-1]
			}

			currentSubstr = string(str[i])
		} else {
			currentSubstr += string(str[i])
		}

		if i == (len(str)-1) && len(currentSubstr) > len(longestSubstr) {
			longestSubstr = currentSubstr
		}
	}

	return longestSubstr
}

func main() {
	result := LongestSubstring("akkqweop")
	fmt.Println("longest subtring: ", result)
	result = LongestSubstring("bbbbb")
	fmt.Println("longest subtring: ", result)
	result = LongestSubstring("pwwkew")
	fmt.Println("longest subtring: ", result)

	/* Problem 2: Longest Substring Without Repeating Characters
	Description:

	Given a string s, find the length of the longest substring without repeating characters.

	Examples:

	Input: "abcabcbb"
	Output: 3 (The longest substring without repeating characters is "abc".)
	Input: "bbbbb"
	Output: 1 (The longest substring without repeating characters is "b".)
	Input: "pwwkew"
	Output: 3 (The longest substring without repeating characters is "wke". Note that "pwke" is a subsequence and not a substring.) */
}
