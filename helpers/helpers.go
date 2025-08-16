package helpers

import "strings"

func IsValidRoomName(name string) bool {
	return name != "" && !strings.HasPrefix(name, "L") && !strings.HasPrefix(name, "#")
}

func (fg *FlowGraph) AddEdge(u, v, cap int) {
    fe := Edge{To: v, Rev: len(fg.G[v]), Cap: cap}
    be := Edge{To: u, Rev: len(fg.G[u]), Cap: 0}
    fg.G[u] = append(fg.G[u], fe)
    fg.G[v] = append(fg.G[v], be)
}

func NewFlowGraph(n int) *FlowGraph {
    g := make([][]Edge, n)
    return &FlowGraph{G: g}
}