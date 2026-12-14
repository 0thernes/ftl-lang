# Roadmap

Not implemented. Do not treat these as features of the compiler you have.

- **Optional JIT.** The integer subset now has one: `ftl run --backend=jit` maps the uop x86 image and calls it. It is not a tracing JIT of the C backend, and it is not the Levenshtein path. See docs/BOTTOM.md.
- **FPGA / HLS backend.** Emit Verilog or a bitstream. Not started. `ftl` does not claim a hardware synthesis flow.
- **Capturing closures, trait bounds, and a module system beyond textual understanding.** Methods, non-capturing function values, and monomorphized functions are in. Traits and closures that close over locals are not.
- **Native backend completion.** The Linux x86-64 ELF writer runs Fibonacci and the loops kernel. It does not yet run the full Levenshtein harness (`args`, file IO, and the full DP still fault or are unsupported). macOS Mach-O and Windows PE are not emitted. The C backend remains the default because it is faster on Fibonacci and on Levenshtein.
- **Windows and macOS CI** is the build-and-hello path. The language scoreboard is measured on the Linux machine in the README, not in CI.
- **Native ELF** runs integer programs and exits with `main`'s value. `split_lines`, `parse_int`, and `report` abort with a message. Regions, capabilities, and checkpoints are the C backend. macOS Mach-O is not emitted.
