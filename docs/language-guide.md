# Language guide

rez v1 is a small interpreted language with C-like syntax and static typing.

## Types

rez currently supports four types:

- `int`
- `bool`
- `string`
- `void`

Variables always declare their type explicitly:

```rez
var count: int = 3;
var ok: bool = true;
var name: string = "rez";
```

## Statements

### Variable declaration

```rez
var total: int = 0;
```

### Assignment

```rez
total = total + 1;
```

### Blocks

Blocks use braces and create lexical scope.

```rez
{
  var inner: int = 1;
}
```

### Conditionals

Conditions must be `bool`.

```rez
if (total > 0) {
  print("positive");
} else {
  print("zero");
}
```

### While loops

```rez
while (total < 10) {
  total = total + 1;
}
```

### Functions

Functions may declare an explicit return type or omit it, which defaults to `void`.

```rez
func add(a int, b int) int {
  return a + b;
}

func logSum(a int, b int) {
  print(add(a, b));
}
```

Parameter names can share a type declaration:

```rez
func add(a, b int) int {
  return a + b;
}
```

### Return statements

```rez
func meaning() int {
  return 42;
}

func done() void {
  return;
}
```

## Expressions and operators

Supported operators:

- arithmetic: `+`, `-`, `*`, `/`, `%`
- comparison: `<`, `<=`, `>`, `>=`, `==`, `!=`
- boolean: `&&`, `||`, `!`

Rules worth knowing:

- arithmetic operators work on `int`
- `+` also supports `string + string`
- `==` and `!=` require matching operand types
- `&&` and `||` require `bool`

## Builtins

### `print(...)`

Prints arguments separated by spaces and ends with a newline.

```rez
print("sum:", 3);
```

### `len(string)`

Returns the length of a string.

```rez
var n: int = len("hello");
```

## Comments

Single-line comments start with `//`.

```rez
// this is a comment
var x: int = 1;
```

## Example program

```rez
func fib(n int) int {
  if (n <= 1) {
    return n;
  }
  return fib(n - 1) + fib(n - 2);
}

func main() {
  print(fib(8));
}
```
