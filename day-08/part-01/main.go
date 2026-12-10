package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, _ := os.ReadFile("day-08/sample-input.txt")
	input := strings.Split(string(data), "\n")
	seed := strings.Split(input[0], " ")[1]
	startIndex, _ := strconv.Atoi(strings.Split(input[1], " ")[2])
	length, _ := strconv.Atoi(strings.Split(input[2], " ")[2])

	str := seed
	step := 1
	index := 0
	for len(str) <= startIndex+length {
		newStr := []byte{}
		for i := index + step - 1; i >= index; i-- {
			newStr = append(newStr, str[i])
		}
		str += string(newStr)
		step++

		fmt.Println(str, step)
		index++
	}

	fmt.Println(seed, startIndex, length, str[startIndex-1:startIndex-1+length])
	// fmt.Println(str)
}
