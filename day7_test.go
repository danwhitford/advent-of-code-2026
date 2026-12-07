package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

var day7In = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestDay7Parse(t *testing.T) {
	table := parse(strings.NewReader(day7In))
	want := map[string]expr{
		"A":      {op: eq, val: point{10606, 13707}},
		"B":      {op: add, val: point{17, -161}, left: "A"},
		"C":      {op: add, val: point{-91, 60}, left: "D"},
		"D":      {op: avg, left: "E", right: "B"},
		"E":      {op: eq, val: point{10379, 13888}},
		"F":      {op: eq, val: point{9960, 13817}},
		"G":      {op: add, val: point{0, 0}, left: "H"},
		"H":      {op: add, val: point{0, 0}, left: "G"},
		"SHOVEL": {op: avg, left: "F", right: "C"},
	}
	if len(table) != len(want) {
		t.Fatalf("want %d entries, got %d: %+v", len(want), len(table), table)
	}
	for k, w := range want {
		if got, ok := table[k]; !ok || got != w {
			t.Errorf("%s: want %+v, got %+v (present=%v)", k, w, got, ok)
		}
	}
}

func TestDay7Eval(t *testing.T) {
	table := parse(strings.NewReader(day7In))
	solved := make(map[string]point)
	// Worked by hand:
	// B = A + (17,-161)          = (10623,13546)
	// D = avg(E, B)              = (10501,13717)
	// C = D + (-91,+60)          = (10410,13777)
	// SHOVEL = avg(F, C)         = (10185,13797)
	cases := []struct {
		name string
		want point
	}{
		{"A", point{10606, 13707}},
		{"B", point{10623, 13546}},
		{"D", point{10501, 13717}},
		{"C", point{10410, 13777}},
		{"SHOVEL", point{10185, 13797}},
	}
	for _, c := range cases {
		if got := eval(c.name, table, solved); got != c.want {
			t.Errorf("%s: want %v, got %v", c.name, c.want, got)
		}
	}
	// G depends on the undefined H, so it must never have been evaluated.
	if _, ok := solved["G"]; ok {
		t.Errorf("G should not have been evaluated")
	}
}

func TestDay7EvalUsesCache(t *testing.T) {
	table := parse(strings.NewReader(day7In))
	solved := map[string]point{"A": {0, 0}}
	if got, want := eval("B", table, solved), (point{17, -161}); got != want {
		t.Fatalf("want %v (from cached A), got %v", want, got)
	}
}

func TestDay7EvalUnknownPanics(t *testing.T) {
	table := parse(strings.NewReader(day7In))
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic evaluating Z (not in input)")
		}
	}()
	eval("Z", table, map[string]point{})
}

func TestDay7Part1(t *testing.T) {
	var w bytes.Buffer
	Day7Part1(strings.NewReader(day7In), &w)
	got := strings.TrimSpace(w.String())
	if got != "10185,13797" {
		t.Fatalf("want '10185,13797' got '%v'", got)
	}
}

func TestDay7Part2_Real(t *testing.T) {
	f, err := os.Open("inputs/day7")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			t.Skip("Skipping day 7 real test as input isn't present")
		} else {
			t.Fatal(err)
		}
	}
	var w bytes.Buffer
	Day7Part1(f, &w)
	got := strings.TrimSpace(w.String())
	if got != "19959,11185" {
		t.Fatalf("want '19959,11185' got '%v'", got)
	}
}

func TestDay7Part2(t *testing.T) {
	t.Skip("Day 7 part 2 not implemented yet")
}
