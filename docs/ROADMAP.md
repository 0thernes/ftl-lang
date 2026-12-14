# Roadmap

Not implemented. Do not treat these as features of the compiler you have.

- **Optional JIT.** A second execution mode that compiles a hot function at run time. The ahead-of-time C backend and the Linux ELF backend stay the ones that exist today.
- **FPGA / HLS backend.** Emit Verilog or HLS C for a hot integer kernel. No backend, no schedule, no bitstream path is in this tree.
- **Capturing closures, trait bounds, and a module system beyond textual understanding.** Methods, non-capturing function values, and monomorphized functions are in. Traits and closures that close over locals are not.
- **Native backend completion.** The Linux x86-64 ELF writer runs Fibonacci and the loops kernel. It does not yet run the full Levenshtein harness (`args`, file IO, and the full DP still fault or are unsupported). macOS Mach-O and Windows PE are not emitted. The C backend remains the default because it is faster on Fibonacci and on Levenshtein.
- **Windows and macOS CI** is the build-and-hello path. The language scoreboard is measured on the Linux machine in the README, not in CI.
