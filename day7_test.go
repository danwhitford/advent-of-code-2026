package main

import (
	"bytes"
	"errors"
	"os"
	"slices"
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
	want := map[string][]expr{
		"A":      {{op: eq, val: point{10606, 13707}}, {op: add, val: point{-17, 161}, left: "B"}},
		"B":      {{op: add, val: point{17, -161}, left: "A"}},
		"C":      {{op: add, val: point{-91, 60}, left: "D"}},
		"D":      {{op: add, val: point{91, -60}, left: "C"}, {op: avg, left: "E", right: "B"}},
		"E":      {{op: eq, val: point{10379, 13888}}},
		"F":      {{op: eq, val: point{9960, 13817}}},
		"G":      {{op: add, val: point{0, 0}, left: "H"}},
		"H":      {{op: add, val: point{0, 0}, left: "G"}},
		"SHOVEL": {{op: avg, left: "F", right: "C"}},
	}
	if len(table) != len(want) {
		t.Fatalf("want %d entries, got %d: %+v", len(want), len(table), table)
	}
	for k, w := range want {
		if got, ok := table[k]; !ok || !slices.Equal(got, w) {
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
		if got, _ := eval(c.name, table, solved); got != c.want {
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
	got, _ := eval("B", table, solved)
	want := point{17, -161}
	if got != want {
		t.Fatalf("want %v (from cached A), got %v", want, got)
	}
}

func TestDay7EvalUnknownFails(t *testing.T) {
	table := parse(strings.NewReader(day7In))
	if _, ok := eval("Z", table, map[string]point{}); ok {
		t.Fatal("expected evaluating Z (not in input) to fail")
	}
}

func TestDay7EvalCycleFails(t *testing.T) {
	table := parse(strings.NewReader(day7In))
	solved := map[string]point{}
	// G and H only point at each other, so neither can be resolved.
	if _, ok := eval("G", table, solved); ok {
		t.Fatal("expected G (cycle with H) to fail")
	}
	if _, ok := solved["G"]; ok {
		t.Error("failed G should not be cached")
	}
}

func TestDay7Part1(t *testing.T) {
	var w bytes.Buffer
	Day7Part1(strings.NewReader(day7In), &w)
	got := strings.TrimSpace(w.String())
	if got != "10185,13797" {
		t.Fatalf("want '10185,13797' got '%v'", got)
	}
}

func TestDay7Part1_Real(t *testing.T) {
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

func TestDay7Part2_Real(t *testing.T) {
	f, err := os.Open("inputs/day7")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			t.Skip("Skipping day 7 real test as input isn't present")
		} else {
			t.Fatal(err)
		}
	}
	defer f.Close()
	// Matches the throwaway Python solver; not yet confirmed on the site.
	var w bytes.Buffer
	Day7Part2(f, &w)
	got := strings.TrimSpace(w.String())
	if got != "17537,13787" {
		t.Fatalf("want '17537,13787' got '%v'", got)
	}
}
