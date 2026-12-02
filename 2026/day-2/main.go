package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func main() {
	input, err := input("input.txt")
	if err != nil {
		log.Fatal(err)
	}
}

func input(fileName string) ([]int, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return []int{}, err
	}
	defer file.Close()

	var arr []int

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return []int{}, err
		}

		arr = append(arr, n)
	}

	if err := scanner.Err(); err != nil {
		return []int{}, err
	}

	return arr, nil
}
