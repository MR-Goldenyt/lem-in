package pathfinder

import (
	"fmt"
	"sort"

	"lem-in/helpers"
	"lem-in/parser"
	"lem-in/simulator"
)

func newFlowGraph(n int) *helpers.FlowGraph {
	g := make([][]helpers.Edge, n)
	return &helpers.FlowGraph{G: g}
}

func addEdge(fg *helpers.FlowGraph, u, v, cap int) {
	fe := helpers.Edge{To: v, Rev: len(fg.G[v]), Cap: cap}
	be := helpers.Edge{To: u, Rev: len(fg.G[u]), Cap: 0}
	fg.G[u] = append(fg.G[u], fe)
	fg.G[v] = append(fg.G[v], be)
}

func bfsAugment(fg *helpers.FlowGraph, s, t int) ([]int, []int) {
	n := len(fg.G)
	prevN := make([]int, n)
	prevE := make([]int, n)
	for i := 0; i < n; i++ {
		prevN[i] = -1
		prevE[i] = -1
	}
	q := []int{s}
	prevN[s] = s

	for h := 0; h < len(q); h++ {
		u := q[h]
		for ei, e := range fg.G[u] {
			if e.Cap > 0 && prevN[e.To] == -1 {
				prevN[e.To] = u
				prevE[e.To] = ei
				if e.To == t {
					return prevN, prevE
				}
				q = append(q, e.To)
			}
		}
	}
	return nil, nil
}

func compressNodeSeqToRooms(seq []int, idIn, idOut map[string]int) helpers.Path {
	rev := make(map[int]string)
	for name, id := range idIn {
		rev[id] = name
	}
	for name, id := range idOut {
		rev[id] = name
	}

	rooms := make([]string, 0, len(seq))
	var last string
	for _, nid := range seq {
		name, ok := rev[nid]
		if !ok {
			continue
		}
		if name == last {
			continue
		}
		last = name
		rooms = append(rooms, name)
	}
	return helpers.Path{Rooms: rooms, Len: len(rooms)}
}

// Solve finds all paths and simulates ant moves
func Solve(im *parser.InputMap) ([][]string, error) {
	if im == nil {
		return nil, fmt.Errorf("ERROR: invalid data format")
	}

	idIn := make(map[string]int)
	idOut := make(map[string]int)
	n := 0
	for r := range im.Rooms {
		idIn[r] = n
		n++
		idOut[r] = n
		n++
	}

	fg := newFlowGraph(n)

	for r := range im.Rooms {
		capacity := 1
		if r == im.Start || r == im.End {
			capacity = 1000000 // large capacity for start and end
		}
		addEdge(fg, idIn[r], idOut[r], capacity)
	}

	for r, links := range im.Adj {
		for t := range links {
			addEdge(fg, idOut[r], idIn[t], 1)
		}
	}

	startIn, ok1 := idIn[im.Start]
	endOut, ok2 := idOut[im.End]
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("ERROR: invalid data format, start or end missing")
	}

	paths := []helpers.Path{}

	for {
		prevN, prevE := bfsAugment(fg, startIn, endOut)
		if prevN == nil {
			break
		}
		var seq []int
		cur := endOut
		for cur != startIn {
			seq = append(seq, cur)
			pn := prevN[cur]
			ei := prevE[cur]
			edge := &fg.G[pn][ei]
			edge.Cap--
			edge.Flow++
			back := &fg.G[cur][edge.Rev]
			back.Cap++
			back.Flow--

			cur = pn
		}
		seq = append(seq, startIn)
		for i, j := 0, len(seq)-1; i < j; i, j = i+1, j-1 {
			seq[i], seq[j] = seq[j], seq[i]
		}
		p := compressNodeSeqToRooms(seq, idIn, idOut)
		paths = append(paths, p)
	}

	if len(paths) == 0 {
		return nil, nil
	}

	sort.Slice(paths, func(i, j int) bool {
		return paths[i].Len < paths[j].Len
	})

	moves := simulator.Simulate(im.Ants, paths)
	return moves, nil
}
