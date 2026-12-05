package main

//go:generate go run gen.go

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

// days[d-1][p-1] solves part p of day d.
var days = [][2]func(io.Reader, io.Writer){
	{Day1Part1, Day1Part2},
	{Day2Part1, Day2Part2},
	{Day3Part1, Day3Part2},
	{Day4Part1, Day4Part2},
	{Day5Part1, Day5Part2},
	{Day6Part1, Day6Part2},
	{Day7Part1, Day7Part2},
	{Day8Part1, Day8Part2},
	{Day9Part1, Day9Part2},
	{Day10Part1, Day10Part2},
	{Day11Part1, Day11Part2},
	{Day12Part1, Day12Part2},
}

func main() {
	if len(os.Args) < 3 {
		log.Fatalf("Usage: %v [day] [part]", os.Args[0])
	}

	day, err := strconv.Atoi(os.Args[1])
	if err != nil || day < 1 || day > len(days) {
		log.Fatalf("not a valid day. %v", os.Args[1])
	}
	part, err := strconv.Atoi(os.Args[2])
	if err != nil || part < 1 || part > 2 {
		log.Fatalf("not a valid part. %v", os.Args[2])
	}

	input_filename := fmt.Sprintf("inputs/day%d", day)
	input_file, err := os.Open(input_filename)
	if err != nil {
		log.Fatalf("failed to open input file. %v", err)
	}
	defer input_file.Close()
	input_reader := bufio.NewReader(input_file)

	buffed_out := bufio.NewWriter(os.Stdout)
	defer buffed_out.Flush()

	days[day-1][part-1](input_reader, buffed_out)

	fmt.Fprintln(buffed_out, "ok")
}
