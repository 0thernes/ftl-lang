# FTL v0

FTL ("faster than light") is a small compiled language. v0 exists to make one claim precisely: a straightforward program, compiled ahead of time with ordinary optimizations, can match careful C on the [bddicken/languages](https://github.com/bddicken/languages) Levenshtein benchmark and beat the C, Zig, and Rust entries as they are written upstream.

It does not beat the laws of physics. A compiled language cannot go faster than well-tuned native code that does the same work. FTL's compiler emits C and lets GCC do the instruction selection. When the FTL program expresses the same operations as a tight C program, the times match. The upstream C entry is not that tight, and that is the gap FTL closes.

## What v0 is

A single file in, a native binary out.

```
ftl build -o hello examples/hello.ftl
ftl run examples/fibonacci.ftl -- 10
```

The compiler is written in Go. It lexes, parses, type-checks, and emits C, then runs:

```
gcc -O3 -march=native -std=gnu11 -fno-plt -lm
```

There is no interpreter, no JIT, and no garbage collector.

## Syntax

Statements end with semicolons. Braces delimit blocks. `//` and `/* */` comments. Names are case-sensitive. `..` is an exclusive range, as in Go and Rust.

```
fn min3(a: i32, b: i32, c: i32) -> i32 {
    var m: i32 = a;
    if b < m { m = b; }
    if c < m { m = c; }
    return m;
}

fn main() {
    let argv: [str] = args();
    println(min3(3, 1, 2));
}
```

Declarations:

- `fn name(params) -> type { ... }` — omit `-> type` for a void function.
- `let name = expr;` and `let name: type = expr;` bind an immutable name.
- `var` is the same and may be reassigned.
- `struct Name { field: type; ... }` is a value type. `Name { field: expr, ... }` builds one. Fields are read and written with `.`.

Statements: `if` / `else` / `else if`, `while`, `for name in lo .. hi { }`, `return`, and expression statements (calls).

`main` takes no parameters. Command-line arguments come from `args()`, which includes the program name at index 0. `main` may return `int` as the process exit code, or nothing.

## Types

| Type | Meaning | C representation |
| --- | --- | --- |
| `int` | 64-bit signed integer | `int64_t` |
| `i32` | 32-bit signed integer | `int32_t` |
| `bool` | `true` or `false` | `bool` |
| `str` | immutable byte string, pointer plus length | `{ptr, len}` |
| `[T]` | mutable array, pointer plus length | `{ptr, len}` |
| struct | contiguous value | C struct, passed by value |

Integer literals are untyped until context gives them a type. `1` assigned to an `i32` is an `i32`. Mixing `int` and `i32` without `as` is an error, so the inner loop of a numeric kernel stays in one width.

`as` converts `int` to `i32` and back. It is tighter than `+`, so `xs[i] as int` parses as a cast of the element. Casts truncate the same way a C cast does.

`str` indexing yields the byte as an `i32` in `0..256`. Arrays and strings know their length; there is no null terminator in the language, though string literals are emitted as C string literals for convenience.

Operators: `+ - * / %`, comparisons, `&& || !`, and unary `-`. Arithmetic is whatever C does with signed integers: division truncates toward zero, and signed overflow is not trapped (in the C backend it is undefined). `/` and `%` by zero are not trapped in v0. `&&` and `||` short-circuit.

## Memory

`make([T], n)` creates an array of `n` elements.

- If the array is the initializer of a local and nothing retains it past the function (it is not returned, not passed to a user function, and not stored into another structure), the compiler allocates it as a stack VLA. The two Levenshtein rows are this case. They are pointer-plus-length values, so assigning one to the other swaps the headers and reuses the storage.
- Otherwise the array is `calloc`'d. v0 does not free. Heap arrays live until the process exits. That is enough for the benchmark, whose result buffer is a few kilobytes per call, and it is the same leak the upstream C harness has. A later version should grow an arena or an owner type. This is a real limitation, not a hidden optimization.

Stack arrays are zeroed with `memset`. Heap arrays are zeroed by `calloc`. Zeroing the rows is extra work the C entry does not do; it is noise next to the quadratic loop, and it keeps "read before write" from being silent garbage.

There is no garbage collector and no `unsafe` keyword. The fast path is the compiler proving a check is redundant, not the programmer turning checks off.

## Safety

Every index goes through a check unless the compiler proves it is in range. The proof, in v0, covers the shapes the benchmarks use:

- `for i in lo .. hi` gives `lo <= i < hi`.
- `i`, `i + k`, and `i - k` are in range when that interval sits inside `0 .. len`.
- `let n = len(a)` records that `n` is `a`'s length, as long as `a` is not assigned later.
- `make([T], m + 1)` records that the array's length is `m + 1`.
- A constant index such as `0` is safe when the length is at least 1, which `m + 1` is when `m` came from `len`.

Anything else calls `ftl_check`, which aborts with `index out of bounds`. Negative indexes fail the check because the comparison is unsigned.

`let` freezes the binding. `a[i] = x` is still allowed: the binding does not change, the element does. `p.x = ...` requires `p` to be `var`, because that updates the struct value.

This is not a finished safety story. v0 does not trap division by zero, does not track uninitialized stack slots beyond the blanket zero, and does not free heap memory. It also has no sum types, no references, and no concurrency.

## Why the Levenshtein program is fast

The benchmark requires the Wagner-Fischer recurrence: the distance at cell `(i, j)` is the minimum of a deletion, an insertion, and a substitution. The allowed shape is two rows of length `min(m, n) + 1`, the shorter string along the columns, and reuse of those rows. The distance function must not be handed a buffer allocated by the caller. Pairwise distances are all computed (each unordered pair once, which is what the current upstream C, Zig, and Rust entries do), and the checksum is the sum, taken outside the timed call.

`examples/levenshtein.ftl` is that algorithm and nothing else. The compiler helps in three general ways:

1. **Stack allocation of non-escaping arrays.** The rows do not escape, so they are VLAs, not heap traffic. The same rule applies to any local array, not just this benchmark.
2. **Bounds checks deleted where the proof above applies.** The inner loop indexes `prev[j]`, `prev[j - 1]`, `curr[j]`, `curr[j - 1]`, and the string bytes with the loop variable. All of those are in range by the rules above, so the generated C is plain pointer arithmetic. A missed proof would dominate the runtime: a check GCC cannot delete made a hand-written swap kernel about eight times slower on this machine.
3. **A C emission GCC can inline.** `min3` is a tiny static function in the same translation unit. `-O3` inlines it. `-march=native` is on by default because that is the right default for a native compiler; on this host it does not change the Levenshtein time (see the README table).

The upstream C entry copies one row onto the other every character. The FTL program swaps the two slice headers, which is the "reuse arrays" optimization the benchmark text asks for, and which the Zig and Rust entries also do. Swapping is expressed as ordinary assignment. The compiler does not recognize Levenshtein.

A C function written the same way, compiled with the same GCC, lands on the same time. That is the honest ceiling.

## Runtime

A small prelude, emitted into every binary, provides the operations a v0 program cannot yet express as library code:

| Call | Behavior |
| --- | --- |
| `len(x)` | length of a `str` or array, as `int` |
| `args()` | `[str]` of argv |
| `read_file(path)` | whole file as `str`; aborts if it cannot be opened |
| `split_lines(s)` | `[str]` views into `s`, split on `\n`, empty lines dropped |
| `parse_int(s)` | `strtoll` base 10 |
| `clock_ns()` | `CLOCK_MONOTONIC` nanoseconds |
| `keep(n)` | opaque use, so a warmup loop is not deleted |
| `print` / `println` | `int`, `i32`, `bool`, or `str` |
| `report(samples, n, checksum)` | mean, standard deviation, min, max, count, checksum, in the upstream CSV shape |

I/O errors abort. There is no `Result` yet.

## Out of scope for v0

Generics, closures, methods, enums, pointers, slices-of-slices as a common pattern, modules, a free operation, threads, and floating-point literals. Fibonacci and the loops benchmark are ordinary FTL; they are not special-cased either.
