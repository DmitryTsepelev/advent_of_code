package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getInputData() []string {
	file, _ := os.Open("./input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)

	lines := make([]string, 0)

	for row := 0; scanner.Scan(); row++ {
		line := scanner.Text()
		lines = append(lines, line)
	}

	return lines
}

func match(s1, s2 string) bool {
	if len(s1) > len(s2) {
		s2, s1 = s1, s2
	}

	for idx := range s1 {
		if s1[idx] == '?' || s2[idx] == '?' || s1[idx] == s2[idx] {
			continue
		}
		return false
	}

	return true
}

func ChunkString(s string, size int) []string {
	if size <= 0 {
		return nil
	}

	var chunks []string
	for i := 0; i < len(s); i += size {
		end := i + size
		if end > len(s) {
			end = len(s)
		}
		chunks = append(chunks, s[i:end])
	}

	return chunks
}

func minInstructions(barcode string) int {
	for length := 1; length < len(barcode); length++ {
		chunks := ChunkString(barcode, length)

		allMatch := true
		for i := 0; i < len(chunks); i++ {
			for j := i + 1; j < len(chunks); j++ {
				if !match(chunks[i], chunks[j]) {
					allMatch = false
					break
				}
			}
		}

		if allMatch {
			return length
		}
	}

	return len(barcode)
}

func main() {
	barcodes := getInputData()

	total := 0
	for _, barcode := range barcodes {
		total += minInstructions(barcode)
	}
	fmt.Println("Solution 1 is", total)

	longBarcode := strings.Join(barcodes, "")
	fmt.Println("Solution 2 is", minInstructions(longBarcode))
}
