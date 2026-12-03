package main

import (
	"bufio"
	"fmt"
	"os"
)

func getInputData() [][]bool {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)

	field := make([][]bool, 0)

	for row := 0; scanner.Scan(); row++ {
		line := scanner.Text()

		row := make([]bool, len(line))
		for col, val := range line {
			if val == '#' {
				row[col] = true
			}
		}

		field = append(field, row)
	}

	return field
}

func countSquares(field [][]bool) int {
	squares := 0

	for topRow := 0; topRow < len(field)-1; topRow++ {
		for leftCol := 0; leftCol < len(field[0])-1; leftCol++ {
			if field[topRow][leftCol] == false {
				continue
			}

			for rightCol := leftCol + 1; rightCol < len(field[0]); rightCol++ {
				if field[topRow][rightCol] == false {
					continue
				}

				bottomRow := topRow + rightCol - leftCol
				if bottomRow < len(field) && field[bottomRow][leftCol] && field[bottomRow][rightCol] {
					squares++
				}
			}
		}
	}

	return squares
}

func countRotatedSquares(field [][]bool) int {
	squares := 0

	for topRow := 0; topRow < len(field)-1; topRow++ {
		for topCol := 0; topCol < len(field[0])-1; topCol++ {
			if field[topRow][topCol] == false {
				continue
			}

			for row := topRow; row < len(field); row++ {
				for col := topCol + 1; col < len(field[0]); col++ {
					if field[row][col] == false {
						continue
					}

					rowShift := row - topRow
					colShift := col - topCol
					if isTree(field, topRow+colShift, topCol-rowShift) && isTree(field, row+colShift, col-rowShift) {
						squares++
					}
				}
			}
		}
	}

	return squares
}

func isTree(field [][]bool, row, col int) bool {
	return row >= 0 && row < len(field) && col >= 0 && col < len(field[0]) && field[row][col]
}

func main() {
	field := getInputData()

	fmt.Println("Solution 1 is", countSquares(field))
	fmt.Println("Solution 2 is", countRotatedSquares(field))
}
