package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("err reading file: ", err)
	}

	fmt.Println(string(file))

	start := 0
	inverComflag := false

	for i := 0; i < len(file); i++ {
		if file[i] == '"' && i+1 < len(file) && !inverComflag {
			i++
			for file[i] != '"' && i+1 < len(file) {
				i++
			}
			inverComflag = true
		}

		// fmt.Println("value of i before if", i)
		if file[i] == ',' && i < len(file) {
			// fmt.Println("value of start, i", start, i)
			fmt.Println(string(file[start:i]))
			if i+1 < len(file) {
				start = i + 1
			} else {
				start = i
			}
		}

		inverComflag = false
	}

	if start < len(file) {
		fmt.Println(string(file[start:]))
	}
}
