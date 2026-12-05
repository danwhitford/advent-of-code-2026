package main_test

import (
	aoc "advent-of-code-2026"
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func TestEval(t *testing.T) {
	type test struct {
		val  int
		code string
		want int
	}
	examples := []test{
		{0, "[3]", 3},
		{3, "[3]", 33},
		{0, "[*9]", 0},
		{123, "[*9]", 1107},
		{118, "[/7]", 16},
		{16, "[/7]", 2},
		{101, "[1->8]", 808},
		{0, "[0->8]", 8},
		{123, "[oct]", 173},
		{173, "[oct]", 255},
		{26, "[bksp]", 2},
		{2, "[bksp]", 0},
	}

	for _, t2 := range examples {
		br := bufio.NewReader(strings.NewReader(t2.code))
		i, _ := aoc.NextInstruction(br)
		got := aoc.Eval([]aoc.Instruction{i}, t2.val)
		if got != t2.want {
			t.Fatalf("[%s] want %v but got %v", t2.code, t2.want, got)
		}
	}
}

func TestEval2(t *testing.T) {
	type test struct {
		val  int
		code string
		want int
	}
	examples := []test{
		{4096, "[*2]", 8192},
	}

	for _, t2 := range examples {
		br := bufio.NewReader(strings.NewReader(t2.code))
		i, _ := aoc.NextInstruction(br)
		got := aoc.EvalSingle(i, t2.val)
		if got != t2.want {
			t.Fatalf("[%s] want %v but got %v", t2.code, t2.want, got)
		}
	}
}

func TestEval_Multi(t *testing.T) {
	type test struct {
		code string
		want int
	}
	examples := []test{
		{"[9][oct][bksp]", 1},
		{"[9][9][9]", 999},
		{"[9][/2][/2]", 2},
	}

	for _, t2 := range examples {
		br := bufio.NewReader(strings.NewReader(t2.code))
		var instructions []aoc.Instruction
		for instruction, hasNext := aoc.NextInstruction(br); hasNext; instruction, hasNext = aoc.NextInstruction(br) {
			instructions = append(instructions, instruction)
		}
		got := aoc.Eval(instructions, 0)
		if got != t2.want {
			t.Fatalf("[%s] want %v but got %v", t2.code, t2.want, got)
		}
	}
}

func TestDay5Part1(t *testing.T) {
	in := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	r := strings.NewReader(in)
	var w bytes.Buffer
	var d aoc.Day5
	d.Part1(r, &w)
	got := w.String()
	if got != "4268\n" {
		t.Fatalf("want 4268 got %s", got)
	}
}

func TestDay5Part2(t *testing.T) {
	in := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	r := strings.NewReader(in)
	var w bytes.Buffer
	var d aoc.Day5
	d.Part2(r, &w)
	got := w.String()
	if got != "35332647\n" {
		t.Fatalf("want 35332647 got %s", got)
	}
}
