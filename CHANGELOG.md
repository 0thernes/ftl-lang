# Changelog

## Unreleased

`dot_i8` uses AVX2 when the CPU has it, and scalar code otherwise. `dot_i8_isa(..., 3)` is the optional AVX-512 widening dot. `dot_i8_threads` splits a large vector across threads. Unicode letters and the operator glyphs in `docs/SPEED.md` lex as names and as the ASCII operators. The native ELF runs `split_lines`, `parse_int`, and `report`; the Levenshtein harness checksums 554324 there. `trit` saturates to {-1,0,1}. `posit16` is Posit&lt;16,1&gt;. `q16` is saturating Q16.16. `genome("01")`, `mutate`, and `crossover` are closed bit strings. `philox` is the substrate's keyed stream. `entropy` appends each draw to `ftl-entropy.journal`. `@energy(n)` charges a budget; `energy_limit` cannot rise above an open capability ceiling. `@swap` functions are called through an atomic pointer; `swap` rejects a body with a higher energy cost. `substrate(verb, a0, a1, a2, a3)` links `libfsa.a` and calls `fsa_apply_op`. `examples/milestones.ftl` runs M001–M015 and prints the same 200-tick world hash as the substrate. `@energy` moves ATP to heat on the FP64 ledger; `energy_scalar` does not compile. `alife.Draw` uses the same Philox address as `fsa_philox_u32`. `dot_i8_isa(..., 4)` is AVX-VNNI `vpdpbusd`; `..., 5` is the Ozaki residue dot. `ftl bench msi` and `bench/msi.ps1` write ns and ps. The native ELF Levenshtein mean on this VM is 296.093 ms after the encoder fixes (was about 411 ms). See `docs/AUDIT_LANG.md`. `--backend=pe` emits a Windows PE that exits with `main`'s value. The C-backend Levenshtein cell stayed at 0.944 ns (42.399 ms) after this batch. See `docs/SPEED.md`.

Regions are bump arenas. `region bounded(n)` aborts with a message when the byte cap is exceeded, and `free` of that memory is a compile error. `free` of a heap array is once. A capability ceiling can be opened and narrowed, not widened. `checkpoint` writes a temp file, fsyncs it, renames it, and fsyncs the directory on POSIX. `tests/parity/PARITY.tsv` locks `2+3*4` and `fib(10)` across the C backend, the interpreter, the Linux JIT, and the Linux ELF. An equality graph and an Ozaki-style multi-modulus dot live beside the compiler and are not on the Levenshtein path. Designs are from tsotchke/eshkol at `aae4153`; no source was copied. See `THIRD_PARTY.md` and `docs/MEMORY.md`.

## v1

Language surface that actually compiles and runs: every integer width (`i8` through `i64`, `u8` through `u64`, `int` as `i64`, `byte` as `u8`), `f32`/`f64`, char literals, bitwise operators, shifts, `rotl`/`rotr`/`popcount`/`clz`/`ctz`, bit slices, `vec4i32`, packed and aligned structs, bitfields, `const`, `defer`, `enum`/`match`, tuples, monomorphized generics (`fn::<T>`), methods, non-capturing function values, explicit `free` and raw allocation, a string-to-int map, threads and int channels, and C `extern` declarations.

Tooling: `ftl build/run` with `--debug`, `--release`, and `--backend=c|native`. `gcc` falls back to `cc`. The native backend writes a Linux x86-64 ELF itself.

The integer subset also lowers to one micro-op program (`--backend=interp`, `--backend=jit`, `--backend=uop`). `compiler/internal/alife` is the v3 L0 kernel: Philox4x32-10, the 11-pool Kahan–Neumaier ledger, the five-gear clock, a fixed arena, and the `Q ≤ 10` cap. See `docs/BOTTOM.md`. Capturing closures copy locals into a heap environment. Traits are `trait` / `impl` plus a generic bound `T: Trait`.

Benchmarks: Fortran, Ada, and SBCL join C, Rust, and Zig. A hand-written assembly row kernel is on the scoreboard. Results include nanoseconds per DP cell.

## v0

First compiler. Wagner-Fischer Levenshtein faster than the upstream C, Rust, and Zig entries on this machine, by emitting C.
