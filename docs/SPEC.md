# FTL grammar (v1)

This is the grammar the compiler accepts. Anything not here is roadmap, even if a keyword exists.

```
file        = { import | const | struct | enum | func } ;
import      = "import" string ";" ;
const       = "const" ident ":" type "=" expr ";" ;
struct      = "struct" [ "packed" ] [ "align" "(" int ")" ] ident "{" { field } "}" ;
field       = ident ":" type [ ":" int ] ";" ;
enum        = "enum" ident "{" variant { "," variant } "}" ;
variant     = ident [ "(" type ")" ] ;
func        = [ "extern" ] "fn" [ "(" ident ":" type ")" ] ident
              [ "<" ident { "," ident } ">" ]
              "(" [ param { "," param } ] ")" [ "->" type ]
              ( block | ";" ) ;
param       = ident ":" type ;
type        = ident | "[" type "]" | "fn" "(" [ type { "," type } ] ")" [ "->" type ]
            | "(" type "," type { "," type } ")" ;
block       = "{" { stmt } "}" ;
stmt        = "let" ident [ ":" type ] "=" expr ";"
            | "var" ident [ ":" type ] "=" expr ";"
            | expr "=" expr ";"
            | "if" expr block [ "else" ( if | block ) ]
            | "while" expr block
            | "for" ident "in" expr ".." expr block
            | "return" [ expr ] ";"
            | "defer" stmt
            | "match" expr "{" { arm } "}"
            | expr ";" ;
arm         = ( ident [ "(" ident ")" ] | "_" ) "->" block ;
expr        = unary { binop unary } | unary "as" type ;
unary       = ( "!" | "-" | "~" ) unary | postfix ;
postfix     = primary { "[" expr [ ".." expr ] "]" | "." ident | "." int
            | "::" "<" type { "," type } ">" "(" args ")" | "(" args ")" } ;
primary     = ident | int | float | string | char | "true" | "false"
            | "(" [ expr { "," expr } ] ")"
            | "fn" "(" [ param { "," param } ] ")" [ "->" type ] block
            | "make" "(" "[" type "]" "," expr ")"
            | ident "{" fieldinit { "," fieldinit } "}" ;
```

`..` on a value is a bit slice (`hi..lo`, inclusive). `..` in `for` is a half-open range. `int` and `i64` are the same type. `byte` and `u8` are the same type.

Generic calls use the turbofish: `id::<int>(1)`. Lambdas do not capture locals. Integer `+` `-` `*` wrap. Debug builds trap signed overflow instead and do not delete bounds checks.
