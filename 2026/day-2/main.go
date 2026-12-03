package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Color int

const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

func part1(input string) int {
	return 0
}

func main() {
	input, err := input("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(part1(input))
}

func input(fileName string) (string, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	text := scanner.Text()

	return string(text), nil
}
