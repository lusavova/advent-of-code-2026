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

	corners := findCorners(lights)
	startCorner := corners[0]
	matrix := [][]string{}
	matrix = append(matrix, []string{startCorner})

	visited := map[string]bool{}
	visited[startCorner] = true
	for {
		for connectedLight := range lights[startCorner] {
			if !visited[connectedLight] && len(lights[connectedLight]) <= 3 {
				startCorner = connectedLight
				break
			}
		}

		matrix[0] = append(matrix[0], startCorner)
		visited[startCorner] = true

		if len(lights[startCorner]) == 2 {
			break
		}
	}

	for len(visited) < len(lights) {
		rowAbove := matrix[len(matrix)-1]
		row := []string{}
		for _, lightAbove := range rowAbove {
			for connectedLight := range lights[lightAbove] {
				if !visited[connectedLight] {
					row = append(row, connectedLight)
					visited[connectedLight] = true
					break
				}
			}
		}
		matrix = append(matrix, row)
	}

	type Coord struct {
		row, col int
	}

	for i := range 8 {
		if i == 4 {
			matrix = flip(matrix)
		}

		var oneCoord, twoCoord, threeCoord, wantedCoord Coord
		for row := 0; row < len(matrix); row++ {
			for col := 0; col < len(matrix[0]); col++ {
				coord := Coord{
					row: row,
					col: col,
				}
				switch matrix[row][col] {
				case "1":
					oneCoord = coord
				case "2":
					twoCoord = coord
				case "3":
					threeCoord = coord
				case "2026":
					wantedCoord = coord
				}
			}
		}

		// light 1: 47,30
		// light 2: 29,59
		// light 3: 56,35

		slideX := 47 - oneCoord.col
		slideY := 30 - oneCoord.row

		twoX := twoCoord.col + slideX
		twoY := twoCoord.row + slideY

		threeX := threeCoord.col + slideX
		threeY := threeCoord.row + slideY

		if twoX == 29 && twoY == 59 && threeX == 56 && threeY == 35 {
			fmt.Println(wantedCoord.col+slideX, wantedCoord.row+slideY)
			break
		}

		matrix = turn(matrix)
	}
}

func turn(matrix [][]string) [][]string {
	turned := [][]string{}
	for col := 0; col < len(matrix[0]); col++ {
		newRow := []string{}
		for row := len(matrix) - 1; row >= 0; row-- {
			newRow = append(newRow, matrix[row][col])
		}
		turned = append(turned, newRow)
	}
	return turned
}

func flip(matrix [][]string) [][]string {
	flipped := [][]string{}
	for _, row := range matrix {
		newRow := []string{}
		for col := len(row) - 1; col >= 0; col-- {
			newRow = append(newRow, row[col])
		}
		flipped = append(flipped, newRow)
	}
	return flipped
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
