package main_test

import (
	aoc "advent-of-code-2026"
	"bytes"
	"strings"
	"testing"
)

func TestDay2Part1(t *testing.T) {
	routes := []string{
		"obbvb",
		"roygbv",
		"vbgyor",
		"vvvvvv",
	}
	want := []string{
		"16",
		"11",
		"30",
		"35",
	}
	for i, route := range routes {
		in := strings.NewReader(route)
		var out bytes.Buffer
		var d aoc.Day2
		d.Part1(in, &out)
		got, err := out.ReadString('\n')
		if err != nil {
			t.Fatalf("got error in test. %v", err)
		}
		if strings.TrimSpace(got) != strings.TrimSpace(want[i]) {
			t.Fatalf("want '%v' but got '%v'", want[i], got)
		}
	}
}

func TestDay2Part2(t *testing.T) {
	routes := []string{
		"rybryb",
		"vrvbvg",
		"groovyyoyo",
		"roygbvroygbvroygbv",
	}
	want := []string{
		"32",
		"33",
		"55",
		"103",
	}
	for i, route := range routes {
		in := strings.NewReader(route)
		var out bytes.Buffer
		var d aoc.Day2
		d.Part2(in, &out)
		got, err := out.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(got) != strings.TrimSpace(want[i]) {
			t.Fatalf("want '%v' but got '%v'", want[i], got)
		}
	}
}
