# alipp
![alipp](logo/alipp256.png)
#
alipp `(from alippe (алиппе) - translates from Kyrgyz as "alphabet")` is a new programming language that combines the power of JavaScript with the beauty of the Kyrgyz language. With its familiar syntax and rich features, alipp aims to make programming accessible to Kyrgyz-speaking developers.

## Features

- **JavaScript-like Syntax**: alipp adopts a syntax similar to JavaScript, making it easy for developers familiar with JavaScript to transition to alipp.
- **Kyrgyz Language Support**: alipp is designed to support the Kyrgyz language, allowing developers to write code using Kyrgyz keywords, variable names, strings, UTF-8 rune indexing, and comments (full UTF-8 support).
- **Rich Language & Standard Library**: Supports integers and floating-point numbers (`БҮТҮН_САН` / `БӨЛЧӨК_САН`), `үчүн` (`for`) and `кайтала` (`while`) loops with `токтот` (`break`) and `улант` (`continue`), compound assignments (`+=`, `-=`, `*=`, `/=`, `%=`), arrays, hashes, closures, and 28 built-in Kyrgyz functions.
- **Interpreter & JavaScript Transpiler**: Run `.alipp` programs directly with the built-in Go tree-walking interpreter or compile them to clean JavaScript for Node.js and browsers with Go/Node output parity.
- **Developer Tooling & Multi-line REPL**: Includes a multi-line interactive REPL with AST/token/JS inspection, an AST-based code formatter (`alipp fmt`), and an AST inspector (`alipp ast`).
- **Easy to Learn**: With its intuitive syntax and clear documentation, alipp is beginner-friendly, making it a great choice for aspiring Kyrgyz-speaking programmers.

## Installation & Build

### Prerequisites

- **Go 1.22+** (required to build and run `alipp`)
- **Node.js 22+** (optional, to execute compiled JavaScript output and verify parity)

### Build from Source

```bash
git clone https://github.com/asanoviskhak/alipp.git
cd alipp
go build -o alipp .
```

You can also run directly without building a binary using `go run .`.

## Usage

### CLI Overview

```bash
./alipp                              # Start the interactive multi-line REPL
./alipp <file.alipp>                 # Run an .alipp source file
./alipp run <file.alipp>             # Run an .alipp source file (explicit)
./alipp compile <file.alipp> [-o <out.js>]  # Transpile to JavaScript (stdout or file)
./alipp fmt <file.alipp> [-w]        # Format source code (stdout or in-place with -w)
./alipp ast <file.alipp>             # Parse and print the AST of a file
./alipp version                      # Print version (also -v, --version)
./alipp -h | --help | help           # Show CLI usage help
```

### Interactive Multi-line REPL

Start the interactive REPL by running `./alipp` (or `go run .`) with no arguments:

```bash
./alipp
```

At the `киргизүү>> ` prompt, you can evaluate alipp expressions and statements directly. When braces, brackets, or parentheses remain open across lines, the REPL automatically switches to the `...>> ` continuation prompt until the block is complete.

Built-in REPL commands:

| Command | Description |
| --- | --- |
| `чыгуу` | Exit the REPL |
| `:жардам` | Show REPL help and available commands |
| `:токен <код>` | Lex and print tokens for `<код>` |
| `:js <код>` | Compile `<код>` and print the generated JavaScript |
| `:аст <код>` | Parse `<код>` and print its AST representation |
| `:тазала` | Reset the current REPL environment (clear all bound variables and functions) |

Example session:

```text
киргизүү>> сакта пи = 3.14159;
киргизүү>> функ квадрат(x) {
...>>     кайтар x * x;
...>> }
киргизүү>> көрсөтүү("Аянт:", сап(тегеректе(пи * квадрат(5))));
Аянт: 79
киргизүү>> :js көрсөтүү("Салам, Дүйнө!");
console.log("Салам, Дүйнө!");
киргизүү>> :аст сакта x = 1 + 2;
киргизүү>> :тазала
киргизүү>> чыгуу
```

### Running `.alipp` Files

Execute an `.alipp` source file with either form:

```bash
./alipp examples/hello.alipp
# or explicitly:
./alipp run examples/hello.alipp
```

### Compiling / Transpiling to JavaScript

Transpile an `.alipp` file to JavaScript on stdout:

```bash
./alipp compile examples/hello.alipp
```

Write the compiled JavaScript to a file with `-o`:

```bash
./alipp compile examples/hello.alipp -o out.js
node out.js
```

Or pipe directly to Node.js:

```bash
./alipp compile examples/hello.alipp | node
```

### Formatting Code (`alipp fmt`)

Format an `.alipp` file and print the formatted code to stdout:

```bash
./alipp fmt examples/for_loops_and_control.alipp
```

Format a file in place using `-w`:

```bash
./alipp fmt -w path/to/file.alipp
```

> **Note:** `alipp fmt` is AST-based and normalizes syntax from the parsed syntax tree; it does **not** preserve comments.

### Inspecting the AST (`alipp ast`)

Parse an `.alipp` file and print its Abstract Syntax Tree:

```bash
./alipp ast examples/hello.alipp
```

### Checking Version

```bash
./alipp version
./alipp -v
./alipp --version
```

## Example

Here's a simple "Hello, World!" program written in alipp:

```alipp
көрсөтүү("Салам, Дүйнө!");
```

When compiled to JavaScript, it becomes:

```javascript
console.log("Салам, Дүйнө!");
```

## Language Reference

### Keywords

| Kyrgyz Keyword | Equivalent | Description |
| --- | --- | --- |
| `сакта` | `let` | Declare a variable binding |
| `функ` / `функция` | `function` | Define a named or anonymous function |
| `эгер` | `if` | Conditional expression / branch |
| `же` | `else` | Alternative branch (`же эгер` for `else if`) |
| `кайтар` | `return` | Return a value from a function |
| `кайтала` | `while` | Loop while a condition is truthy |
| `үчүн` | `for` | C-style loop (`үчүн (сакта i = 0; i < 10; i += 1) { ... }`) |
| `токтот` | `break` | Exit the innermost enclosing loop immediately |
| `улант` | `continue` | Skip to the next iteration of the innermost enclosing loop |
| `туура` | `true` | Boolean true literal |
| `ката` | `false` | Boolean false literal |
| `бош` | `null` | Null literal |

### Operators & Syntax

| Category | Syntax |
| --- | --- |
| Assignment | `=` (variables, array elements `arr[i] = x`, hash keys `obj["k"] = x`) |
| Compound Assignment | `+=`, `-=`, `*=`, `/=`, `%=` |
| Arithmetic | `+`, `-`, `*`, `/`, `%` (integer `/` truncates toward zero; float `/` performs floating-point division) |
| Comparison | `==`, `!=`, `<`, `>`, `<=`, `>=` |
| Logical | `!`, `&&`, `||` |
| Literals & Structures | Integers (`42`), floats (`3.14159`), strings (`"..."` with `\n`, `\t`, `\r`, `\"`, `\\`), booleans, `бош`, arrays (`[...]`), hashes (`{"ачкыч": маани}`) |
| Indexing | Array indexing (`arr[i]`), hash lookup (`obj["ачкыч"]`), and UTF-8 rune string indexing (`"Бишкек"[0]` → `"Б"`, `"өңү"[1]` → `"ң"`) |
| Comments | `// single-line comment` and `/* multi-line comment */` |

### Built-in Functions (28)

#### I/O & Conversions (6)

| Function | Description |
| --- | --- |
| `көрсөтүү(...)` | Prints one or more values separated by spaces to stdout (transpiles to `console.log(...)`) |
| `түрү(x)` | Returns the Kyrgyz type name: `БҮТҮН_САН`, `БӨЛЧӨК_САН`, `ЛОГИКАЛЫК`, `САП`, `БОШ`, `ФУНКЦИЯ`, `ТИЗМЕ`, `СӨЗДҮК` |
| `сап(x)` | Converts any value to its Kyrgyz string representation (`бош`, `туура`, `ката`, `[a, b]`, etc.) |
| `сан(x)` | Converts a number (truncating floats toward zero), boolean, or numeric string to an integer (`БҮТҮН_САН`) |
| `бөлчөк(x)` | Converts a number, boolean, or numeric string to a floating-point number (`БӨЛЧӨК_САН`) |
| `логика(x)` | Converts any value to a boolean (`ката` and `бош` are `ката`; all other values are `туура`) |

#### Strings (7)

| Function | Description |
| --- | --- |
| `бөл(сап, бөлгүч)` | Splits `сап` by `бөлгүч` into an array of strings (`""` splits into individual UTF-8 characters) |
| `бириктир(тизме, бөлгүч)` | Joins elements of `тизме` into a single string separated by `бөлгүч` |
| `камтыйт(x, издөө)` | Checks whether substring or element `издөө` exists in string or array `x` |
| `алмаштыр(сап, эски, жаңы)` | Replaces all occurrences of `эски` in `сап` with `жаңы` |
| `чоң(сап)` | Returns `сап` converted to Unicode uppercase |
| `кичине(сап)` | Returns `сап` converted to Unicode lowercase |
| `тазала(сап)` | Strips leading and trailing whitespace from `сап` |

#### Collections (9)

| Function | Description |
| --- | --- |
| `узундук(x)` | Returns length (UTF-8 rune count for strings; element/entry count for arrays and hashes) |
| `биринчи(тизме)` | Returns the first element of an array, or `бош` if empty |
| `акыркы(тизме)` | Returns the last element of an array, or `бош` if empty |
| `калган(тизме)` | Returns a new array containing all elements except the first, or `бош` if empty |
| `кош(тизме, элемент)` | Returns a new array with `элемент` appended (does not mutate `тизме`) |
| `кес(x, башы[, аягы])` | Slices a UTF-8 string or array from index `башы` up to `аягы` (or end if omitted) |
| `ачкычтар(сөздүк)` | Returns a sorted array of all keys in `сөздүк` |
| `маанилер(сөздүк)` | Returns an array of all values in `сөздүк`, ordered by sorted keys |
| `диапазон(n \| башы, аягы[, кадам])` | Generates an array of integers from `0` to `n-1`, or from `башы` to `аягы` with optional step `кадам` |

#### Math (6)

| Function | Description |
| --- | --- |
| `модуль(x)` | Returns the absolute value of `x` |
| `минимум(a, b)` | Returns the smaller of the given numbers |
| `максимум(a, b)` | Returns the larger of the given numbers |
| `даража(a, b)` | Raises `a` to the power `b` (returns `БӨЛЧӨК_САН`) |
| `тамыр(x)` | Returns the square root of non-negative number `x` (returns `БӨЛЧӨК_САН`) |
| `тегеректе(x)` | Rounds `x` to the nearest integer (half away from zero) |

## Examples

Runnable example programs are located in the [`examples/`](examples/) directory:

- [`examples/hello.alipp`](examples/hello.alipp) — Hello World, variable binding, and string concatenation
- [`examples/fibonacci.alipp`](examples/fibonacci.alipp) — Recursive Fibonacci function with a `кайтала` (`while`) loop
- [`examples/arrays_and_hashes.alipp`](examples/arrays_and_hashes.alipp) — Arrays, built-in helpers (`узундук`, `биринчи`, `акыркы`, `калган`, `кош`, `түрү`, `сап`), and hash lookup/update
- [`examples/loops_and_closures.alipp`](examples/loops_and_closures.alipp) — Loop accumulator, higher-order closures, and `эгер` / `же эгер` / `же` in expression position
- [`examples/math_and_floats.alipp`](examples/math_and_floats.alipp) — Floating-point numbers, circle geometry, integer vs. float division, math builtins (`модуль`, `минимум`, `максимум`, `даража`, `тамыр`, `тегеректе`), and numeric conversions (`сан`, `бөлчөк`)
- [`examples/strings_and_stdlib.alipp`](examples/strings_and_stdlib.alipp) — UTF-8 Kyrgyz string indexing, string builtins (`тазала`, `чоң`, `кичине`, `бөл`, `бириктир`, `камтыйт`, `алмаштыр`), slicing (`кес`), hash helpers (`ачкычтар`, `маанилер`), `диапазон`, and `логика`
- [`examples/for_loops_and_control.alipp`](examples/for_loops_and_control.alipp) — `үчүн` (`for`) loops with `+=`/`*=`, `улант` (`continue`), `токтот` (`break`), prime number finder (`2..30`), and Kyrgyz FizzBuzz (`1..15`)

Run any example with:

```bash
./alipp run examples/for_loops_and_control.alipp
./alipp compile examples/for_loops_and_control.alipp | node
```

## Running Tests

Run static analysis and the full Go test suite with the race detector enabled:

```bash
go vet ./...
go test -race -count=1 ./...
```

Verify byte-for-byte parity between the Go interpreter and compiled Node.js output across all examples:

```bash
go build -o alipp .
for f in examples/*.alipp; do
  diff -u <(./alipp run "$f") <(./alipp compile "$f" | node)
done
```

## Contributing

We welcome contributions from the Kyrgyz programming community. If you have any ideas, bug reports, or feature requests, please open an issue on our [GitHub repository](https://github.com/asanoviskhak/alipp).

## License

alipp is released under the [MIT License](https://opensource.org/licenses/MIT).
