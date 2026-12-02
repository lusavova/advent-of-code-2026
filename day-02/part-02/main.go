package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	data, _ := os.ReadFile("day-02/sample-input.txt")

	order := "rvbgyo"
	sort.Slice(data, func(i, j int) bool {
		return strings.IndexByte(order, data[i]) < strings.IndexByte(order, data[j])
	})

	// fmt.Println(string(data))

	left, right := 0, 0
	i := 0
	result := 0
	waypoints := "roygbv"
	for {
		if i >= len(data) {
			break
		}
		if right > 0 && waypoints[right%len(waypoints)] == data[i] {
			result += right - left
			left = right
			i++
		}

		right++
	}

	fmt.Println(result)
}
