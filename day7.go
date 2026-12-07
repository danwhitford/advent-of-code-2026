package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
)

type opcode byte

const (
	eq opcode = iota
	add
	avg
)

type expr struct {
	op    opcode
	val   point
	left  string
	right string
}

func parsePoint(s string) point {
	parts := strings.Split(s, ",")
	var point point
	for i, part := range parts {
		d, err := strconv.Atoi(part)
		if err != nil {
			panic(err)
		}
		switch i {
		case 0:
			point.x = d
		case 1:
			point.y = d
		default:
			panic("too many parts")
		}
	}
	return point
}

func parse(r io.Reader) map[string][]expr {
	table := make(map[string][]expr)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), " ")
		location := fields[0]
		var ex expr

		switch {
		case fields[2] == "at":
			ex.op = eq
			ex.val = parsePoint(fields[3])
		case fields[2] == "between":
			ex.op = avg
			ex.left = fields[3]
			ex.right = fields[5]
		case fields[2][0] == '+', fields[2][0] == '-':
			ex.op = add
			ex.val = parsePoint(fields[2])
			ex.left = fields[4]

			// ex2, prs := table[ex.left]
			// if !prs {
			// 	ex2.op = add
			// 	ex2.val = point{-ex.val.x, -ex.val.y}
			// 	ex2.left = location
			// 	table[ex.left] = ex2
			// } else if ex2.op == add {
			// 	ex2.right = location
			// 	table[ex.left] = ex2
			// }

		default:
			log.Fatalf("cant exprer %v", fields)

		}

		table[location] = append(table[location], ex)
	}

	return table
}

func eval(target string, table map[string][]expr, solved map[string]point) point {
	cached, prs := solved[target]
	if prs {
		return cached
	}
	expr, prs := table[target]
	if !prs {
		log.Printf("NOT IN TABLE '%s'\n", target)
		panic("what is this")
	}

	var point point
	used_expr := expr[0]
	switch expr[0].op {
	case eq:
		point = used_expr.val
	case add:
		// var move_target string
		// log.Printf("LOOKING UP %s\n", target)
		// log.Println(table[expr.left])
		// log.Println(table[expr.right])
		// if expr.left == target {
		// 	move_target = expr.right
		// } else {
		// 	move_target = expr.left
		// }
		// from := eval(move_target, table, solved)
		from := eval(used_expr.left, table, solved)
		p := used_expr.val
		from.x += p.x
		from.y += p.y
		point = from
	case avg:
		lp := eval(used_expr.left, table, solved)
		rp := eval(used_expr.right, table, solved)
		point.x = (lp.x + rp.x) / 2
		point.y = (lp.y + rp.y) / 2
	default:
		panic("what expr?")
	}

	solved[target] = point
	return point
}

func Day7Part1(r io.Reader, w io.Writer) {
	table := parse(r)
	solved := make(map[string]point)
	p := eval("SHOVEL", table, solved)
	fmt.Fprintf(w, "%d,%d\n", p.x, p.y)
}

func Day7Part2(r io.Reader, w io.Writer) {
	table := parse(r)
	solved := make(map[string]point)
	p := eval("X", table, solved)
	fmt.Fprintf(w, "%d,%d\n", p.x, p.y)
}
