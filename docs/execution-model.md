# Execution model

rez supports two ways to run code: entrypoint mode and script mode.

## CLI behavior

Run the interpreter with no file to enter the REPL:

```bash
go run ./cmd/rez
```

Run a file directly:

```bash
go run ./cmd/rez /path/to/file.rez
```

alternatively you can use make:

```bash
make build

# then

mv rez ~/.local/bin

# then

rez file.rez # or rez
```

## Entrypoint mode

Files without a shebang are treated as entrypoint-based programs.

Rules:

- the file may contain function declarations only
- exactly one `main` function must exist
- `main` must be one of:
  - `func main() {}`
  - `func main() void {}`

After parsing, rez invokes `main()` as the program entrypoint.

Example:

```rez
func greet(name string) void {
  print("hello", name);
}

func main() {
  greet("rez");
}
```

Invalid examples:

```rez
func main(x int) void {}
```

```rez
print("top level");
```

## Script mode

If the first line starts with `#!`, the file is treated as a script.

- the shebang line is ignored by rez
- top-level statements execute directly
- `main` is not required

Example:

```rez
#!/usr/bin/env rez
var i: int = 0;
while (i < 3) {
  print(i);
  i = i + 1;
}
```

## REPL behavior

When no file is provided, rez starts a REPL.

- prompt: `rez> `
- continuation prompt for unclosed braces: `... `
- `exit` or `quit` leaves the REPL
- entered code is submitted through the same lexer → parser → checker → evaluator pipeline in script mode

Because the REPL submits snippets directly, it behaves like script execution rather than file entrypoint mode.

## Pipeline

Both modes use the same main stages:

1. lex source into tokens
2. parse tokens into an AST
3. type-check the AST
4. evaluate the AST

If any stage fails, execution stops and an error is reported.
