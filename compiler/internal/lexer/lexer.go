// Package lexer tokenizes FTL source.
package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind is a token class.
type Kind int

const (
	EOF Kind = iota
	Ident
	Int
	Float
	String
	Char
	// keywords
	Fn
	Let
	Var
	If
	Else
	While
	For
	In
	Return
	Struct
	True
	False
	Make
	As
	Arrow
	Const
	Defer
	Enum
	Match
	Import
	Extern
	Packed
	Trait
	Impl
	Region
	// punctuation
	LParen
	RParen
	LBrace
	RBrace
	LBrack
	RBrack
	Comma
	Colon
	Semi
	Dot
	Plus
	Minus
	Star
	Slash
	Percent
	Assign
	Eq
	NotEq
	Lt
	LtEq
	Gt
	GtEq
	And
	Or
	Not
	DotDot
	ColonColon
	Shl
	Shr
	Amp
	Pipe
	Caret
	Tilde
	At
)

var keywords = map[string]Kind{
	"fn": Fn, "let": Let, "var": Var, "if": If, "else": Else,
	"while": While, "for": For, "in": In, "return": Return, "struct": Struct,
	"true": True, "false": False, "make": Make, "as": As,
	"const": Const, "defer": Defer, "enum": Enum, "match": Match,
	"import": Import, "extern": Extern, "packed": Packed,
	"trait": Trait, "impl": Impl, "region": Region,
}

// Token is one lexeme.
type Token struct {
	Kind Kind
	Lit  string
	Val  int64
	FVal float64
	Line int
	Col  int
}

func (t Token) String() string {
	if t.Lit != "" {
		return fmt.Sprintf("%s(%q)", t.Kind, t.Lit)
	}
	return t.Kind.String()
}

func (k Kind) String() string {
	names := [...]string{
		EOF: "EOF", Ident: "ident", Int: "int", Float: "float", String: "string", Char: "char",
		Fn: "fn", Let: "let", Var: "var", If: "if", Else: "else",
		While: "while", For: "for", In: "in", Return: "return", Struct: "struct",
		True: "true", False: "false", Make: "make", As: "as", Arrow: "->",
		Const: "const", Defer: "defer", Enum: "enum", Match: "match",
		Import: "import", Extern: "extern", Packed: "packed",
		Trait: "trait", Impl: "impl", Region: "region",
		LParen: "(", RParen: ")", LBrace: "{", RBrace: "}",
		LBrack: "[", RBrack: "]", Comma: ",", Colon: ":", Semi: ";", Dot: ".",
		Plus: "+", Minus: "-", Star: "*", Slash: "/", Percent: "%",
		Assign: "=", Eq: "==", NotEq: "!=", Lt: "<", LtEq: "<=", Gt: ">", GtEq: ">=",
		And: "&&", Or: "||", Not: "!", DotDot: "..",
		ColonColon: "::", Shl: "<<", Shr: ">>", Amp: "&", Pipe: "|", Caret: "^", Tilde: "~",
		At: "@",
	}
	if int(k) < len(names) && names[k] != "" {
		return names[k]
	}
	return fmt.Sprintf("kind(%d)", int(k))
}

// Lex splits src into tokens.
func Lex(src string) ([]Token, error) {
	l := &lexer{src: src, line: 1, col: 1}
	var toks []Token
	for {
		t, err := l.next()
		if err != nil {
			return nil, err
		}
		toks = append(toks, t)
		if t.Kind == EOF {
			return toks, nil
		}
	}
}

type lexer struct {
	src       string
	i         int
	line, col int
	startLine int
	startCol  int
}

func (l *lexer) peek() rune {
	if l.i >= len(l.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.src[l.i:])
	return r
}

func (l *lexer) bump() rune {
	if l.i >= len(l.src) {
		return 0
	}
	r, w := utf8.DecodeRuneInString(l.src[l.i:])
	l.i += w
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *lexer) err(msg string) error {
	return fmt.Errorf("%d:%d: %s", l.startLine, l.startCol, msg)
}

func (l *lexer) skipSpaceAndComments() error {
	for {
		r := l.peek()
		if r == 0 {
			return nil
		}
		if r == '/' && l.i+1 < len(l.src) {
			n := l.src[l.i+1]
			if n == '/' {
				for l.peek() != 0 && l.peek() != '\n' {
					l.bump()
				}
				continue
			}
			if n == '*' {
				l.startLine, l.startCol = l.line, l.col
				l.bump()
				l.bump()
				closed := false
				for l.peek() != 0 {
					if l.peek() == '*' && l.i+1 < len(l.src) && l.src[l.i+1] == '/' {
						l.bump()
						l.bump()
						closed = true
						break
					}
					l.bump()
				}
				if !closed {
					return l.err("unclosed block comment")
				}
				continue
			}
		}
		if unicode.IsSpace(r) {
			l.bump()
			continue
		}
		return nil
	}
}

func (l *lexer) next() (Token, error) {
	if err := l.skipSpaceAndComments(); err != nil {
		return Token{}, err
	}
	l.startLine, l.startCol = l.line, l.col
	r := l.peek()
	if r == 0 {
		return Token{Kind: EOF, Line: l.line, Col: l.col}, nil
	}
	switch r {
	case '(':
		l.bump()
		return l.simple(LParen), nil
	case ')':
		l.bump()
		return l.simple(RParen), nil
	case '{':
		l.bump()
		return l.simple(LBrace), nil
	case '}':
		l.bump()
		return l.simple(RBrace), nil
	case '[':
		l.bump()
		return l.simple(LBrack), nil
	case ']':
		l.bump()
		return l.simple(RBrack), nil
	case ',':
		l.bump()
		return l.simple(Comma), nil
	case ':':
		l.bump()
		if l.peek() == ':' {
			l.bump()
			return l.simple(ColonColon), nil
		}
		return l.simple(Colon), nil
	case ';':
		l.bump()
		return l.simple(Semi), nil
	case '+':
		l.bump()
		return l.simple(Plus), nil
	case '*':
		l.bump()
		return l.simple(Star), nil
	case '%':
		l.bump()
		return l.simple(Percent), nil
	case '-':
		l.bump()
		if l.peek() == '>' {
			l.bump()
			return l.simple(Arrow), nil
		}
		return l.simple(Minus), nil
	case '/':
		l.bump()
		return l.simple(Slash), nil
	case '.':
		l.bump()
		if l.peek() == '.' {
			l.bump()
			return l.simple(DotDot), nil
		}
		return l.simple(Dot), nil
	case '=':
		l.bump()
		if l.peek() == '=' {
			l.bump()
			return l.simple(Eq), nil
		}
		return l.simple(Assign), nil
	case '!':
		l.bump()
		if l.peek() == '=' {
			l.bump()
			return l.simple(NotEq), nil
		}
		return l.simple(Not), nil
	case '<':
		l.bump()
		if l.peek() == '=' {
			l.bump()
			return l.simple(LtEq), nil
		}
		if l.peek() == '<' {
			l.bump()
			return l.simple(Shl), nil
		}
		return l.simple(Lt), nil
	case '>':
		l.bump()
		if l.peek() == '=' {
			l.bump()
			return l.simple(GtEq), nil
		}
		if l.peek() == '>' {
			l.bump()
			return l.simple(Shr), nil
		}
		return l.simple(Gt), nil
	case '&':
		l.bump()
		if l.peek() == '&' {
			l.bump()
			return l.simple(And), nil
		}
		return l.simple(Amp), nil
	case '|':
		l.bump()
		if l.peek() == '|' {
			l.bump()
			return l.simple(Or), nil
		}
		return l.simple(Pipe), nil
	case '^':
		l.bump()
		return l.simple(Caret), nil
	case '~':
		l.bump()
		return l.simple(Tilde), nil
	case '@':
		l.bump()
		return l.simple(At), nil
	case '"':
		return l.string()
	case '\'':
		return l.char()
	}
	if k, ok := unicodeOps[r]; ok {
		l.bump()
		return l.simple(k), nil
	}
	if unicode.IsDigit(r) {
		return l.number()
	}
	if isIdentStart(r) {
		return l.ident()
	}
	l.bump()
	return Token{}, l.err(fmt.Sprintf("unexpected character %q", r))
}

// unicodeOps are single-codepoint spellings of the ASCII operators.
// The formatter prints the ASCII form.
var unicodeOps = map[rune]Kind{
	'×': Star, '⋅': Star, '∙': Star, '＋': Plus,
	'÷': Slash, '−': Minus,
	'≤': LtEq, '≥': GtEq, '≠': NotEq, '≡': Eq,
	'→': Arrow, '∧': And, '∨': Or, '¬': Not,
	'«': Shl, '»': Shr, '…': DotDot,
}

func (l *lexer) simple(k Kind) Token {
	return Token{Kind: k, Line: l.startLine, Col: l.startCol}
}

func isIdentStart(r rune) bool {
	if r == '_' || unicode.IsLetter(r) {
		return true
	}
	if unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) {
		return false
	}
	return r >= 128 && !unicode.IsSpace(r) && !unicode.IsControl(r)
}

func isIdentCont(r rune) bool {
	if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
		return true
	}
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Pc, r) {
		return true
	}
	return r >= 128 && !unicode.IsSpace(r) && !unicode.IsControl(r)
}

func (l *lexer) ident() (Token, error) {
	start := l.i
	l.bump()
	for isIdentCont(l.peek()) {
		l.bump()
	}
	lit := l.src[start:l.i]
	if k, ok := keywords[lit]; ok {
		return Token{Kind: k, Lit: lit, Line: l.startLine, Col: l.startCol}, nil
	}
	return Token{Kind: Ident, Lit: lit, Line: l.startLine, Col: l.startCol}, nil
}

func (l *lexer) number() (Token, error) {
	start := l.i
	for unicode.IsDigit(l.peek()) {
		l.bump()
	}
	if l.peek() == '.' && l.i+1 < len(l.src) && l.src[l.i+1] >= '0' && l.src[l.i+1] <= '9' {
		l.bump()
		for unicode.IsDigit(l.peek()) {
			l.bump()
		}
		lit := l.src[start:l.i]
		var f float64
		var acc float64
		div := 1.0
		seenDot := false
		for _, c := range lit {
			if c == '.' {
				seenDot = true
				continue
			}
			if !seenDot {
				acc = acc*10 + float64(c-'0')
			} else {
				div *= 10
				f += float64(c-'0') / div
			}
		}
		return Token{Kind: Float, Lit: lit, FVal: acc + f, Line: l.startLine, Col: l.startCol}, nil
	}
	lit := l.src[start:l.i]
	var v int64
	for _, c := range lit {
		v = v*10 + int64(c-'0')
		if v < 0 {
			return Token{}, l.err("integer literal overflows int")
		}
	}
	return Token{Kind: Int, Lit: lit, Val: v, Line: l.startLine, Col: l.startCol}, nil
}

func (l *lexer) char() (Token, error) {
	l.bump()
	r := l.bump()
	if r == '\\' {
		esc := l.bump()
		switch esc {
		case 'n':
			r = '\n'
		case 't':
			r = '\t'
		case '\\', '\'':
			r = esc
		case '0':
			r = 0
		default:
			return Token{}, l.err("unknown char escape")
		}
	}
	if r > 255 {
		return Token{}, l.err("char literals are bytes")
	}
	if l.bump() != '\'' {
		return Token{}, l.err("unclosed char literal")
	}
	return Token{Kind: Char, Lit: string(byte(r)), Val: int64(byte(r)), Line: l.startLine, Col: l.startCol}, nil
}

func (l *lexer) string() (Token, error) {
	l.bump() // opening quote
	var b strings.Builder
	for {
		r := l.peek()
		if r == 0 || r == '\n' {
			return Token{}, l.err("unclosed string")
		}
		l.bump()
		if r == '"' {
			break
		}
		if r == '\\' {
			esc := l.bump()
			switch esc {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case '\\':
				b.WriteByte('\\')
			case '"':
				b.WriteByte('"')
			case '0':
				b.WriteByte(0)
			default:
				return Token{}, l.err(fmt.Sprintf("unknown string escape \\%c", esc))
			}
			continue
		}
		b.WriteRune(r)
	}
	return Token{Kind: String, Lit: b.String(), Line: l.startLine, Col: l.startCol}, nil
}
