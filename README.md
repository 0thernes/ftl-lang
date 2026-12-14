# FTL

FTL is what bits and binary should have been.

It is a compiled language by **0thernes (Alex Donahue)**. Widths, layout, and allocations are written down. Bounds checks stay until the compiler proves they cannot fire. Integer `+` `-` `*` wrap, on purpose. The default backend is C and `gcc -O3` (or `cc` when `gcc` is not on `PATH`). `ftl build --backend=native` writes a Linux x86-64 ELF with no C compiler in that path; it is not the default, because on the flagship benchmark the C backend is faster.

The name is the ambition, not a measurement of physics. A compiled language cannot outrun well-tuned native code that does the same work. What it can do is make the straightforward program be that native code. On the [Levenshtein benchmark from bddicken/languages](https://github.com/bddicken/languages/tree/48fce55eef1aab3d88cbc969ae0824d6fca31fcc/levenshtein), the FTL program is ordinary Wagner-Fischer and the generated binary is faster than the upstream C, Rust, and Zig entries on this machine. A C function written the same way lands on the same time. That is the ceiling, and v0 reaches it.

## Quickstart

You need Go 1.22 or newer and a C compiler (`gcc`, or `cc` / clang). On Windows, install MinGW-w64 so `gcc` is on `PATH`, then the same commands. `FTL_CC` overrides the compiler. `ftl build --debug` is `-O0 -g -ftrapv` and keeps every bounds check. `ftl build --backend=native` is Linux x86-64 only.

```bash
make
./bin/ftl run examples/hello.ftl
./bin/ftl run examples/fibonacci.ftl -- 10
./bin/ftl build -o levenshtein examples/levenshtein.ftl
./levenshtein 2000 400 bench/testdata/levenshtein-words.txt
make test
```

`ftl build -o prog file.ftl` writes a native binary. `ftl build --emit-c file.ftl` prints the generated C. `ftl run file.ftl -- args` compiles and runs.

The language is documented in [docs/DESIGN.md](docs/DESIGN.md). The execution bottom — one micro-op program, run by an interpreter, a JIT, or an ELF, plus the ALife L0 ledger and Philox kernel — is [docs/BOTTOM.md](docs/BOTTOM.md). Regions, narrow-only capabilities, and fsync checkpoints are [docs/MEMORY.md](docs/MEMORY.md). The speed notes, including what was not copied from Blood, are [docs/SPEED.md](docs/SPEED.md). The requirement audit is [docs/AUDIT_LANG.md](docs/AUDIT_LANG.md).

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

Blood, the bar at the top of that chart, is [anomalyco/blood](https://github.com/anomalyco/blood). Checked again on 14 Dec 2026: the GitHub releases list is empty, the repository has no compiler sources, and [blood-lang.org](https://blood-lang.org/) still says the compiler arrives later. The published binaries are `bgrep`, `bfd`, `bdu`, `bjq`, and `bawk`, not a compiler. There is nothing to put in this harness. The chart's 304.9 ms is from another machine (upstream C is ~70 ms here and 391 ms there). FTL is not claimed to have beaten Blood.

## Results

One pass, 200 ms warmup, then 1200 ms of in-process samples. Checksum **554324** every time. **44,919,840** DP cells per call. Nanoseconds per cell is `mean_ms * 1e6 / 44919840`.

Host: Linux 6.12.115+, x86_64 KVM, 4 vCPUs, `Intel(R) Xeon(R) Processor` (family 6, model 207, AVX-512), 16 GB RAM. gcc/gfortran/GNAT 13.3.0, rustc 1.83.0, Zig 0.14.1, SBCL 2.2.9.debian.

| Language | mean ms | ns/cell |
| --- | ---: | ---: |
| **FTL** (C backend) | **42.594** | **0.948** |
| Fortran `gfortran -O3` | 60.748 | 1.352 |
| Rust release / `u32` | 64.326 | 1.432 |
| C upstream `gcc -O3` | 70.470 | 1.569 |
| Hand-written assembly row | 102.244 | 2.276 |
| Zig ReleaseFast | 113.344 | 2.523 |
| Ada two-row `gnatmake -O3` | 137.221 | 3.055 |
| SBCL `(speed 3) (safety 0)` | 189.141 | 4.210 |

FTL still leads. The assembly row is the same recurrence scheduled by hand in GAS; GCC's loop is faster, so that asm is not a ceiling FTL missed. A scalar C swap measured on this host was 42.8 ms, the same band as FTL. Upstream Ada `code.adb` is the legacy full-matrix program and was not timed.

### Other kernels

`loops(10, 0)` does 1e8 inner iterations. `fib(35)` does 29,860,703 calls.

| Program | FTL C backend | FTL native ELF | hand-written C |
| --- | ---: | ---: | ---: |
| `fib(35)` | 14.1 ms, 0.47 ns/call | 64.3 ms, 2.15 ns/call | |
| `loops(10, 0)` | 314 ms, 3.14 ns/iter | 316 ms, 3.16 ns/iter | 188 ms, 1.88 ns/iter |

The native backend stays off by default. It loses on Fibonacci, ties its own C backend on this loops kernel, and does not yet run the Levenshtein file harness. [docs/ROADMAP.md](docs/ROADMAP.md) lists a future JIT and an FPGA/HLS backend. Neither is started.

## What the compiler does

Nothing in the compiler names Levenshtein. The program in `examples/levenshtein.ftl` is the recurrence, and three general passes make the C as tight as the hand-written swap:

1. **Non-escaping arrays become stack VLAs.** The two rows are locals. They are not returned and not passed to another FTL function, so they are not `malloc`'d. Assigning one slice to the other swaps two pointers.
2. **Bounds checks are removed only when they are proved redundant.** The inner loop's indexes are the loop variable or that variable minus one, and the array length is the loop bound (or one more than a `len` captured in a `let`). Those are emitted as plain pointer arithmetic. A check GCC could not delete made the same kernel about 8× slower in a throwaway experiment, so this proof is the difference between winning and losing.
3. **`min3` is an ordinary function in the generated file.** `gcc -O3` inlines it. There is no builtin for edit distance.

Zig pays for two heap row allocations per pair (an arena, matching upstream `run.zig`). Rust pays for two `Vec`s per pair and still has to swap, which is why it beats C's copy and loses to FTL's stack rows. Integer `+` `-` `*` wrap via unsigned arithmetic, so that overflow is defined. See [docs/DESIGN.md](docs/DESIGN.md), [docs/SPEC.md](docs/SPEC.md), and [docs/ROADMAP.md](docs/ROADMAP.md). Syntax highlighting lives in `editors/`.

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

## License

Source code is under the [PolyForm Noncommercial License 1.0.0](LICENSE). Noncommercial use only.

Required Notice: Copyright 2026 Alex Donahue (0thernes)

Documentation, including `docs/` and this README, is under [CC BY-NC 4.0](LICENSE-DOCS).

Third-party MIT notices stay in [THIRD_PARTY.md](THIRD_PARTY.md). Those notices are not a license to use FTL's own code under MIT.
