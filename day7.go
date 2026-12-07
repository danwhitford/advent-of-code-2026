package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"

	"advent-of-code-2026/claudeassist"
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

			var ex2 expr
			ex2.op = add
			ex2.val = point{-ex.val.x, -ex.val.y}
			ex2.left = location
			table[ex.left] = append(table[ex.left], ex2)

		default:
			log.Fatalf("cant exprer %v", fields)

		}

		table[location] = append(table[location], ex)
	}

	return table
}

func eval(target string, table map[string][]expr, solved map[string]point) (point, bool) {
	return evalPath(target, table, solved, map[string]bool{})
}

// evalPath resolves target by trying each of its expressions in turn.
// visiting holds the nodes on the current recursion path; reaching one of
// them again is a cycle, so that path fails and the next expression is tried.
func evalPath(target string, table map[string][]expr, solved map[string]point, visiting map[string]bool) (point, bool) {
	cached, prs := solved[target]
	if prs {
		return cached, true
	}
	if visiting[target] {
		return point{}, false
	}
	exprs, prs := table[target]
	if !prs {
		log.Printf("NOT IN TABLE '%s'\n", target)
		return point{}, false
	}

	visiting[target] = true
	defer delete(visiting, target)

	var pnt point
	for _, used_expr := range exprs {
		switch used_expr.op {
		case eq:
			pnt = used_expr.val
		case add:
			from, ok := evalPath(used_expr.left, table, solved, visiting)
			if !ok {
				continue
			}
			p := used_expr.val
			from.x += p.x
			from.y += p.y
			pnt = from
		case avg:
			lp, ok := evalPath(used_expr.left, table, solved, visiting)
			if !ok {
				continue
			}
			rp, ok := evalPath(used_expr.right, table, solved, visiting)
			if !ok {
				continue
			}
			pnt.x = (lp.x + rp.x) / 2
			pnt.y = (lp.y + rp.y) / 2
		default:
			panic("what expr?")
		}
		solved[target] = pnt
		return pnt, true
	}
	return point{}, false
}

func Day7Part1(r io.Reader, w io.Writer) {
	table := parse(r)
	solved := make(map[string]point)
	p, _ := eval("SHOVEL", table, solved)
	fmt.Fprintf(w, "%d,%d\n", p.x, p.y)
}

// Day7Part2 finds where X is.
//
// The recursive eval above can't do it. Some names depend on each other in a
// loop (A is between B and C, C is +dx,+dy from A, ...), so each can only be
// worked out once the others are known, and following links one at a time
// never breaks in. Instead every line is treated as a linear equation and all
// of them are solved together with Gaussian elimination. See claudeassist.SolveDay7.
func Day7Part2(r io.Reader, w io.Writer) {
	solved := claudeassist.SolveDay7(r)
	p, ok := solved["X"]
	if !ok {
		fmt.Fprintln(w, "X is not determined by the input")
		return
	}
	fmt.Fprintf(w, "%d,%d\n", p.X, p.Y)
}
