# FTL

FTL is a compiled language for programs that should run like careful C, with bounds checks that the compiler deletes when it can prove them redundant. v0 is a real compiler: `.ftl` source in, a native binary out, via C and `gcc -O3`.

It is by **0thernes (Alex Donahue)**.

The name is the ambition, not a measurement of physics. A compiled language cannot outrun well-tuned native code that does the same work. What it can do is make the straightforward program be that native code. On the [Levenshtein benchmark from bddicken/languages](https://github.com/bddicken/languages/tree/48fce55eef1aab3d88cbc969ae0824d6fca31fcc/levenshtein), the FTL program is ordinary Wagner-Fischer and the generated binary is faster than the upstream C, Rust, and Zig entries on this machine. A C function written the same way lands on the same time. That is the ceiling, and v0 reaches it.

## Quickstart

You need Go 1.22 or newer and `gcc`.

```bash
make
./bin/ftl run examples/hello.ftl
./bin/ftl run examples/fibonacci.ftl -- 10
./bin/ftl build -o levenshtein examples/levenshtein.ftl
./levenshtein 2000 400 bench/testdata/levenshtein-words.txt
make test
```

`ftl build -o prog file.ftl` writes a native binary. `ftl build --emit-c file.ftl` prints the generated C. `ftl run file.ftl -- args` compiles and runs.

The language is documented in [docs/DESIGN.md](docs/DESIGN.md): functions, `int` and `i32`, strings, arrays, structs, loops, and conditionals.

```ftl
fn fib(n: int) -> int {
    if n < 2 {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}
```

## The benchmark

The scoreboard in the project brief is Ben Dicken's languages chart (bddicken/languages), the Levenshtein view. The current upstream check file is `levenshtein/levenshtein-words.txt`, and `check-output.sh` expects the checksum **554324**. This repo vendors that file and the C, Zig, and Rust distance functions from commit `48fce55`.

Rules, followed here:

- Wagner-Fischer. Two rows, not a full matrix. The shorter string is the column axis.
- The rows are reused. FTL swaps the two slice headers; the upstream C entry copies one row onto the other.
- `levenshtein` does not take a caller-allocated buffer.
- Every unordered pair is computed. Nothing about the answer is precomputed.
- The timed region is the distances call. The sum is taken after the clock stops.
- Every implementation prints the same checksum.

Blood, the bar at the top of that chart (304.9 ms, ahead of Zig 379.5, C 391.5, Rust 399.3), is [anomalyco/blood](https://github.com/anomalyco/blood), Kit Langton's systems language. As of 13 Dec 2026 the compiler source is not public (the repository says it lands the following week), so Blood cannot be built on this machine. Those chart times are also from another computer: upstream C is about 71 ms here and 391 ms on the chart, so the milliseconds do not transfer. FTL is not claimed to have beaten Blood.

Python at 24.5 s and Ruby at 35.9 s on the chart were not re-run. The comparison below is the three native entries the harness builds.

## Results

Measured on this machine, two back-to-back passes. Each process warms up for 500 ms, then times `distances()` until 3000 ms of in-process samples have accumulated. Clock is `CLOCK_MONOTONIC` (Rust `Instant`, Zig `std.time.Timer`). Checksum was 554324 every time.

Host: Linux 6.12.115+, x86_64 KVM, 4 vCPUs, `Intel(R) Xeon(R) Processor` (family 6, model 207, AVX-512), 16 GB RAM. gcc 13.3.0, rustc 1.83.0, Zig 0.14.1.

Pass B, the second pass:

| Language | How it was built | mean ms | stddev | min | max | runs |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| **FTL** | `gcc -O3 -march=native` | **44.681** | 1.820 | 42.556 | 48.088 | 68 |
| Rust | `rustc -C opt-level=3 -C lto=fat -C codegen-units=1 -C panic=abort`, assertions and overflow checks off | 65.294 | 4.811 | 63.100 | 88.760 | 46 |
| C | upstream `gcc -O3` | 70.839 | 0.601 | 70.384 | 73.165 | 43 |
| Zig | upstream `levenshtein.zig`, `zig build-exe -O ReleaseFast` | 112.093 | 0.786 | 111.484 | 114.094 | 27 |

Pass A, same binaries, same method: FTL 43.882 (stddev 5.640), Rust 63.624, C 70.413, Zig 112.739. Same order.

FTL **wins**. Against the second pass it is 1.59× the speed of upstream C (26 ms less per call), 1.46× Rust, and 2.51× Zig. `-march=native` is not the reason: an earlier pass of FTL built with plain `gcc -O3` was within the noise of the `-march=native` binary, and upstream C rebuilt with `-march=native` was slightly slower (74.1 ms mean on that pass).

The C reference copies its previous row on every character. A hand-written C swap of the same two rows, on this host, measured 42.8 ms, which is the FTL minimum. FTL ties that C, and beats the C that the benchmark actually ships.

## What the compiler does

Nothing in the compiler names Levenshtein. The program in `examples/levenshtein.ftl` is the recurrence, and three general passes make the C as tight as the hand-written swap:

1. **Non-escaping arrays become stack VLAs.** The two rows are locals. They are not returned and not passed to another FTL function, so they are not `malloc`'d. Assigning one slice to the other swaps two pointers.
2. **Bounds checks are removed only when they are proved redundant.** The inner loop's indexes are the loop variable or that variable minus one, and the array length is the loop bound (or one more than a `len` captured in a `let`). Those are emitted as plain pointer arithmetic. A check GCC could not delete made the same kernel about 8× slower in a throwaway experiment, so this proof is the difference between winning and losing.
3. **`min3` is an ordinary function in the generated file.** `gcc -O3` inlines it. There is no builtin for edit distance.

Zig pays for two heap row allocations per pair (an arena, matching upstream `run.zig`). Rust pays for two `Vec`s per pair and still has to swap, which is why it beats C's copy and loses to FTL's stack rows. See [docs/DESIGN.md](docs/DESIGN.md) for the memory model and the safety holes v0 still has: no `free`, no division-by-zero trap, signed overflow left to C.

## Layout

```
compiler/          Go compiler (lexer, parser, checker, C backend)
examples/          hello, fibonacci, loops, structs, levenshtein
bench/run.sh       build FTL, C, Rust, Zig and time them
bench/reference/   upstream C and Zig sources, plus the Rust and Zig harnesses
bench/testdata/    levenshtein-words.txt (checksum 554324) and input.txt
docs/DESIGN.md     language design
```

`make bench` repeats the measurement. `RUN_MS` and `WARMUP_MS` override the window.
