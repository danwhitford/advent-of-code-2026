package main

import (
	"bytes"
	"strings"
	"testing"
)

var in = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestDay6Part1(t *testing.T) {
	r := strings.NewReader(in)
	var w bytes.Buffer
	Day6Part1(r, &w)
	got := strings.TrimSpace(w.String())
	if got != "6" {
		t.Fatalf("wanted 6 got '%v'", got)
	}
}

func TestDay6Part2(t *testing.T) {
	r := strings.NewReader(in)
	g := parse_graph(r)
	known := map[int]point{
		1: {11, 20},
		2: {10, 22},
		3: {12, 20},
	}
	target := 7
	adj := g.buildAdjacency()
	got := locate(adj, known, target)
	if len(got) < 1 {
		t.Fatal("empty!")
	}
	t.Log(len(got))
	if got[0].x != 12 || got[0].y != 22 {
		t.Fatalf("want {12,22} but got %v", got)
	}
}
