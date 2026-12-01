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

type Dayer interface {
	Part1(io.Reader, io.Writer)
	Part2(io.Reader, io.Writer)
}

var days = []Dayer{
	Day1{},
	Day2{},
	Day3{},
	Day4{},
	Day5{},
	Day6{},
	Day7{},
	Day8{},
	Day9{},
	Day10{},
	Day11{},
	Day12{},
}

func main() {
	if len(os.Args) < 3 {
		log.Fatalf("Usage: %v [day] [part]", os.Args[0])
	}

	day, err := strconv.Atoi(os.Args[1])
	if err != nil || day < 1 || day > 12 {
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
	input_reader := bufio.NewReader(input_file)
	buffed_out := bufio.NewWriter(os.Stdout)
	switch part {
	case 1:
		days[day-1].Part1(input_reader, buffed_out)
	case 2:
		days[day-1].Part2(input_reader, buffed_out)
	}
	err = buffed_out.Flush()
	if err != nil {
		log.Fatalf("failed to flush. %v", err)
	}

	fmt.Println("ok")
}
