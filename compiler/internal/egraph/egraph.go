// Package egraph is a tiny equality graph for integer expressions.
// Design after the colored e-graph in tsotchke/eshkol (diff_egglog.cpp) at
// aae4153. No code is copied. It is not wired into the Levenshtein translation.
package egraph

import "strconv"

// ID is an e-class.
type ID int

type node struct {
	op   string
	args []ID
	con  int64
}

// Graph saturates a few arithmetic identities.
type Graph struct {
	nodes []node
	par   []ID
	memo  map[string]ID
}

// New returns an empty graph.
func New() *Graph {
	return &Graph{memo: map[string]ID{}}
}

// Const interns an integer.
func (g *Graph) Const(v int64) ID { return g.add("const", v) }

// Add interns op(args...).
func (g *Graph) Add(op string, args ...ID) ID {
	return g.add(op, 0, args...)
}

func (g *Graph) add(op string, con int64, args ...ID) ID {
	key := op + ":" + strconv.FormatInt(con, 10)
	for _, a := range args {
		key += "," + strconv.Itoa(int(g.Find(a)))
	}
	if id, ok := g.memo[key]; ok {
		return g.Find(id)
	}
	id := ID(len(g.nodes))
	cp := append([]ID(nil), args...)
	g.nodes = append(g.nodes, node{op: op, args: cp, con: con})
	g.par = append(g.par, id)
	g.memo[key] = id
	return id
}

// Find is the current representative.
func (g *Graph) Find(id ID) ID {
	if g.par[id] != id {
		g.par[id] = g.Find(g.par[id])
	}
	return g.par[id]
}

// Union merges two classes. It reports whether the classes were distinct.
func (g *Graph) Union(a, b ID) bool {
	a, b = g.Find(a), g.Find(b)
	if a == b {
		return false
	}
	g.par[a] = b
	return true
}

// Saturate applies x+0=x, x*1=x, and x*0=0 until nothing changes.
func (g *Graph) Saturate() {
	for step := 0; step < 64; step++ {
		hit := false
		n := len(g.nodes)
		for i := 0; i < n; i++ {
			nd := g.nodes[i]
			switch nd.op {
			case "+":
				if len(nd.args) == 2 && g.isConst(nd.args[1], 0) {
					hit = g.Union(ID(i), nd.args[0]) || hit
				}
				if len(nd.args) == 2 && g.isConst(nd.args[0], 0) {
					hit = g.Union(ID(i), nd.args[1]) || hit
				}
			case "*":
				if len(nd.args) == 2 && g.isConst(nd.args[1], 1) {
					hit = g.Union(ID(i), nd.args[0]) || hit
				}
				if len(nd.args) == 2 && g.isConst(nd.args[0], 1) {
					hit = g.Union(ID(i), nd.args[1]) || hit
				}
				if len(nd.args) == 2 && (g.isConst(nd.args[0], 0) || g.isConst(nd.args[1], 0)) {
					hit = g.Union(ID(i), g.Const(0)) || hit
				}
			}
		}
		if !hit {
			return
		}
	}
}

func (g *Graph) isConst(id ID, v int64) bool {
	id = g.Find(id)
	for i, nd := range g.nodes {
		if g.Find(ID(i)) != id {
			continue
		}
		if nd.op == "const" && nd.con == v {
			return true
		}
	}
	return false
}

// Cost is the number of nodes in the class of id after saturation.
// A class that contains a constant reports 1.
func (g *Graph) Cost(id ID) int {
	id = g.Find(id)
	if g.isConst(id, 0) || g.constOf(id) {
		return 1
	}
	n := 0
	for i := range g.nodes {
		if g.Find(ID(i)) == id {
			n++
		}
	}
	if n == 0 {
		return 1
	}
	return n
}

func (g *Graph) constOf(id ID) bool {
	id = g.Find(id)
	for i, nd := range g.nodes {
		if g.Find(ID(i)) == id && nd.op == "const" {
			return true
		}
	}
	return false
}
