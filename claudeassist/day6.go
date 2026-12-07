package claudeassist

// FilterByCorners narrows down the candidate positions for target (day 6
// part 2) using the grid's corners.
//
// A corner is a node with exactly two neighbours. On a grid, the number of
// steps from a corner to (x, y) is a straight line in x and y: it goes up by
// one for each step away from the corner along either axis, so it equals
// s0*x + s1*y + const, where the signs (s0, s1) depend on which of the four
// corners it is.
//
// That means for any two nodes, the difference in their distances from a
// corner equals s0*dx + s1*dy between their positions. For a candidate p to
// be the target's real position, the following must hold for every corner:
// there's one choice of signs that makes
//
//	dist(corner, target) - dist(corner, k) == s0*(p.X-k.X) + s1*(p.Y-k.Y)
//
// true for every known node k at once. Candidates that fail for any corner
// are dropped.
func FilterByCorners(adj map[int][]int, known map[int]Point, target int, cands []Point) []Point {
	signs := [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

	var corners []map[int]int
	for n, nbs := range adj {
		if len(nbs) == 2 {
			corners = append(corners, bfsDistances(adj, n))
		}
	}

	var out []Point
	for _, p := range cands {
		ok := true
		for _, dc := range corners {
			fits := false
			for _, s := range signs {
				all := true
				for k, q := range known {
					if dc[target]-dc[k] != s[0]*(p.X-q.X)+s[1]*(p.Y-q.Y) {
						all = false
						break
					}
				}
				if all {
					fits = true
					break
				}
			}
			if !fits {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, p)
		}
	}
	return out
}

// bfsDistances returns the number of steps from start to every node it can
// reach, by breadth-first search over the adjacency list. It's a copy of
// bfs_distances in day6.go, so this package doesn't depend on package main.
func bfsDistances(adj map[int][]int, start int) map[int]int {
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
