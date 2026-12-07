package main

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

type point struct{ x, y int }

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
		if i == 0 {
			point.x = d
		} else if i == 1 {
			point.y = d
		} else {
			panic("too many parts")
		}
	}
	return point
}

func parse(r io.Reader) map[string]expr {
	table := make(map[string]expr)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), " ")
		location := fields[0]
		var expr expr

		switch {
		case fields[2] == "at":
			expr.op = eq
			expr.val = parsePoint(fields[3])
		case fields[2] == "between":
			expr.op = avg
			expr.left = fields[3]
			expr.right = fields[5]
		case fields[2][0] == '+', fields[2][0] == '-':
			expr.op = add
			expr.val = parsePoint(fields[2])
			expr.left = fields[4]
		default:
			log.Fatalf("cant exprer %v", fields)

		}

		table[location] = expr
	}

	return table
}

func eval(target string, table map[string]expr, solved map[string]point) point {
	cached, prs := solved[target]
	if prs {
		return cached
	}
	expr, prs := table[target]
	if !prs {
		panic("what is this")
	}

	var point point
	switch expr.op {
	case eq:
		point = expr.val
	case add:
		from := eval(expr.left, table, solved)
		p := expr.val
		from.x += p.x
		from.y += p.y
		point = from
	case avg:
		lp := eval(expr.left, table, solved)
		rp := eval(expr.right, table, solved)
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
	//for k, v := range table {
	//	fmt.Printf("%+s: %+v\n", k, v)
	//}

	solved := make(map[string]point)
	p := eval("SHOVEL", table, solved)
	fmt.Println(p)

	//for k, v := range solved {
	//	fmt.Printf("%+s: %+v\n", k, v)
	//}
}

func Day7Part2(r io.Reader, w io.Writer) {}
