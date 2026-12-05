package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, _ := os.ReadFile("day-05/sample-input.txt")
	buttons := strings.Fields(string(data))

	allCombos := generateCombinations(buttons, []string{}, nil)

	distinctValues := map[int]bool{}
	for _, combo := range allCombos {
		num := processCombo(combo)
		distinctValues[num] = true
	}

	result := 0
	for n := range distinctValues {
		result += n
	}
	fmt.Println(result)
}

func generateCombinations(buttons, currentCombo []string, allCombos [][]string) [][]string {
	allCombos = append(allCombos, slices.Clone(currentCombo))
	if len(currentCombo) == 3 {
		return allCombos
	}
	for _, button := range buttons {
		allCombos = generateCombinations(buttons, append(currentCombo, button), allCombos)
	}
	return allCombos
}

func processCombo(buttons []string) int {
	display := "0"
	for _, button := range buttons {
		if button == "[oct]" {
			display = pressOct(display)
		} else if button == "[bksp]" {
			display = pressBksp(display)
		} else if button[:2] == "[*" {
			display = pressMultiply(button[2:len(button)-1], display)
		} else if button[:2] == "[/" {
			display = pressDivide(button[2:len(button)-1], display)
		} else if strings.Contains(button, "->") {
			fromTo := strings.Split(button[1:len(button)-1], "->")
			display = pressReplace(fromTo[0], fromTo[1], display)
		} else {
			display = pressAppend(button[1:len(button)-1], display)
		}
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
