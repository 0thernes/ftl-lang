# Changelog

## v1

Language surface that actually compiles and runs: every integer width (`i8` through `i64`, `u8` through `u64`, `int` as `i64`, `byte` as `u8`), `f32`/`f64`, char literals, bitwise operators, shifts, `rotl`/`rotr`/`popcount`/`clz`/`ctz`, bit slices, `vec4i32`, packed and aligned structs, bitfields, `const`, `defer`, `enum`/`match`, tuples, monomorphized generics (`fn::<T>`), methods, non-capturing function values, explicit `free` and raw allocation, a string-to-int map, threads and int channels, and C `extern` declarations.

Tooling: `ftl build/run` with `--debug`, `--release`, and `--backend=c|native`. `gcc` falls back to `cc`. The native backend writes a Linux x86-64 ELF itself.

Benchmarks: Fortran, Ada, and SBCL join C, Rust, and Zig. A hand-written assembly row kernel is on the scoreboard. Results include nanoseconds per DP cell.

## v0

First compiler. Wagner-Fischer Levenshtein faster than the upstream C, Rust, and Zig entries on this machine, by emitting C.
