package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"strconv"
	"strings"

	"advent-of-code-2026/claudeassist"
)

type graph struct {
	nodes []int
	edges [][2]int
}

func (g *graph) add_node(node int) {
	for _, n := range g.nodes {
		if node == n {
			return
		}
	}
	g.nodes = append(g.nodes, node)
}

func AToI(s string) int {
	d, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return d
}

func (g graph) buildAdjacency() map[int][]int {
	adj := make(map[int][]int)
	for _, edge := range g.edges {
		a := edge[0]
		b := edge[1]
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
	return adj
}

func (g graph) eccentricity(adj map[int][]int, start int) int {
	dist := make(map[int]int)
	dist[start] = 0

	queue := []int{start}
	maxDist := 0

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, nb := range adj[curr] {
			if _, prs := dist[nb]; !prs {
				dist[nb] = dist[curr] + 1
				maxDist = dist[nb]
				queue = append(queue, nb)
			}
		}
	}
	return maxDist
}

func (g graph) getCentre() []int {
	adj := g.buildAdjacency()

	bestEcc := math.MaxInt
	var centre []int

	for _, node_s := range g.nodes {
		ecc := g.eccentricity(adj, node_s)
		if ecc < bestEcc {
			bestEcc = ecc
			centre = []int{node_s}
		} else if ecc == bestEcc {
			centre = append(centre, node_s)
		}
	}
	return centre
}

func parse_graph(r io.Reader) graph {
	var g graph
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		n_e := strings.Split(line, "-")
		fm := AToI(n_e[0])
		g.add_node(fm)
		for _, e := range strings.Split(n_e[1], ",") {
			to := AToI(e)
			g.add_node(to)
			g.edges = append(g.edges, [2]int{fm, to})
		}
	}
	return g
}

func Day6Part1(r io.Reader, w io.Writer) {
	g := parse_graph(r)

	// log.Println(g)
	centre := g.getCentre()
	// log.Println(centre)
	fmt.Fprintln(w, centre[0])
}

type point struct{ x, y int }

func bfs_distances(adj map[int][]int, start int) map[int]int {
	dist := make(map[int]int)
	dist[start] = 0

	queue := []int{start}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, nb := range adj[curr] {
			if _, prs := dist[nb]; !prs {
				dist[nb] = dist[curr] + 1
				queue = append(queue, nb)
			}
		}
	}
	return dist
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func locate(adj map[int][]int, known map[int]point, target int) []point {
	dist := bfs_distances(adj, target)

	// draw the ring around the known point nearest the target (fewest cells to test)
	anchor, r := -1, math.MaxInt
	for n := range known {
		d, ok := dist[n]
		if !ok {
			log.Fatalf("known node %d is not reachable from %d", n, target)
		}
		if d < r {
			anchor, r = n, d
		}
	}

	c := known[anchor]
	if r == 0 {
		return []point{c}
	}

	var candidates []point
	tryPoint := func(x, y int) {
		for n, p := range known {
			if abs(x-p.x)+abs(y-p.y) != dist[n] {
				return
			}
		}
		candidates = append(candidates, point{x, y})
	}

	for dx := -r; dx <= r; dx++ {
		dy := r - abs(dx)
		tryPoint(c.x+dx, c.y+dy)
		if dy != 0 {
			tryPoint(c.x+dx, c.y-dy)
		}
	}
	return candidates
}

func Day6Part2(r io.Reader, w io.Writer) {
	g := parse_graph(r)

	// log.Println(g)

	adj := g.buildAdjacency()
	known := map[int]point{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	point := locate(adj, known, 2026)

	// FilterByCorners lives in claudeassist and uses that package's Point
	// type, so convert to it. Its result prints the same way as []point.
	caKnown := make(map[int]claudeassist.Point, len(known))
	for n, p := range known {
		caKnown[n] = claudeassist.Point{X: p.x, Y: p.y}
	}
	caCands := make([]claudeassist.Point, len(point))
	for i, p := range point {
		caCands[i] = claudeassist.Point{X: p.x, Y: p.y}
	}
	rightOne := claudeassist.FilterByCorners(adj, caKnown, 2026, caCands)
	fmt.Fprintln(w, rightOne)
}
