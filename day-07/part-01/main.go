package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	x, y int
}

func main() {
	data, _ := os.ReadFile("day-07/sample-input.txt")
	instructions := strings.Split(string(data), "\n")

	instrMap := map[string]string{}
	for _, i := range instructions {
		instrMap[strings.Split(i, " ")[0]] = i
	}

	points := map[string]Point{}
	helper(instrMap["SHOVEL"], points, instrMap)

	fmt.Println(points["SHOVEL"])
	fmt.Println(points["X"])
}

func helper(instruction string, points map[string]Point, instrMap map[string]string) Point {
	if shovel, ok := points["SHOVEL"]; ok {
		return shovel
	}

	tokens := strings.Split(instruction, " ")
	pointLetter := tokens[0]
	p := Point{}
	if tokens[2] == "at" {
		coordStr := strings.Split(tokens[3], ",")
		x, _ := strconv.Atoi(coordStr[0])
		y, _ := strconv.Atoi(coordStr[1])
		p = Point{
			x: x,
			y: y,
		}
		points[pointLetter] = p
	} else if tokens[2] == "between" {
		firstPoint := tokens[3]
		if _, ok := points[firstPoint]; !ok {
			helper(instrMap[firstPoint], points, instrMap)
		}

		secondPoint := tokens[5]
		if _, ok := points[secondPoint]; !ok {
			helper(instrMap[secondPoint], points, instrMap)
		}

		p = Point{
			x: (points[firstPoint].x + points[secondPoint].x) / 2,
			y: (points[firstPoint].y + points[secondPoint].y) / 2,
		}
		points[pointLetter] = p

	} else if tokens[3] == "from" {
		fromStr := tokens[4]
		if _, ok := points[fromStr]; !ok {
			helper(instrMap[fromStr], points, instrMap)
		}
		offsets := strings.Split(tokens[2], ",")
		x, _ := strconv.Atoi(offsets[0])
		y, _ := strconv.Atoi(offsets[1])
		p = Point{
			x: points[fromStr].x + x,
			y: points[fromStr].y + y,
		}
		points[pointLetter] = p
	}

	return p
}
