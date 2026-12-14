# The bottom

FTL has three ways to run the same integer program, and one numeric kernel under all of them. CPU microcode is not one of the ways. Vendor microcode is signed firmware. This tree does not write it, and it does not implement Rowhammer, ROP, or the other silicon attacks catalogued in the Atlas of Reality Glitches. Those are descriptions of machines misbehaving, not a compiler backend.

## One micro-op program

`compiler/internal/uop` lowers a checked integer subset (calls, branches, arithmetic, `println` on the interpreter) to a virtual-register program.

| Path | What it is | Command |
| --- | --- | --- |
| Interpreter | The in-between. No machine code. | `ftl run --backend=interp file.ftl` |
| JIT | The same x86-64 bytes copied into a fresh page and called. Linux amd64. | `ftl run --backend=jit file.ftl` |
| AOT ELF | Those bytes wrapped in a Linux ELF, no C compiler and no assembler. | `ftl build --backend=uop -o prog file.ftl` |
| C AOT | GCC. Still the default, and still the Levenshtein path. | `ftl build file.ftl` |

`fib(10)` returns 55 on the interpreter, the JIT, and the ELF (the ELF exits with status 55). The three paths share the lowering. A change to the micro-ops shows up in all three.

The older `--backend=native` walker is a separate encoder. The uop path is the one the tests lock.

## The ALife L0 kernel

The v3 clean-slate spec's first executable contracts are not a tracing JIT. They are a fixed arena, a pure keyed RNG, and a closed enthalpy ledger (`M001`, `M002`, `M004`, `M005`, `M007`). `compiler/internal/alife` is that kernel:

- Philox4x32-10, checked against the Random123 zero vector `6627e8d5 e169c58d bc57ac4c 9b00dbd8`. Draws are a function of `(ver, seed, domain, entity, organ, tick, purpose, idx)`. `WORLD_EXOG` and `ENTITY_INT` do not share a stream.
- Eleven FP64 pools with Kahan–Neumaier summation. A `-2e-11` damping step is rejected. Heat does not flow backward.
- Five gears at 0.5 ms, 5 ms, 50 ms, 1 s, and 60 s, as integer multiples of the base tick.
- A struct-of-arrays arena whose tick records zero allocations across 10,000 steps after warmup.
- A qubit cap: `Q` outside `0..10` is rejected. `Q=10` is 2048 float64 values, 16 KiB.

This is not the 825-check creature. It is the bottom those checks stand on. Stages past the ledger, the soft body, and the brain are not in this tree.
