package main_test

import (
	aoc "advent-of-code-2026"
	"bytes"
	"strings"
	"testing"
)

func TestDay3Part1(t *testing.T) {}

func TestDay3Part2(t *testing.T) {
	grids := []string{
		`.#...
....#
.....
#....
...#.`,
		`#...#
.....
.....
.....
#...#`,
		`..#..
.....
#...#
.....
..#..`,
		`....#..
.......
#......
.......
......#
.......
..#....`,
		`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
		`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
		`#######
#######
#######
#######
#######
#######
#######`,
	}

	wants := []string{
		"1",
		"1",
		"1",
		"1",
		"6",
		"6",
		"196",
	}

	for i, grid := range grids {
		r := strings.NewReader(grid)
		var w bytes.Buffer
		var d aoc.Day3
		d.Part2(r, &w)
		got := strings.TrimSpace(w.String())
		if wants[i] != got {
			t.Fatalf("want '%v' got '%v'", wants[i], got)
		}
	}
}
