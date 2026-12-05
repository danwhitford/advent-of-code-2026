package main

import (
	"fmt"
	"io"
	"log"
	"slices"
	"sort"
)

type walker struct {
	curr        int
	steps_taken int
}

var waypoints = []byte("roygbv")

func (d *walker) step() {
	d.curr += 1
	d.curr %= len(waypoints)
	d.steps_taken += 1
}

func (d *walker) walk_to(to byte) {
	d.step()
	for waypoints[d.curr] != to {
		d.step()
	}
}

func Day2Part1(r io.Reader, w io.Writer) {
	var d walker
	route, err := io.ReadAll(r)
	if err != nil {
		log.Fatal(err)
	}
	for _, wp := range route {
		d.walk_to(wp)
	}
	fmt.Fprintf(w, "%v\n", d.steps_taken)
}

func find_step_dist(from byte, to byte) int {
	steps := 0

	idx := slices.Index(waypoints, from)
	idx += 1
	idx %= len(waypoints)
	steps += 1

	for waypoints[idx] != to {
		idx += 1
		idx %= len(waypoints)
		steps += 1
	}
	// log.Printf("cost of %c to %c is %d", from, to, steps)
	return steps
}

func Day2Part2(r io.Reader, w io.Writer) {
	var d walker
	route, err := io.ReadAll(r)
	if err != nil {
		log.Fatal(err)
	}
	sort.Slice(route, func(i, j int) bool {
		return find_step_dist('r', route[i]) > find_step_dist('r', route[j])
	})
	log.Printf("%+v\n", string(route))

	for _, wp := range route {
		d.walk_to(wp)
	}

	fmt.Fprintf(w, "%v\n", d.steps_taken)
}
