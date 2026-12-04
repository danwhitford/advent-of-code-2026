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
		if byte(c) != pattern[i%len(pattern)] {
			return false
		}
	}
	return true
}

func SmallestPattern(barcode string) int {
	// fmt.Println("trying", barcode)
	// Special case all ?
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
				sp := SmallestPattern(string(barsl))
				if sp < smallest {
					smallest = sp
				}
			}
		}
	}
	if modded {
		return smallest
	}

	// fmt.Println(barcode, "is complete")
	pattern := string(barcode[0])
	for {
		if RepeatsWithPartial(barcode, pattern) {
			break
		}
		pattern += string(barcode[len(pattern)])
	}
	return len(pattern)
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
