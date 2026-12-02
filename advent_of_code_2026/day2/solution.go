package main

import (
	"bufio"
	"fmt"
	"os"
)

func getInputData() string {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()

	return scanner.Text()
}

var pattern = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func findDistance(program string) int {
	currentPosition, distance := 0, 0

	for _, instruction := range program {
		currentShift := currentPosition % len(pattern)
		instructionShift := pattern[instruction]

		if currentShift < instructionShift {
			distance += instructionShift - currentShift
		} else {
			distance += len(pattern) - currentShift + instructionShift
		}

		currentPosition = instructionShift
	}

	return distance
}

func main() {
	program := getInputData()
	fmt.Println("Solution 1 is", findDistance(program))
}
