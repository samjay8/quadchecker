package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func QuadA(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {
			top := row == 0
			bot := row == y-1
			left := col == 0
			right := col == x-1
			if (top || bot) && (left || right) {
				result.WriteString("o")
			} else if top || bot {
				result.WriteString("-")
			} else if left || right {
				result.WriteString("|")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func QuadB(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {
			top := row == 0
			bot := row == y-1
			left := col == 0
			right := col == x-1
			if top && left {
				result.WriteString("/")
			} else if top && right {
				result.WriteString("\\")
			} else if bot && left {
				result.WriteString("\\")
			} else if bot && right {
				result.WriteString("/")
			} else if top || bot {
				result.WriteString("*")
			} else if left || right {
				result.WriteString("*")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func QuadC(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {
			top := row == 0
			bot := row == y-1
			left := col == 0
			right := col == x-1
			if top && (left || right) {
				result.WriteString("A")
			} else if bot && (left || right) {
				result.WriteString("C")
			} else if top || bot || left || right {
				result.WriteString("B")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func QuadD(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {
			top := row == 0
			bot := row == y-1
			left := col == 0
			right := col == x-1
			if left && (top || bot) {
				result.WriteString("A")
			} else if right && (top || bot) {
				result.WriteString("C")
			} else if top || bot || left || right {
				result.WriteString("B")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func QuadE(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {
			top := row == 0
			bot := row == y-1
			left := col == 0
			right := col == x-1
			if (top && left) || (bot && right) {
				result.WriteString("A")
			} else if (top && right) || (bot && left) {
				result.WriteString("C")
			} else if top || bot || left || right {
				result.WriteString("B")
			} else {
				result.WriteString(" ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if len(lines) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	input := strings.Join(lines, "\n") + "\n"

	height := len(lines)
	width := 0
	if height > 0 {
		width = len(lines[0])
	}

	for _, line := range lines {
		if len(line) != width {
			fmt.Println("Not a quad function")
			return
		}
	}

	if width <= 0 || height <= 0 {
		fmt.Println("Not a quad function")
		return
	}

	matches := []string{}
	
	if QuadA(width, height) == input {
		matches = append(matches, fmt.Sprintf("[quadA] [%d] [%d]", width, height))
	}
	if QuadB(width, height) == input {
		matches = append(matches, fmt.Sprintf("[quadB] [%d] [%d]", width, height))
	}
	if QuadC(width, height) == input {
		matches = append(matches, fmt.Sprintf("[quadC] [%d] [%d]", width, height))
	}
	if QuadD(width, height) == input {
		matches = append(matches, fmt.Sprintf("[quadD] [%d] [%d]", width, height))
	}
	if QuadE(width, height) == input {
		matches = append(matches, fmt.Sprintf("[quadE] [%d] [%d]", width, height))
	}

	if len(matches) == 0 {
		fmt.Println("Not a quad function")
	} else {
		fmt.Println(strings.Join(matches, " || "))
	}
}

