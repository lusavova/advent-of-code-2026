package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, _ := os.ReadFile("day-04/sample-input.txt")
	line := strings.Split(string(data), "\n")
	fmt.Println(processLine(strings.Join(line, "")))
}

func processLine(line string) int {
	chars := strings.Split(line, "")

	step := 1
	for i := 0; i < len(line); i++ {
		c := string(line[i])
		if c != "?" {
			canGoLeft := goLeft(step, chars, c, i)
			canGoRight := goRight(step, chars, c, i)

			if !canGoLeft || !canGoRight {
				chars = strings.Split(line, "")
				step++
				i = -1
			}
		}
	}

	return step
}

func goLeft(step int, runes []string, c string, i int) bool {
	for i-step >= 0 {
		if runes[i-step] != c && runes[i-step] != "?" {
			return false
		}

		runes[i-step] = c
		i -= step
	}

	return true
}

func goRight(step int, runes []string, c string, i int) bool {
	for i+step < len(runes) {
		if runes[i+step] != c && runes[i+step] != "?" {
			return false
		}

		runes[i+step] = c
		i += step
	}

	return true
}
