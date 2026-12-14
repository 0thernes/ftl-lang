package check

import (
	"github.com/0thernes/ftl/internal/ast"
)

func (c *checker) checkSwap(e *ast.Call) {
	if len(e.Args) != 2 {
		c.err(e.P, "swap expects two functions")
	}
	a, aok := e.Args[0].(*ast.Ident)
	b, bok := e.Args[1].(*ast.Ident)
	if !aok || !bok {
		c.err(e.P, "swap expects function names")
	}
	fa, fb := c.funcs[a.Name], c.funcs[b.Name]
	if fa == nil || fb == nil || fa.decl == nil || fb.decl == nil || !fa.decl.Swap || !fb.decl.Swap {
		c.err(e.P, "swap expects two @swap functions")
	}
	if len(fa.params) != len(fb.params) || !same(fa.result, fb.result) {
		c.err(e.P, "swap functions must have the same type")
	}
	for i := range fa.params {
		if !same(fa.params[i], fb.params[i]) {
			c.err(e.P, "swap functions must have the same type")
		}
	}
	if energyOf(fb.decl) > energyOf(fa.decl) {
		c.err(e.P, "swap would widen the energy cost")
	}
}

func energyOf(fn *ast.FuncDecl) int64 {
	if fn == nil || !fn.HasEnergy {
		return 0
	}
	return fn.Energy
}
