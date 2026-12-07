// Package claudeassist holds the larger pieces of AI-generated code used by
// the Advent of Code solutions, kept apart from the hand-written days.
package claudeassist

import (
	"bufio"
	"io"
	"log"
	"math/big"
	"strconv"
	"strings"
)

// Point is an x,y position. It's shared by the day 6 and day 7 helpers.
type Point struct{ X, Y int }

// parsePoint reads "12,-34" or "+12,-34" into a Point.
func parsePoint(s string) Point {
	xs, ys, ok := strings.Cut(s, ",")
	if !ok {
		log.Fatalf("day 7: bad point %q", s)
	}
	x, err := strconv.Atoi(xs)
	if err != nil {
		log.Fatalf("day 7: bad point %q: %v", s, err)
	}
	y, err := strconv.Atoi(ys)
	if err != nil {
		log.Fatalf("day 7: bad point %q: %v", s, err)
	}
	return Point{x, y}
}

// linRow is one linear equation over the unknown locations:
//
//	sum(coef[i] * name_i) = (x, y)
//
// x and y are separate equations that happen to share the same coefficients,
// because every rule in the input treats the two axes the same way. So one row
// solves both axes at once: x holds the right-hand side for the x axis and y
// for the y axis.
//
// coef is sparse (most names don't appear in a given equation) and maps a
// name's column number to its coefficient. A coefficient that becomes zero is
// deleted, so "name i is in this equation" is just "coef has key i".
//
// big.Rat is used so every step is exact: no float rounding to worry about.
type linRow struct {
	coef map[int]*big.Rat
	x, y *big.Rat
}

// subScaled does r = r - m*o, for coefficients and both right-hand sides.
// This is the one operation Gaussian elimination is built from.
func (r *linRow) subScaled(o *linRow, m *big.Rat) {
	tmp := new(big.Rat)
	for k, v := range o.coef {
		c, ok := r.coef[k]
		if !ok {
			c = new(big.Rat)
			r.coef[k] = c
		}
		c.Sub(c, tmp.Mul(m, v))
		if c.Sign() == 0 {
			delete(r.coef, k)
		}
	}
	r.x.Sub(r.x, tmp.Mul(m, o.x))
	r.y.Sub(r.y, tmp.Mul(m, o.y))
}

// SolveDay7 reads the puzzle input, turns each line into an equation, and
// returns every location the equations pin down to a single point.
//
// The three kinds of line become (applied to x and y alike):
//
//	N is at a,b               ->   N          = (a, b)
//	N is +dx,+dy from S       ->   N - S      = (dx, dy)
//	N is between L and R      ->   2N - L - R = (0, 0)     (from N = (L+R)/2)
//
// There can be more unknowns than equations (names that are only ever
// mentioned, never placed), so not every name gets a value. Those are simply
// left out of the result.
func SolveDay7(r io.Reader) map[string]Point {
	// Give every name a column number, in the order we first see it.
	names := []string{}
	col := map[string]int{}
	colOf := func(name string) int {
		i, ok := col[name]
		if !ok {
			i = len(names)
			col[name] = i
			names = append(names, name)
		}
		return i
	}
	rat := func(n int) *big.Rat { return big.NewRat(int64(n), 1) }

	// rows is the system so far, kept in "reduced" form: each row has one
	// pivot column, and that column appears in no other row (with a
	// coefficient of exactly 1 in its own row). pivotRow maps a pivot
	// column to the row that owns it.
	var rows []*linRow
	pivotRow := map[int]int{}

	// add puts one more equation into the reduced system.
	add := func(row *linRow) {
		// 1. Remove every pivot column the new row mentions, by subtracting
		//    a multiple of that pivot's row. Afterwards the new row only
		//    mentions columns that no existing row has claimed.
		for k, c := range row.coef {
			if _, isPivot := pivotRow[k]; !isPivot {
				continue
			}
			m := new(big.Rat).Set(c)
			row.subScaled(rows[pivotRow[k]], m)
		}
		// Ranging over a map while changing it is allowed in Go, but it
		// may or may not visit keys added during the loop. subScaled only
		// adds non-pivot columns (pivots appear in no other row), so a
		// single pass is enough: anything left can't be a pivot.

		// 2. Nothing left means this equation is implied by earlier ones.
		//    If the right-hand side isn't zero too, the input contradicts
		//    itself (0 = something), which should never happen.
		if len(row.coef) == 0 {
			if row.x.Sign() != 0 || row.y.Sign() != 0 {
				log.Fatalf("day 7: inconsistent input (0 = %v,%v)", row.x, row.y)
			}
			return
		}

		// 3. Pick a pivot for this row: the lowest column, so runs are
		//    repeatable. Divide the row through so the pivot is 1.
		p := -1
		for k := range row.coef {
			if p == -1 || k < p {
				p = k
			}
		}
		inv := new(big.Rat).Inv(row.coef[p])
		for _, c := range row.coef {
			c.Mul(c, inv)
		}
		row.x.Mul(row.x, inv)
		row.y.Mul(row.y, inv)

		// 4. Clear the new pivot out of every existing row, so the system
		//    stays fully reduced. This is what lets us read answers off
		//    directly at the end instead of back-substituting.
		for _, other := range rows {
			if c, ok := other.coef[p]; ok {
				other.subScaled(row, new(big.Rat).Set(c))
			}
		}

		pivotRow[p] = len(rows)
		rows = append(rows, row)
	}

	// Turn each input line into a row and add it.
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), " ")
		n := colOf(fields[0])
		row := &linRow{coef: map[int]*big.Rat{}, x: new(big.Rat), y: new(big.Rat)}

		switch {
		case fields[2] == "at": // N = (a, b)
			p := parsePoint(fields[3])
			row.coef[n] = rat(1)
			row.x, row.y = rat(p.X), rat(p.Y)
		case fields[2] == "between": // 2N - L - R = 0
			row.coef[n] = rat(2)
			for _, side := range []string{fields[3], fields[5]} {
				// Using Sub (not a fresh -1) handles "between L and L".
				c := colOf(side)
				if _, ok := row.coef[c]; !ok {
					row.coef[c] = new(big.Rat)
				}
				row.coef[c].Sub(row.coef[c], rat(1))
			}
		case fields[2][0] == '+', fields[2][0] == '-': // N - S = (dx, dy)
			d := parsePoint(fields[2])
			row.coef[n] = rat(1)
			row.coef[colOf(fields[4])] = rat(-1)
			row.x, row.y = rat(d.X), rat(d.Y)
		default:
			log.Fatalf("day 7: can't read line %v", fields)
		}
		add(row)
	}

	// Read off the answers. Because the system is fully reduced, a row whose
	// only coefficient is its pivot says "name = (x, y)" outright. A row with
	// other columns left still depends on a free unknown, so that name has
	// no single value.
	solved := map[string]Point{}
	for p, i := range pivotRow {
		row := rows[i]
		if len(row.coef) != 1 {
			continue
		}
		// A midpoint of two whole-number points can land on a half: (3+4)/2.
		// Day 7 part 1 does that division with Go's integer "/", which rounds
		// towards zero, so round the same way here to match.
		//
		// Caveat: the equations above use the exact midpoint, not the
		// rounded one. That's only safe if nothing else is measured from a
		// half-valued name, because the rounding would then shift everything
		// after it. In the real input only three names come out as halves
		// (JBTCRG, MKCHB, QJQBV), and each is a dead end that no other line
		// mentions, so X is unaffected.
		solved[names[p]] = Point{
			X: truncRat(row.x),
			Y: truncRat(row.y),
		}
	}
	return solved
}

// truncRat turns a fraction into an int, rounding towards zero like Go's
// integer division does (7/2 = 3, -7/2 = -3).
func truncRat(r *big.Rat) int {
	return int(new(big.Int).Quo(r.Num(), r.Denom()).Int64())
}
