# Roadmap

Each bullet says what is still missing. A sentence that describes current behavior is there so the gap is specific.

- **Optional JIT.** The integer subset now has one: `ftl run --backend=jit` maps the uop x86 image and calls it. It is not a tracing JIT of the C backend, and it is not the Levenshtein path. See docs/BOTTOM.md.
- **FPGA / HLS backend.** Emit Verilog or a bitstream. Not started. `ftl` does not claim a hardware synthesis flow.
- **Capturing closures, trait bounds, and a module system beyond textual understanding.** Methods, non-capturing function values, and monomorphized functions are in. Traits and closures that close over locals are not.
- **Native ELF** runs the Levenshtein harness (`split_lines`, `parse_int`, `report`) and exits with `main`'s value. One call was about 411 ms on the measurement VM, against about 42 ms for the C backend, so the C backend stays the default. `--backend=pe` writes a Windows PE for an integer `main` and calls `ExitProcess`. That PE image still contains the Linux syscall runtime, so it is not a Windows harness. The Windows path that runs files is the C backend with MinGW. macOS Mach-O is not emitted. AVX-512 is optional (`dot_i8_isa`); `dot_i8` stays on AVX2.
- **Windows and macOS CI** is the build-and-hello path. The language scoreboard is measured on the Linux machine in the README, not in CI.
