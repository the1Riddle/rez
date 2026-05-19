# rez programming language.

rez is a small, statically typed, C-like interpreted programming language focused on clarity and future extensibility.

## v1 goals

- Interpreter-first execution model
- C-like braces and semicolon syntax
- Static type checking before execution
- Core features: integers, booleans, strings, variables, blocks, `if`, `while`, functions, `return`, and builtin functions (`print`, `len`)
- Entrypoint mode: regular files run through `main` (`func main() {}` or `func main() void {}`)
- Script mode: files with a shebang (`#!`) run top-level statements directly

## Quick start

```bash
make test
make run
# or run a file
go run ./cmd/rez /path/to/file.rez
```

## Documentation

- `SPEC.md`: grammar and semantics reference
- `docs/README.md`: guide index
- `docs/language-guide.md`: user-facing language overview
- `docs/execution-model.md`: entrypoint mode, shebang scripts, CLI, and REPL behavior
- `docs/architecture.md`: implementation overview by package

## Project layout

- `/home/runner/work/rez/rez/cmd/rez`: CLI entrypoint
- `/home/runner/work/rez/rez/internal/token`: token definitions
- `/home/runner/work/rez/rez/internal/lexer`: source scanner
- `/home/runner/work/rez/rez/internal/ast`: AST nodes
- `/home/runner/work/rez/rez/internal/parser`: parser and syntax errors
- `/home/runner/work/rez/rez/internal/typesys`: static type checker
- `/home/runner/work/rez/rez/internal/object`: runtime values and environment
- `/home/runner/work/rez/rez/internal/eval`: evaluator
- `/home/runner/work/rez/rez/internal/repl`: interactive shell
- `/home/runner/work/rez/rez/internal/run`: pipeline orchestration
- `/home/runner/work/rez/rez/testdata`: sample programs

See `/home/runner/work/rez/rez/SPEC.md` for grammar and semantics.

> Oooh, and it is AI-powered, btw :D <br>
> Maybe try using it to see if really is.
