// Package format reprints FTL source with stable indentation.
package format

import (
	"strings"

	"github.com/0thernes/ftl/internal/lexer"
)

// Source returns src with one statement per line and braces on their own indent.
func Source(src string) (string, error) {
	toks, err := lexer.Lex(src)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	ind := 0
	bol := true
	for i, t := range toks {
		if t.Kind == lexer.EOF {
			break
		}
		if t.Kind == lexer.RBrace {
			if ind > 0 {
				ind--
			}
			if !bol {
				b.WriteByte('\n')
				bol = true
			}
		}
		if bol {
			for n := 0; n < ind; n++ {
				b.WriteString("    ")
			}
			bol = false
		} else if spaceBefore(toks, i) {
			b.WriteByte(' ')
		}
		b.WriteString(spell(t))
		switch t.Kind {
		case lexer.LBrace:
			ind++
			b.WriteByte('\n')
			bol = true
		case lexer.Semi, lexer.RBrace:
			b.WriteByte('\n')
			bol = true
		}
	}
	if !bol {
		b.WriteByte('\n')
	}
	return b.String(), nil
}

func spaceBefore(toks []lexer.Token, i int) bool {
	if i == 0 {
		return false
	}
	prev := toks[i-1].Kind
	cur := toks[i].Kind
	switch cur {
	case lexer.Comma, lexer.Semi, lexer.RParen, lexer.RBrack, lexer.RBrace:
		return false
	}
	switch prev {
	case lexer.LParen, lexer.LBrack, lexer.LBrace, lexer.Dot:
		return false
	}
	return true
}

func spell(t lexer.Token) string {
	switch t.Kind {
	case lexer.Ident, lexer.Int, lexer.Float:
		if t.Lit != "" {
			return t.Lit
		}
		return t.Kind.String()
	case lexer.String:
		return quote(t.Lit, '"')
	case lexer.Char:
		return quote(t.Lit, '\'')
	default:
		return t.Kind.String()
	}
}

func quote(s string, q byte) string {
	var b strings.Builder
	b.WriteByte(q)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', q:
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte(q)
	return b.String()
}
