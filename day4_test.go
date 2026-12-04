package main_test

import (
	aoc "advent-of-code-2026"
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestDay4Part1(t *testing.T) {
	examples := []string{
		"rgbrgbrgbr",
		"?rv",
		"o??v???y",
		"??bg?v??",
		"??b?????",
		"???",
	}
	wants := []int{
		3,
		2,
		5,
		4,
		1,
		1,
	}

	for i, ex := range examples {
		got := aoc.SmallestPattern(ex)
		if got != wants[i] {
			t.Fatalf("%v: want '%v' got '%v'", ex, wants[i], got)
		}
	}
}

func TestDay4Part1_RealInput(t *testing.T) {
	r, err := os.Open("inputs/day4")
	if err != nil {
		if os.IsNotExist(err) {
			t.SkipNow()
		}
		t.Fatal(err)
	}
	var d aoc.Day4
	var w bytes.Buffer
	d.Part1(r, &w)
	got := w.String()
	if got != "8046\n" {
		t.Fatalf("want '8046' got '%v'", got)
	}
}

func TestRepeatsWithPartial(t *testing.T) {
	barcode := "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r"
	pattern := "rrovbrgogryybvro"
	if !aoc.RepeatsWithPartial(barcode, pattern) {
		t.Fatal("Shuold be true!")
	}
}

func TestDay4Part2(t *testing.T) {
	barcodes := `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`
	r := strings.NewReader(barcodes)
	var w bytes.Buffer
	var d aoc.Day4
	d.Part2(r, &w)
	got := w.String()
	if got != "16\n" {
		t.Fatalf("want '16' got '%v'", got)
	}
}
