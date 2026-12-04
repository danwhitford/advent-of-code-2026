package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strings"
)

type Day4 struct{}

var colours = []byte("roygbv")

func RepeatsWithPartial(s string, pattern string) bool {
	for i, c := range s {
		if c != '?' && byte(c) != pattern[i%len(pattern)] {
			return false
		}
	}
	return true
}

func SmallestPattern_Old(barcode string) int {
	var letters bool
	for _, r := range barcode {
		if r != '?' {
			letters = true
			break
		}
	}
	if !letters {
		return 1
	}

	smallest := len(barcode)
	barsl := []byte(barcode)

	var modded bool
	for i, b := range barsl {
		if b == '?' {
			modded = true
			for _, c := range colours {
				if strings.IndexByte(barcode, c) < 0 {
					continue
				}
				barsl[i] = c
				sp := SmallestPattern_Old(string(barsl))
				if sp < smallest {
					smallest = sp
				}
			}
		}
	}
	if modded {
		return smallest
	}

	pattern := string(barcode[0])
	for {
		if RepeatsWithPartial(barcode, pattern) {
			break
		}
		pattern += string(barcode[len(pattern)])
	}
	return len(pattern)
}

func SmallestPattern(barcode string) int {
	for guess_l := 1; guess_l < len(barcode); guess_l += 1 {
		pattern := []rune(barcode[:guess_l])

		match := true
		for i, c := range barcode {
			pi := i % len(pattern)
			if c != '?' && pattern[pi] == '?' {
				pattern[pi] = c
			} else if c != '?' && c != pattern[pi] {
				// Pattern doesn' match
				match = false
				break
			}
		}

		// Pattern matches
		if match {
			return guess_l
		}
	}
	return len(barcode)
}

func (d Day4) Part1(r io.Reader, w io.Writer) {
	scanner := bufio.NewScanner(r)
	total := 0
	for scanner.Scan() {
		total += SmallestPattern(scanner.Text())
	}
	fmt.Fprintf(w, "%d\n", total)
}

func (d Day4) Part2(r io.Reader, w io.Writer) {
	barcode, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	giant_barcode := strings.ReplaceAll(string(barcode), "\n", "")
	log.Println(giant_barcode)
	fmt.Fprintln(w, SmallestPattern(giant_barcode))
}
