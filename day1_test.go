package main

import (
	"bytes"
	"strings"
	"testing"
)

var test_in = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestDay1Part1(t *testing.T) {
	test_reader := strings.NewReader(test_in)
	var test_out bytes.Buffer
	Day1Part1(test_reader, &test_out)
	got := test_out.String()
	if got != "186276\n" {
		t.Fatalf("Failed got '%v'", got)
	}
}

func TestDay1Part2(t *testing.T) {
	test_reader := strings.NewReader(test_in)
	var test_out bytes.Buffer
	Day1Part2(test_reader, &test_out)
	got := test_out.String()
	if got != "193050\n" {
		t.Fatalf("Failed got '%v'", got)
	}
}
