package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	file, _ := os.Open("day-03/sample-input.txt")
	defer file.Close()

	matrix := [][]string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "")
		matrix = append(matrix, line)
	}

	result := 0
	for row := 0; row < len(matrix); row++ {
		for col := 0; col < len(matrix[0]); col++ {
			if matrix[row][col] != "#" {
				continue
			}

			result += countSquares(row, col, matrix)
		}
	}

	fmt.Println(result)
}

func countSquares(row, col int, matrix [][]string) int {
	count := 0
	rows, cols := len(matrix), len(matrix[0])

	size := 1
	for row+size < rows && col+size < cols {
		if matrix[row][col+size] == "#" &&
			matrix[row+size][col] == "#" &&
			matrix[row+size][col+size] == "#" {
			count++
		}
		size++
	}

	rowStep := 1
	for col-rowStep >= 0 {
		colStep := 1
		for col+colStep < cols && row+rowStep+colStep < rows {
			if matrix[row+rowStep][col+colStep] == "#" &&
				matrix[row+rowStep+colStep][col+colStep-rowStep] == "#" &&
				matrix[row+colStep][col-rowStep] == "#" {
				count++
			}
			colStep++
		}
		rowStep++
	}

	return count
}
