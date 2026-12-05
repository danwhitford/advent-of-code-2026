package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
)

type Day5 struct{}

type Op byte

const (
	Append = iota
	Mult
	Div
	Replace
	Oct
	Backspade
)

type Instruction struct {
	Op       Op
	Operand  int
	Operand2 int
}

func expect(br *bufio.Reader, want byte) byte {
	c, err := br.ReadByte()
	if err != nil {
		panic(err)
	}
	if c != want {
		log.Fatalf("wanted '%c' got '%c'\n", want, c)
	}
	return c
}

func next(br *bufio.Reader) byte {
	c, err := br.ReadByte()
	if err != nil {
		panic(err)
	}
	return c
}

func nextDigit(br *bufio.Reader) int {
	c := next(br)
	if c < '0' || c > '9' {
		log.Fatalf("%c is not a digit", c)
	}
	d, err := strconv.Atoi(string(c))
	if err != nil {
		panic(err)
	}
	return d
}

func NextInstruction(br *bufio.Reader) (Instruction, bool) {
	c, err := br.ReadByte()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return Instruction{}, false
		}
		panic(err)
	}
	for c == ' ' {
		c, err = br.ReadByte()
		if err != nil {
			panic(err)
		}
	}

	if c != '[' {
		log.Fatalf("wanted [ got %c", c)
	}

	c = next(br)

	switch c {
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		d, err := strconv.Atoi(string(c))
		if err != nil {
			panic(err)
		}
		c, err = br.ReadByte()
		if err != nil {
			panic(err)
		}
		switch c {
		case ']':
			return Instruction{Append, d, 0}, true
		case '-':
			expect(br, '>')
			d2 := nextDigit(br)
			expect(br, ']')
			return Instruction{Replace, d, d2}, true
		default:
			log.Fatalf("how handle %c\n", c)
		}
	case '*':
		d := nextDigit(br)
		expect(br, ']')
		return Instruction{Mult, d, 0}, true
	case '/':
		d := nextDigit(br)
		expect(br, ']')
		return Instruction{Div, d, 0}, true
	case 'o':
		expect(br, 'c')
		expect(br, 't')
		expect(br, ']')
		return Instruction{Oct, 0, 0}, true
	case 'b':
		expect(br, 'k')
		expect(br, 's')
		expect(br, 'p')
		expect(br, ']')
		return Instruction{Backspade, 0, 0}, true
	default:
		log.Fatalf("cant start with %c\n", c)
	}

	log.Fatalf("oops")
	return Instruction{}, false
}

// PermutationsUpTo returns every ordered sequence of length 0..maxK drawn from items.
// If allowRepeats is true, an item can appear more than once (e.g. [c c c]).
// If false, each item is used at most once per sequence.
func PermutationsUpTo[T any](items []T, maxK int, allowRepeats bool) [][]T {
	if !allowRepeats && maxK > len(items) {
		maxK = len(items)
	}

	var result [][]T
	used := make([]bool, len(items))
	cur := make([]T, 0, maxK)

	var rec func()
	rec = func() {
		result = append(result, append([]T(nil), cur...)) // record every length
		if len(cur) == maxK {
			return
		}
		for i, it := range items {
			if !allowRepeats && used[i] {
				continue
			}
			used[i] = true
			cur = append(cur, it)
			rec()
			cur = cur[:len(cur)-1]
			used[i] = false
		}
	}
	rec()
	return result
}

func OpReplace(i, from, to int) int {
	f := fmt.Sprint(from)
	t := fmt.Sprint(to)
	s := fmt.Sprint(i)
	s = strings.ReplaceAll(s, f, t)
	d, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return d
}

func OpOctal(n int) int {
	if n < 0 {
		return -OpOctal(-n)
	}
	result, place := 0, 1
	for n > 0 {
		result += (n % 8) * place
		place *= 10
		n /= 8
	}
	return result
}

func Eval(chunk []Instruction, initial int) int {
	for _, intstr := range chunk {
		switch intstr.Op {
		case Append:
			initial *= 10
			initial += intstr.Operand
		case Mult:
			initial *= intstr.Operand
		case Div:
			initial /= intstr.Operand
		case Replace:
			initial = OpReplace(initial, intstr.Operand, intstr.Operand2)
		case Oct:
			initial = OpOctal(initial)
		case Backspade:
			initial /= 10
		default:
			panic("unkown thing")
		}
	}
	return initial
}

func EvalSingle(intstr Instruction, initial int) int {
	tmp := initial
	switch intstr.Op {
	case Append:
		tmp *= 10
		tmp += intstr.Operand
	case Mult:
		tmp *= intstr.Operand
	case Div:
		tmp /= intstr.Operand
	case Replace:
		tmp = OpReplace(initial, intstr.Operand, intstr.Operand2)
	case Oct:
		tmp = OpOctal(initial)
	case Backspade:
		tmp /= 10
	default:
		panic("unkown thing")
	}
	return tmp
}

func (d Day5) Part1(r io.Reader, w io.Writer) {
	br := bufio.NewReader(r)
	var instructions []Instruction
	for instruction, hasNext := NextInstruction(br); hasNext; instruction, hasNext = NextInstruction(br) {
		instructions = append(instructions, instruction)
	}
	instructionCombos := PermutationsUpTo(instructions, 3, true)
	results := make(map[int]bool)
	for _, combo := range instructionCombos {
		res := Eval(combo, 0)
		// log.Printf("%+v:\t%v\n", combo, res)
		results[res] = true
	}

	total := 0
	for k := range results {
		log.Println(k)
		total += k
	}
	fmt.Fprintln(w, total)
}

func GetNextPresses(state int, instructions []Instruction) []int {
	var states []int
	for _, instr := range instructions {
		res := EvalSingle(instr, state)
		if res < 10_000 {
			states = append(states, res)
		}
	}
	return states
}

func (d Day5) Part2(r io.Reader, w io.Writer) {
	br := bufio.NewReader(r)
	var instructions []Instruction
	for instruction, hasNext := NextInstruction(br); hasNext; instruction, hasNext = NextInstruction(br) {
		instructions = append(instructions, instruction)
	}

	results := make(map[int]bool)
	states := GetNextPresses(0, instructions)
	for len(states) > 0 {
		i := states[0]
		states = states[1:]
		if _, prs := results[i]; prs {
			continue
		}
		results[i] = true
		// log.Println(i)
		states = append(states, GetNextPresses(i, instructions)...)
	}

	total := 0
	for k := range results {
		// log.Println(k)
		total += k
	}
	fmt.Fprintln(w, total)
}
