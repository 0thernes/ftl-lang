package compile

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/0thernes/ftl/internal/ast"
	"github.com/0thernes/ftl/internal/parser"
)

// Load parses path and every import it reaches, in dependency order.
func Load(path string) (*ast.File, error) {
	seen := map[string]bool{}
	var load func(string) (*ast.File, error)
	load = func(path string) (*ast.File, error) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		if seen[abs] {
			return &ast.File{}, nil
		}
		seen[abs] = true
		text, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		file, err := parser.Parse(string(text))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		out := &ast.File{}
		dir := filepath.Dir(path)
		for _, im := range file.Imports {
			sub, err := load(filepath.Join(dir, im.Path))
			if err != nil {
				return nil, err
			}
			merge(out, sub)
		}
		merge(out, file)
		out.Imports = nil
		return out, nil
	}
	return load(path)
}

func merge(dst, src *ast.File) {
	dst.Consts = append(dst.Consts, src.Consts...)
	dst.Structs = append(dst.Structs, src.Structs...)
	dst.Enums = append(dst.Enums, src.Enums...)
	dst.Traits = append(dst.Traits, src.Traits...)
	dst.Impls = append(dst.Impls, src.Impls...)
	dst.Funcs = append(dst.Funcs, src.Funcs...)
}
