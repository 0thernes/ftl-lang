// Package compile parses, checks, and emits C for an FTL program.
package compile

import (
	"github.com/0thernes/ftl/internal/ast"
	"github.com/0thernes/ftl/internal/check"
	"github.com/0thernes/ftl/internal/gen"
	"github.com/0thernes/ftl/internal/parser"
)

// Front parses and type-checks src.
func Front(src string) (*ast.File, *check.Info, error) {
	file, err := parser.Parse(src)
	if err != nil {
		return nil, nil, err
	}
	info, err := check.Check(file)
	if err != nil {
		return nil, nil, err
	}
	return file, info, nil
}

// Compile returns the C translation of src.
func Compile(src string) (string, error) {
	file, info, err := Front(src)
	if err != nil {
		return "", err
	}
	return gen.Generate(file, info), nil
}
