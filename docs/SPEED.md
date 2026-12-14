# Speed

Measured on this VM: Linux x86-64, 4 cores, reported 2400 MHz, so one clock is about **417 ps**. AVX2, AVX-VNNI, and AVX-512 are present here. The owner's Core Ultra 9 275HX has AVX2 and AVX-VNNI, **no AVX-512**, and 24 threads. Nothing below was timed on that CPU. A 24-thread run on these 4 cores is oversubscription, not a 275HX result.

Picoseconds per operation below are **amortized throughput** of a loop. A single dependent operation is not faster than one clock.

## Levenshtein, single thread

Same program, `examples/levenshtein.ftl`, C backend, `gcc -O3 -march=native`. 44,919,840 DP cells per call. Checksum 554324. 200 ms warmup, 1200 ms run. This is the headline. It is not the SIMD dot and not the native ELF.

| When | mean ms | ns/cell | ps/cell |
| --- | ---: | ---: | ---: |
| Before this batch | 42.478 | 0.946 | 946 |
| After this batch | 42.399 | 0.944 | 944 |

0.948 ns/cell is 42.584 ms. The after number is under that. The hot function was not rewritten; the difference is run-to-run noise.

Same window, same words file:

| Language | mean ms | ns/cell | ps/cell |
| --- | ---: | ---: | ---: |
| FTL C backend | 42.399 | 0.944 | 944 |
| Rust `-C opt-level=3 -C lto=fat` | 63.214 | 1.408 | 1408 |
| C `gcc -O3 -march=native` | 70.687 | 1.574 | 1574 |

The native ELF runs the full harness and prints checksum 554324. One call used to be about 411 ms. After inlining `min3`, constant folding of `+`, 4-byte `i32` lanes, and pinning two loop indexes, an 800 ms window was mean 296.093 ms (6.591 ns/cell). A later 800 ms window, after the callee-saved register prologue, was mean **290.052 ms**, 3 runs, checksum 554324: **6.457 ns/cell, 6457 ps/cell**. Pinning the slice bases in registers was tried and reverted in the same session: the checksum became 103578. gcc on the same program is about 42.4 ms (0.944 ns/cell). The encoder still reloads array bases from the stack. That number is not the headline.

## int8 dot

`dot_i8` is the AVX2 kernel when the CPU has AVX2, otherwise scalar. `dot_i8_isa(..., 3)` is the optional AVX-512 widening dot, used only when AVX-512F and AVX-512BW are both present. It is not the default, because the 275HX does not have AVX-512. Signed `vpdpbssd` is not in this GCC's AVX-512 VNNI header, so the 512-bit path widens to int16 and `madd`s. On this host that was the same speed as AVX2.

1,048,576 int8 products, function-pointer loop so the compiler cannot hoist the call. One thread:

| Kernel | ns/MAC | ps/MAC |
| --- | ---: | ---: |
| Scalar | 0.252 | 252 |
| AVX2 | 0.080 | 80 |

252 ps is already under the 417 ps clock because independent MACs overlap. 80 ps is several MACs per cycle. Neither number is the latency of one dependent multiply.

8,388,608 elements, threads created once, each worker repeats the dot (a compiler barrier keeps the loop):

| Threads | ns/MAC | ps/MAC | Note |
| --- | ---: | ---: | --- |
| 1 AVX2 | 0.088 | 88 | |
| 2 AVX2 | 0.047 | 47 | |
| 4 AVX2 | 0.023 | 23 | all cores on this VM |
| 24 AVX2 | 0.035 | 35 | slower; 24 threads on 4 cores |

`dot_i8_threads` creates threads on every call. Use it for a large vector. The table above does not include create/join.

## Blood and the essay

[anomalyco/blood](https://github.com/anomalyco/blood) is MIT. Checked again while writing this: the repository is `LICENSE`, `README.md`, `SECURITY.md`, and `.github`. There is no compiler source and no Levenshtein program to build. No Blood code was copied. A head-to-head against Blood is not possible until the compiler is published. The C and Rust rows above are the comparison that can be reproduced with `bench/run.sh`.

Armin Ronacher's essay [A Language For Nobody](https://lucumr.pocoo.org/2026/12/13/a-language-for-nobody/) (13 Dec 2026) is about agents, Rust compile time, and Blood as a language built for that. It does not publish a code-generation recipe.

| Idea | Adopted | Effect |
| --- | --- | --- |
| Blood's incremental, definition-addressed compiler | No. The compiler source is not in the repo. | None on ns/cell. FTL's frontend is already smaller than the `gcc -O3` it waits on. |
| Remove bounds checks the compiler can prove | Already in the Levenshtein loop. | The headline number. A throwaway build that kept the checks was about 8× slower. |
| Static calls, no GC | Already how FTL works. | Not a new change. |
| Hillclimb against a known checksum | Yes, as a gate. | Native harness and the C binary both print 554324. |
| SIMD on the edit-distance cell | No. The inner step depends on the previous cell. | Would not be the same Wagner-Fischer loop. |
| SIMD int8 dot, AVX2 default | Yes. | 252 ps → 80 ps per MAC, one thread, amortized. |
| Threads for that dot | Yes, for large vectors. | 88 ps → 23 ps per MAC on 4 cores. 24 threads on this VM was slower. |
| Agent-oriented syntax from the essay | No. | None. |

## Unicode

Identifiers may use letters and other non-ASCII codepoints. These glyphs are the ASCII operators: `× ⋅ ∙ ＋` (`* +`), `÷ −` (`/ -`), `≤ ≥ ≠ ≡` (`<= >= != ==`), `→` (`->`), `∧ ∨ ¬` (`&& || !`), `« »` (`<< >>`), `…` (`..`). The formatter prints the ASCII spelling.
