package main

import (
	"fmt"
	"os"
	"task1/internal/obrabotchik"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
	}

	res := obrabotchik.Obrabotchik(string(data))

	err = os.WriteFile(outputFile, []byte(res), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
}
