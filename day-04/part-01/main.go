package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, _ := os.Open("day-04/sample-input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)
	numOfInstruction := 0
	for scanner.Scan() {
		line := strings.Trim(scanner.Text(), "")
		numOfInstruction += processLine(line)
	}

	fmt.Println(numOfInstruction)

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
