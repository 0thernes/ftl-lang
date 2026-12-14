package check

import "github.com/0thernes/ftl/internal/ast"

// freeOnce rejects a second free of the same local, including a free that
// might run twice because it sits in a loop. A free on either branch of an
// if counts, so a later free is rejected even when one path would have been
// safe. That is the conservative direction.
func (c *checker) freeOnce(b *ast.Block) {
	if b == nil {
		return
	}
	c.walkFree(b, map[string]bool{}, false)
}

func (c *checker) walkFree(s ast.Stmt, freed map[string]bool, inLoop bool) {
	if s == nil {
		return
	}
	switch s := s.(type) {
	case *ast.Block:
		for _, st := range s.Stmts {
			c.walkFree(st, freed, inLoop)
		}
	case *ast.ExprStmt:
		c.seeFree(s.X, freed, inLoop)
	case *ast.LetStmt:
		c.seeFree(s.Value, freed, inLoop)
	case *ast.AssignStmt:
		c.seeFree(s.Value, freed, inLoop)
		if id, ok := s.Target.(*ast.Ident); ok {
			delete(freed, id.Name)
		}
	case *ast.IfStmt:
		thenF := copyFreed(freed)
		c.walkFree(s.Then, thenF, inLoop)
		elseF := copyFreed(freed)
		if s.Else != nil {
			c.walkFree(s.Else, elseF, inLoop)
		}
		for name, dead := range thenF {
			if dead {
				freed[name] = true
			}
		}
		for name, dead := range elseF {
			if dead {
				freed[name] = true
			}
		}
	case *ast.WhileStmt:
		c.walkFree(s.Body, copyFreed(freed), true)
	case *ast.ForStmt:
		c.walkFree(s.Body, copyFreed(freed), true)
	case *ast.RegionStmt:
		c.walkFree(s.Body, freed, inLoop)
	case *ast.DeferStmt:
		c.walkFree(s.Body, freed, inLoop)
	case *ast.MatchStmt:
		for i := range s.Arms {
			c.walkFree(s.Arms[i].Body, copyFreed(freed), inLoop)
		}
	}
}

func (c *checker) seeFree(e ast.Expr, freed map[string]bool, inLoop bool) {
	call, ok := e.(*ast.Call)
	if !ok || call.Func != "free" || len(call.Args) != 1 {
		return
	}
	id, ok := call.Args[0].(*ast.Ident)
	if !ok {
		return
	}
	if inLoop {
		c.err(call.P, "free of "+id.Name+" is inside a loop")
	}
	if freed[id.Name] {
		c.err(call.P, "free of "+id.Name+" is more than once")
	}
	freed[id.Name] = true
}

func copyFreed(m map[string]bool) map[string]bool {
	n := make(map[string]bool, len(m))
	for k, v := range m {
		n[k] = v
	}
	return n
}
