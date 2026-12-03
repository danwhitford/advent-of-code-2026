package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
)

type Day3 struct{}

func (d Day3) Part1(r io.Reader, w io.Writer) {
	grid_scanner := bufio.NewScanner(r)
	var grid_slice [][]byte
	for grid_scanner.Scan() {
		row := grid_scanner.Text()
		grid_slice = append(grid_slice, []byte(row))
	}

	squares := 0
	for y, row := range grid_slice {
		for x, cell := range row {
			if cell == '#' {
				// Find tree on same row
				for x2, cell2 := range row[x+1:] {
					if cell2 == '#' {
						maxx := x + 1 + x2
						maxy := y + 1 + x2

						if maxx < len(grid_slice) &&
							maxy < len(grid_slice) &&
							grid_slice[maxy][x] == '#' &&
							grid_slice[maxy][maxx] == '#' {

							log.Println("square from", x, y)
							squares += 1
						}
					}
				}
			}
		}
	}
	fmt.Fprintln(w, squares)
}

func log_square(size int, x1, y1, x2, y2, x3, y3, x4, y4 int) {
	fmt.Println("=== SQUARE ===")
	for y := range size {
		for x := range size {
			if (x == x1 && y == y1) ||
				(x == x2 && y == y2) ||
				(x == x3 && y == y3) ||
				(x == x4 && y == y4) {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	fmt.Println("====")
}

func (d Day3) Part2(r io.Reader, w io.Writer) {
	grid_scanner := bufio.NewScanner(r)
	var grid_slice [][]byte
	for grid_scanner.Scan() {
		row := grid_scanner.Text()
		grid_slice = append(grid_slice, []byte(row))
	}

	squares := 0
	for y, row := range grid_slice {
		for x, cell := range row {
			if cell != '#' {
				continue
			}
			// Find any tree to the right
			for y2, row2 := range grid_slice[y:] {
				for x2, cell2 := range row2[x+1:] {
					if cell2 != '#' {
						continue
					}
					// log.Printf("found match for %v,%v at %v,%v\n", x, y, x2+1+x, y2)
					xdif := 1 + x2
					ydif := y2

					x3 := x - ydif
					y3 := y + xdif

					x4 := x3 + xdif
					y4 := y3 + ydif

					// log.Printf("xdif %v ydif %v\n", xdif, ydif)
					// log.Printf("looking for square [%v,%v] [%v,%v] [%v,%v] [%v,%v]\n", x, y, x2+1+x, y2, x3, y3, x4, y4)

					if x3 >= 0 &&
						x3 < len(grid_slice) &&
						y3 >= 0 &&
						y3 < len(grid_slice) &&
						x4 >= 0 &&
						x4 < len(grid_slice) &&
						y4 >= 0 &&
						y4 < len(grid_slice) &&
						grid_slice[y3][x3] == '#' &&
						grid_slice[y4][x4] == '#' {

						// log.Printf("FOUND [%v,%v] [%v,%v] [%v,%v] [%v,%v]\n", x, y, x2+1+x, y2, x3, y3, x4, y4)
						// log_square(len(grid_slice), x, y, x2+1+x, y2, x3, y3, x4, y4)
						squares += 1
					}
				}
			}
		}
	}

	fmt.Fprintln(w, squares)
}
