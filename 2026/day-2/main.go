package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

func part1(input string) int {
	seq := []rune("roygbv")
	size := len(seq)

	cur, result := 0, 0

	for _, v := range input {
		nxt := slices.Index(seq, v)
		if nxt <= cur {
			nxt += size
		}
		result += (nxt - cur)
		cur = nxt % size
	}
	return result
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
