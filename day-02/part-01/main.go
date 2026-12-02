package main

import (
	"fmt"
	"os"
)

func main() {
	data, _ := os.ReadFile("day-02/sample-input.txt")
	path := string(data)

	left, right := 0, 0
	i := 0
	result := 0
	waypoints := "roygbv"
	for {
		if i >= len(path) {
			break
		}
		if right > 0 && waypoints[right%len(waypoints)] == path[i] {
			result += right - left
			left = right
			i++
		}

		right++
	}

	fmt.Println(result)
}
