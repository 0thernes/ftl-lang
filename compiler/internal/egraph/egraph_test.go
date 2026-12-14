package egraph

import "testing"

func TestAddZero(t *testing.T) {
	g := New()
	x := g.Add("x")
	sum := g.Add("+", x, g.Const(0))
	g.Saturate()
	if g.Find(sum) != g.Find(x) {
		t.Fatalf("x+0 class %d, x class %d", g.Find(sum), g.Find(x))
	}
}

func TestMulZero(t *testing.T) {
	g := New()
	x := g.Add("x")
	p := g.Add("*", x, g.Const(0))
	g.Saturate()
	if !g.isConst(p, 0) {
		t.Fatal("x*0 did not become 0")
	}
	if g.Cost(p) != 1 {
		t.Fatalf("cost %d", g.Cost(p))
	}
}
