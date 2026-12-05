package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"regexp"
	"strconv"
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

type Button struct {
	apply func(display string) string
}

func digit(arg string) rune {
	if len(arg) != 1 {
		panic("argument does not fit in a rune: " + arg)
	}

	return rune(arg[0])
}

var buttonPatterns = []struct {
	pattern *regexp.Regexp
	build   func(args []string) func(display string) string
}{
	{regexp.MustCompile(`^\[(\d+)\]$`), func(args []string) func(string) string {
		value := digit(args[0])
		return func(display string) string { return appendValue(value, display) }
	}},
	{regexp.MustCompile(`^\[\*(\d+)\]$`), func(args []string) func(string) string {
		value := digit(args[0])
		return func(display string) string { return multValue(value, display) }
	}},
	{regexp.MustCompile(`^\[/(\d+)\]$`), func(args []string) func(string) string {
		value := digit(args[0])
		return func(display string) string { return divValue(value, display) }
	}},
	{regexp.MustCompile(`^\[(\d+)->(\d+)\]$`), func(args []string) func(string) string {
		from, to := digit(args[0]), digit(args[1])
		return func(display string) string { return replace(from, to, display) }
	}},
	{regexp.MustCompile(`^\[oct\]$`), func([]string) func(string) string {
		return oct
	}},
	{regexp.MustCompile(`^\[bksp\]$`), func([]string) func(string) string {
		return bksp
	}},
}

func parseButton(token string) Button {
	for _, buttonPattern := range buttonPatterns {
		match := buttonPattern.pattern.FindStringSubmatch(token)
		if match == nil {
			continue
		}

		return Button{buttonPattern.build(match[1:])}
	}

	panic("unknown button " + token)
}

func parseButtons(lines []string) []Button {
	buttons := make([]Button, 0)

	for _, line := range lines {
		for _, token := range strings.Fields(line) {
			buttons = append(buttons, parseButton(token))
		}
	}

	return buttons
}

func appendValue(value rune, display string) string {
	if display == "0" {
		return string(value)
	}

	return display + string(value)
}

func multValue(value rune, display string) string {
	intDisplay, _ := strconv.Atoi(display)

	return strconv.Itoa(intDisplay * int(value-'0'))
}

func divValue(value rune, display string) string {
	intDisplay, _ := strconv.Atoi(display)

	return strconv.Itoa(intDisplay / int(value-'0'))
}

func replace(from rune, to rune, display string) string {
	return strings.ReplaceAll(display, string(from), string(to))
}

func oct(display string) string {
	intDisplay, _ := strconv.Atoi(display)

	return strconv.FormatInt(int64(intDisplay), 8)
}

func bksp(display string) string {
	if len(display) == 1 {
		return "0"
	}
	return display[:len(display)-1]
}

func sumOfReachableNumbers3(buttons []Button) int {
	displays := map[string]bool{"0": true}

	for i := 0; i < 3; i++ {
		newDisplays := maps.Clone(displays)

		for _, button := range buttons {
			for display := range displays {
				newDisplays[button.apply(display)] = true
			}
		}

		displays = newDisplays
	}

	sum := 0
	for val := range displays {
		ival, _ := strconv.Atoi(val)
		sum += ival
	}

	return sum
}

func sumOfReachableNumbers(buttons []Button) int {
	displays := map[string]bool{"0": true}

	for {
		keepGoing := false
		newDisplays := maps.Clone(displays)

		for _, button := range buttons {
			for display := range displays {
				newDisplay := button.apply(display)

				if _, exists := displays[newDisplay]; len(newDisplay) < 5 && !exists {
					fmt.Println(newDisplay)
					newDisplays[newDisplay] = true
					keepGoing = true
				}
			}
		}

		displays = newDisplays

		if keepGoing == false {
			break
		}
	}

	sum := 0
	for val := range displays {
		ival, _ := strconv.Atoi(val)
		sum += ival
	}

	return sum
}

func main() {
	buttons := parseButtons(getInputData())

	fmt.Println("Solution 1 is", sumOfReachableNumbers3(buttons))
	fmt.Println("Solution 2 is", sumOfReachableNumbers(buttons))
}
