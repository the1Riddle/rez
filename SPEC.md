# rez v1 Specification

## Design constraints

- Interpreter-only for v1
- C-like syntax with `{}` blocks and `;` statement terminators
- Static typing (`int`, `bool`, `string`, `void`)
- Extensibility-oriented architecture (separate lexer/parser/type checker/evaluator)

## Grammar (EBNF-style)

```ebnf
Program      = { Statement } EOF ;

Statement    = VarStmt | AssignStmt | ReturnStmt | IfStmt | WhileStmt | FnDecl | ExprStmt | Block ;
Block        = "{" { Statement } "}" ;

VarStmt      = "var" Identifier ":" Type "=" Expression ";" ;
AssignStmt   = Identifier "=" Expression ";" ;
ReturnStmt   = "return" [ Expression ] ";" ;
IfStmt       = "if" "(" Expression ")" Block [ "else" Block ] ;
WhileStmt    = "while" "(" Expression ")" Block ;
FnDecl       = "func" Identifier "(" [ ParameterList ] ")" [ Type ] Block ;
ParameterList= Parameter { "," Parameter } ;
Parameter    = IdentifierList Type ;
IdentifierList = Identifier { "," Identifier } ;
ExprStmt     = Expression ";" ;
ArgList      = Expression { "," Expression } ;

Expression   = Or ;
Or           = And { "||" And } ;
And          = Equality { "&&" Equality } ;
Equality     = Comparison { ("==" | "!=") Comparison } ;
Comparison   = Term { ("<" | "<=" | ">" | ">=") Term } ;
Term         = Factor { ("+" | "-") Factor } ;
Factor       = Unary { ("*" | "/" | "%") Unary } ;
Unary        = ("!" | "-") Unary | Call ;
Call         = Primary { "(" [ ArgList ] ")" } ;
Primary      = Integer | String | Bool | Identifier | "(" Expression ")" ;

Type         = "int" | "bool" | "string" | "void" ;
```

## Runtime semantics

- Variables are lexically scoped.
- `var` introduces a new variable in current scope and requires a declared type.
- Assignment updates an existing variable found by walking outward lexical scopes.
- Functions close over lexical environment where defined.
- `if`/`while` conditions must be `bool`.
- Arithmetic operators apply to `int`; `+` also supports `string + string`.
- Equality operators require matching operand types.
- `print(...)` is a builtin function that writes each argument's display form separated by spaces and ends with newline.
- `return` exits nearest function.
- Non-shebang files execute by calling `main` as the entrypoint; `main` must be `func main() {}` or `func main() void {}`.
- Files whose first line starts with `#!` execute as scripts, evaluating top-level statements directly.

## Error behavior

- Lexer/parser/type/runtime phases each produce structured errors with line/column when available.
- Parser recovers after statement errors by synchronizing to `;` or `}` and continues reporting additional syntax errors.
- Type errors stop execution before runtime.
- Runtime errors stop current execution and return non-zero exit code in CLI mode.
