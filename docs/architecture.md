# Architecture

rez is organized as a small interpreter pipeline with clearly separated stages.

## High-level flow

For file execution, the CLI in `cmd/rez` reads source and passes it to the runner in `internal/run`.

The runner coordinates:

1. lexing
2. parsing
3. entrypoint preparation for non-shebang files
4. static type checking
5. evaluation

## Packages

### `internal/token`

Defines token kinds and source positions used throughout the frontend.

### `internal/lexer`

Turns source text into tokens.

Current lexer responsibilities include:

- identifiers and keywords
- integer literals
- string literals with simple escapes
- punctuation and operators
- whitespace skipping
- `//` single-line comments
- line/column tracking

### `internal/ast`

Defines the abstract syntax tree for statements and expressions, including functions, blocks, variables, infix expressions, and calls.

### `internal/parser`

Builds the AST from tokens.

- uses Pratt parsing for expressions
- parses statements like `var`, `return`, `if`, `while`, and `func`
- supports omitted function return types by defaulting them to `void`
- collects multiple syntax errors by synchronizing on `;` and `}`

### `internal/typesys`

Performs static checks before evaluation.

The checker validates:

- variable declarations and assignments
- function call arity and argument types
- operand compatibility for operators
- `if` and `while` condition types
- function return types

### `internal/object`

Defines runtime values and the lexical environment chain used by the evaluator.

### `internal/eval`

Executes the AST after type checking.

It implements:

- lexical scoping
- closures
- function calls
- builtins such as `print` and `len`
- control flow for `if`, `while`, and `return`

### `internal/run`

Connects all phases together and decides whether a source is:

- an entrypoint-based program
- a shebang script

For entrypoint programs it enforces the `main` signature and appends a synthetic `main()` call before checking and evaluation.

### `internal/repl`

Provides an interactive shell on top of the runner.

It buffers multi-line input while brace depth is open and feeds completed snippets to the runner in script mode.
