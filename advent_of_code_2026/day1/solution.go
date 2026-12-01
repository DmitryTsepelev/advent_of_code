package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func getInputData() []int {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)

	ids := make([]int, 0)
	for scanner.Scan() {
		distance, _ := strconv.Atoi(scanner.Text())
		ids = append(ids, distance)
	}

	return ids
}

func main() {
	ids := getInputData()

	counts := make(map[int]int)
	for _, id := range ids {
		counts[id]++
	}

	uniqueIds := make([]int, 0, len(counts))
	for id := range counts {
		uniqueIds = append(uniqueIds, id)
	}
	sort.Slice(uniqueIds, func(i, j int) bool { return counts[uniqueIds[i]] < counts[uniqueIds[j]] })

	n := len(uniqueIds)
	fmt.Println("Part 1 solution is", uniqueIds[n-1]*uniqueIds[n-2]*uniqueIds[n-3])
	fmt.Println("Part 2 solution is", uniqueIds[0]*uniqueIds[1]*uniqueIds[2])
}
