package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		return
	}
	x, err1 := strconv.Atoi(os.Args[1])
	y, err2 := strconv.Atoi(os.Args[2])
	if err1 != nil || err2 != nil || x <= 0 || y <= 0 {
		return
	}
	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {
			top := row == 0
			bot := row == y-1
			left := col == 0
			right := col == x-1
			if (top && left) || (bot && right) {
				fmt.Print("A")
			} else if (top && right) || (bot && left) {
				fmt.Print("C")
			} else if top || bot || left || right {
				fmt.Print("B")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
