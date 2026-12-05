package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, _ := os.ReadFile("day-05/sample-input.txt")
	buttons := strings.Fields(string(data))

	distinctValues := map[int]bool{0: true}
	queue := []int{0}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, button := range buttons {
			num := pressButton(button, current)
			if _, ok := distinctValues[num]; ok {
				continue
			}
			distinctValues[num] = true
			queue = append(queue, num)
		}
	}

	result := 0
	for n := range distinctValues {
		result += n
	}
	fmt.Println(result)
}

func pressButton(button string, current int) int {
	display := strconv.Itoa(current)
	newNum := ""
	if button == "[oct]" {
		newNum = pressOct(display)
	} else if button == "[bksp]" {
		newNum = pressBksp(display)
	} else if button[:2] == "[*" {
		newNum = pressMultiply(button[2:len(button)-1], display)
	} else if button[:2] == "[/" {
		newNum = pressDivide(button[2:len(button)-1], display)
	} else if strings.Contains(button, "->") {
		fromTo := strings.Split(button[1:len(button)-1], "->")
		newNum = pressReplace(fromTo[0], fromTo[1], display)
	} else {
		newNum = pressAppend(button[1:len(button)-1], display)
	}
	if len(newNum) <= 4 {
		display = newNum
	}
	n, err := strconv.Atoi(display)
	if err == nil {
		return n
	}
	return 0
}

func pressAppend(digits, display string) string {
	digitsNum, _ := strconv.Atoi(digits)
	if display == "0" {
		return strconv.Itoa(digitsNum)
	}
	return display + strconv.Itoa(digitsNum)
}

func pressMultiply(factor, display string) string {
	if display == "0" {
		return display
	}
	factorNum, _ := strconv.Atoi(factor)
	displayNum, _ := strconv.Atoi(display)
	return strconv.Itoa(factorNum * displayNum)
}

func pressDivide(divisor, display string) string {
	if display == "0" {
		return display
	}

	divisorNum, _ := strconv.Atoi(divisor)
	displayNum, _ := strconv.Atoi(display)
	return strconv.Itoa(displayNum / divisorNum)
}

func pressOct(display string) string {
	displayNum, _ := strconv.Atoi(display)
	return strconv.FormatInt(int64(displayNum), 8)
}

func pressBksp(display string) string {
	if len(display) == 1 {
		return "0"
	}

	return display[:len(display)-1]
}

func pressReplace(from, to, display string) string {
	if display == "0" && from == "0" {
		return to
	}

	display = strings.ReplaceAll(display, from, to)
	display = strings.TrimLeft(display, "0")
	if display == "" {
		display = "0"
	}
	return display
}
