package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, _ := os.ReadFile("day-06/sample-input.txt")

	lines := strings.Split(string(data), "\n")
	lights := map[string]map[string]bool{}
	for _, line := range lines {
		tokens := strings.Split(line, "-")
		mainLight := tokens[0]
		if _, ok := lights[mainLight]; !ok {
			lights[mainLight] = map[string]bool{}
		}

		connectedLights := strings.Split(tokens[1], ",")
		for _, connectedLight := range connectedLights {
			lights[mainLight][connectedLight] = true
			if _, ok := lights[connectedLight]; !ok {
				lights[connectedLight] = map[string]bool{}
			}
			lights[connectedLight][mainLight] = true
		}
	}

	queue := findCorners(lights)
	visited := map[string]bool{}
	for _, c := range queue {
		visited[c] = true
	}
	for len(queue) > 0 {
		n := len(queue)
		for range n {
			light := queue[0]
			queue = queue[1:]

			connectedLights := lights[light]
			for cl := range connectedLights {
				if !visited[cl] {
					queue = append(queue, cl)
					visited[cl] = true
				}
			}
		}

		if len(queue) == 1 {
			fmt.Println(queue[0])
		}
	}
}

func findCorners(graph map[string]map[string]bool) []string {
	corners := []string{}
	for k1, v1 := range graph {
		if len(v1) == 2 {
			corners = append(corners, k1)
		}
	}

	return corners
}
