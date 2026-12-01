package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Tuple struct {
	val   int
	count int
}

func main() {
	data, _ := os.ReadFile("day-01/sample-input.txt")

	lines := strings.Split(string(data), "\n")

	occ := map[int]int{}

	for _, line := range lines {
		currentVal, _ := strconv.Atoi(line)
		occ[currentVal]++
	}

	tuples := []Tuple{}
	for val, count := range occ {
		tuples = append(tuples, Tuple{val, count})
	}

	sort.Slice(tuples, func(i, j int) bool {
		return tuples[i].count > tuples[j].count
	})

	fmt.Println(tuples[0].val * tuples[1].val * tuples[2].val)
	// ------
	n := len(tuples)
	fmt.Println(tuples[n-1].val * tuples[n-2].val * tuples[n-3].val)
}
