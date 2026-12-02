package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

type Entry struct {
	Key   int
	Value int
}

func part1(input []int) int {
	mp := make(map[int]int, 0)

	for i := range input {
		mp[input[i]] += 1
	}

	var first, second, third Entry

	for k, v := range mp {
		if v > first.Value {
			third = second
			second = first
			first = Entry{k, v}
		} else if v > second.Value {
			third = second
			second = Entry{k, v}
		} else if v > third.Value {
			third = Entry{k, v}
		}
	}

	ans := first.Key * second.Key * third.Key
	return ans
}

func part2(input []int) int {
	mp := make(map[int]int, 0)

	for i := range input {
		mp[input[i]] += 1
	}

	var first, second, third Entry
	first.Value = math.MaxInt64
	second.Value = math.MaxInt64
	third.Value = math.MaxInt64

	for k, v := range mp {
		if v < first.Value {
			third = second
			second = first
			first = Entry{k, v}
		} else if v < second.Value {
			third = second
			second = Entry{k, v}
		} else if v < third.Value {
			third = Entry{k, v}
		}
	}

	ans := first.Key * second.Key * third.Key

	return ans
}

func main() {
	input, err := input("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(part1(input))
	fmt.Println(part2(input))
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
