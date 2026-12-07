package claudeassist

import (
	"strings"
	"testing"
)

// The day 7 example from the puzzle, with G and H added as a pair that only
// refer to each other.
var day7In = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

// The linear solver must agree with the hand-worked example, and must leave
// G and H out: they only point at each other, so they have no single value.
func TestDay7SolveLinear(t *testing.T) {
	solved := SolveDay7(strings.NewReader(day7In))
	want := map[string]Point{
		"A":      {10606, 13707},
		"B":      {10623, 13546},
		"C":      {10410, 13777},
		"D":      {10501, 13717},
		"E":      {10379, 13888},
		"F":      {9960, 13817},
		"SHOVEL": {10185, 13797},
	}
	for name, w := range want {
		if got, ok := solved[name]; !ok || got != w {
			t.Errorf("%s: want %v, got %v (solved=%v)", name, w, got, ok)
		}
	}
	for _, name := range []string{"G", "H"} {
		if _, ok := solved[name]; ok {
			t.Errorf("%s should not be determined", name)
		}
	}
}
