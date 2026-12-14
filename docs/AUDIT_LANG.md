# FTL language audit

Date of this audit: 14 Dec 2026, America/Los_Angeles. Repository: `0thernes/ftl-lang`. This file is the language audit. It names requirement ids. It does not reproduce private source documents.

## What was read

Private notes under `/cursor/stores/bot/ftl-notes/`, in full for this pass:

- `PROMPT_LOG.md`: 126 prompts, P001 through P126. Source of truth for what was asked. Texts are not copied here.
- `OPERATORS.md` (1,457 lines) and `OPERATORS.csv` (929 rows, 15 columns).
- `CORE_VERBS.csv`: 48 verbs, C00 through C47.
- `COVERAGE.md`: an earlier coverage note against main `d16ffc6`. It is not this audit. Several of its "in progress" rows are updated below from the tree this commit builds.
- `TSOTCHKE_HARVEST.md` and `tsotchke_inventory.csv` (28 repos).
- `files/alife-clean-slate-build-framework-v3_1fb5b7c2.md` (1,613 lines, P1–P10 through the Omega extension).
- `files/clean-slate-creature-blueprint-checklist-v3_d56f4cd2.md` (1,199 lines, the same checks as sign-off sheets).
- `files/alife-framework-spec-v3_e80e7a68.json`: 10 principles, 825 checks, 100 milestones, 9 stages, 13 gates, 11 pools, 1,000 cube cells.
- `files/alife-framework-spec-v3_f9c6fbbd.xml`: the same package. Check ids match the JSON (RPT-1 through HW24). Rows are not duplicated below.
- `files/alife-hybrid-cube-10x10x10_16e7c075.csv`: 1,000 cells.
- `files/alife-errata-closure-register_8ecea42a.csv`: 160 rows. The CSV marks them closed inside the spec text. That is not a compiler test.
- `files/alife-clean-slate-v3-omega-master-workbook_aeb66306.xlsx`: 18 sheets, named in the workbook section. They are another rendering of the same spec.
- `files/Atlas of Reality Glitches - Google Gemini.pdf`: 28 pages, domains D1–D10, tiers T1–T5.
- `files/humunculus.pdf`: 26 pages. Requirement ids below are HUM-M0 through HUM-M8 and HUM-G1 through HUM-G4. The prose is not copied.
- `files/Fraser_Price_ALife_Reverse_Engineering_Report.pdf`: 8 pages. Requirement ids are FP-1 through FP-6. The prose is not copied.
- `files/levenshtein-blood-chart_5012e158.jpg`: Blood 304.9 ms, Zig 379.5 ms, C 391.5 ms, Rust 399.3 ms, then ObjC, Swift, Go, Deno, Node, Bun, PHP, Python, Ruby. That chart is another machine. It is not this VM's scoreboard.

`FTL_MASTER_PACKAGE`, `REQUIREMENTS.csv`, and `BRIEF_GAPS.md` were not in the notes directory when this audit was written. They are not omitted by choice. If they appear later, this file does not cover them.

## Status words

- **done-verified**: a test in this repository fails if the behavior changes, and the test was run for this commit.
- **partial**: some of the requirement is in the tree, or the only evidence is a document or a one-off measurement.
- **missing**: not in `ftl-lang`.

A measurement written in `docs/SPEED.md` is evidence. It is not a test. A claim with neither a test nor a measurement is listed in the unmeasured section.

## Counts

Before this gap-close commit the file had **12 done-verified**, **168 partial**, **3,283 missing** (3,463 rows). After the rows updated below: **18 done-verified**, **165 partial**, **3,280 missing**. The creature checks, operators, and cube cells are still almost all of the missing rows. `FTL_MASTER_PACKAGE`, `REQUIREMENTS.csv`, and `BRIEF_GAPS.md` were checked again and are still not in the notes directory.

## Language features

| Id | Requirement | Status | Evidence |
| --- | --- | --- | --- |
| L-LEX-HELLO | Hello-world compiles and prints | done-verified | `TestHello` |
| L-FIB | Integer recursion, fib(10)=55 | done-verified | `TestFib`; parity `fib.ftl` |
| L-LEV-C | Wagner-Fischer Levenshtein, checksum 554324, C backend, at or under 0.948 ns/cell | partial | `docs/SPEED.md`: one window, 42.399 ms, 0.944 ns/cell, 944 ps/cell, checksum 554324, 29 runs. Not a CI ceiling test. Hot function not rewritten. |
| L-LEV-NATIVE | Same harness on the Linux ELF, including split_lines, parse_int, report | done-verified | `TestNativeLevenshteinChecksum` requires field 6 = 554324. After inlining `min3`, folding `+` of a constant, 4-byte `i32` lanes, and pinning two loop indexes in r12/r13, one 800 ms window on this VM was mean 296.093 ms (3 runs, checksum 554324), 6.591 ns/cell, 6591 ps/cell. The earlier one-call figure was about 411 ms. gcc on the same program is about 42.4 ms. The remaining gap is stack traffic for every array base. |
| L-SCORE-CRZ | Head-to-head with C, Rust, Zig on this machine | partial | `docs/SPEED.md` this window: C 70.687 ms (1.574 ns/cell), Rust 63.214 ms (1.408 ns/cell). Zig is in the README scoreboard from an earlier run, not re-measured in this window. |
| L-BLOOD | Reproducible head-to-head against Blood | missing | Blood's repo has no compiler. Chart number 304.9 ms is another machine. No Blood source was copied. License of that repo is MIT; nothing was taken. |
| L-PS | Report every benchmark in ns and ps, and separate threads from one thread | partial | `docs/SPEED.md` does this for the Levenshtein cell and the int8 dot. Picoseconds there are amortized throughput. One dependent op is not claimed to beat one clock (about 417 ps on this 2400 MHz VM). |
| L-SIMD-AVX2 | int8 dot, AVX2 is the default kernel | done-verified | `TestDotI8`. `docs/SPEED.md`: 0.080 ns/MAC, 80 ps/MAC, 1,048,576 products, function pointer so the call is not hoisted. |
| L-SIMD-512 | AVX-512 optional, never the default | partial | `dot_i8_isa(..., 3)` exists. On this host it was not faster than AVX2. Signed `vpdpbssd` is not in this GCC's AVX-512 VNNI header; the path widens to int16. The 275HX has no AVX-512. Not timed on the 275HX. |
| L-THREADS | Multithread the dot; 24 threads is the owner's CPU, not a claim of speedup | partial | `docs/SPEED.md`: 1 thread 0.088 ns, 2 → 0.047, 4 → 0.023, 24 on 4 cores → 0.035 ns (slower). `dot_i8_threads` spawns threads per call. Not measured on the 275HX. |
| L-275HX | Target machine Core Ultra 9 275HX, AVX2 + AVX-VNNI, no AVX-512, 24 threads | partial | Documented in `docs/SPEED.md`. No binary from this audit was timed on that CPU. |
| L-5070 | RTX 5070 Ti 12 GB as a compute target | missing | No GPU backend in this repo. |
| L-UNICODE-ID | Unicode identifiers | done-verified | `TestUnicodeOps`. The lexer accepts non-ASCII identifier starts. |
| L-UNICODE-OP | Unicode operator glyphs with ASCII fallbacks | partial | A small glyph table maps to ASCII operators. Not a catalog of 100k glyphs, not fonts, not color. Formatter still prints ASCII. |
| L-TRIT | First-class trit, balanced ternary, saturating {-1,0,1} | done-verified | `TestLifeTypes`: 1*(-1) prints -1; 1+1 as trit prints 1. |
| L-TVEC | Packed ternary vectors, 5 trits per byte | missing | No `tvec` type. |
| L-POSIT | posit16, Posit<16,1> | partial | `TestLifeTypes` checks 1+1 prints 2. Division and some conversions round-trip through float64. Not a correctly rounded divider for every value. |
| L-Q16 | Q16.16 saturating fixed point | partial | Runtime exists. The 11-pool ledger is FP64, which is what principle P2 requires. Q16.16 is not that ledger. No dedicated Q16.16 numeric test beyond compilation of the runtime. |
| L-GENOME | genome bitstrings, every 0/1 pattern legal, mutate and crossover | done-verified | `TestLifeTypes` and `TestLifeExamples` (`examples/genome_mutate.ftl` prints 14). A non-0/1 character aborts. `mutate` flips the existing buffer in place and returns it; it is not a pure copy. |
| L-FORAGER | Tiny ternary forager example | done-verified | `examples/trit_forager.ftl`, `TestLifeExamples` expects `2`. |
| L-PHILOX-LANG | Deterministic Philox stream in the language | done-verified | `TestLifeTypes` and `TestPhiloxMatchesLanguageVector`: Go `Draw`, FTL `philox`, and `fsa_philox_u32(1,1,2,3,4,5,6)` all return 1580244677. |
| L-PHILOX-L0 | Philox4x32-10 known-answer test in the L0 package | done-verified | `TestPhiloxKat`: zero key and counter → 6627e8d5 e169c58d bc57ac4c 9b00dbd8. `TestPhiloxIsolation` checks organ and domain separation for `Draw` only. |
| L-ENTROPY | Opt-in journaled entropy, not the default RNG | done-verified | `entropy` calls `fsa_feral_draw` and `fsa_feral_save`. `TestEntropyJournal` loads that file with `fsa_feral_check`. RCT/APT live in `compiler/internal/health` and match the substrate cutoffs (`TestCutoffsMatchSubstrate`). |
| L-ENERGY | @energy budgets checked against a ledger | done-verified | `@energy(n)` calls `fsa_ledger_move` from ATP to heat. `TestLedgerNotScalar`: two charges from 5 leave ATP 3 and heat 2, `ledger_ok` is 1, and `energy_scalar` is a compile error. |
| L-SWAP | Hot swap that cannot widen a capability | partial | `TestSwapCannotWiden` rejects swapping in a function whose `@energy` is higher. Both sides must be `@swap`. It does not compare anything except that integer and the type signature. |
| L-SUBSTRATE | Call the substrate verb alphabet | done-verified | The C backend links `libfsa.a`. `substrate` calls `fsa_apply_op`. `TestMilestonesMatchSubstrate` runs M001–M015 from FTL (each prints 1) and the 200-tick world hash equals a C program that calls `fsa_world_hash`. |
| L-REGIONS | Bounded regions, free-once | partial | `docs/MEMORY.md` and the C runtime. Parity tests do not exercise a bounded region. Native ELF and the uop machine do not implement regions. |
| L-CAPS | Narrow-only capabilities | partial | C runtime `cap_open` / `cap_narrow` / `cap_spend`. Not on the native or uop backends. Not tied to `@energy` except the ceiling check. |
| L-CKPT | checkpoint with fsync | partial | POSIX directory fsync. Windows path is `_commit` on the file, not a directory fsync. No test injects a crash. |
| L-PARITY | Backend parity manifest | partial | `tests/parity/PARITY.tsv`: add=14 and fib(10)=55 on C, interp, Linux JIT, Linux ELF. Two programs. Life types are C-backend only. |
| L-EGRAPH | Equality-graph simplification on the codegen path | done-verified | `uop.Fold` runs on the micro-op block. `TestFoldShrinks`: heavy add/mul ops 4 → 0 on `(x+0)*1` and `x*0+7`, result 7. It is not on the Levenshtein C path; gcc already folds those. |
| L-OZAKI | Ozaki multi-modulus exact dot on the codegen path | done-verified | `dot_i8_isa(..., 5)` is the residue/CRT dot. `TestDotI8` checks it equals the scalar sum on 40 signed bytes, including the AVX-VNNI path (`isa` 4, `vpdpbusd` with a +128 bias). It is not the default and it is not the Levenshtein path. |
| L-PE | Windows PE native backend | partial | `TestPEHeader`: MZ, PE signature, ExitProcess, kernel32.dll. Not executed (no wine). The image still carries the Linux syscall runtime. Integer `main` only. File harness on Windows remains C + MinGW. |
| L-MACHO | macOS Mach-O | missing | Not emitted. |
| L-JIT | JIT and AOT for the integer subset | partial | `--backend=jit` and `--backend=interp` and `--backend=uop` exist. `TestELFFib` skips off Linux. Not single-digit nanoseconds on Levenshtein. Not the Levenshtein path. |
| L-FPGA | FPGA / sub-nanosecond hardware backend | missing | `docs/ROADMAP.md`. Not started. |
| L-ASM-BELOW | Faster than assembly, or below the ISA, as a measured result | missing | A hand-written assembly row exists on the older scoreboard. Nothing here is below one clock for a dependent op. uop is an IR, not a new silicon. |
| L-RWX | Native ELF memory protection | partial | One LOAD segment is read/write/execute because argc/argv live in the image. Documented. Not a W^X claim. |
| L-LICENSE | Non-commercial license | partial | `LICENSE` is PolyForm Noncommercial 1.0.0 with the required notice line. `LICENSE-DOCS` is CC BY-NC 4.0. `THIRD_PARTY.md` keeps MIT notices for Eshkol designs. No test hashes the license text. Commit `18d89b0`. |
| L-MAIN | Commit to main, no feature branch | partial | This audit is committed on `main`. Older `cursor/*` branches may still exist on the remote from before that rule. This audit does not delete them. |
| L-LEDGER | 11-pool FP64 Kahan-Neumaier ledger, residual < 1e-12, heat and numerical damping one-way | done-verified | `TestLedgerClosureAndLeak`. Pools match the spec names (patch, gut, blood, stores, ATP, tissue, kinetic, elastic, detritus, heat, numerical damping). One transfer, not a creature. |
| L-GEARS | 5-gear clock at 0.5 ms, 5 ms, 50 ms, 1 s, 60 s | done-verified | `TestGearsAndArenaAndQ`: gear 4 fires once in 120,000 base ticks. |
| L-ARENA | Fixed arena, 0 allocations across 10,000 ticks | partial | `TestGearsAndArenaAndQ` uses `testing.AllocsPerRun` on `Arena.Tick` of one float64 buffer. That is not a creature, not a TypedArray, and not 10,000 ticks of a world. An earlier counter that nothing incremented was removed as evidence. |
| L-Q | Integer Q in 0..10, Q=10 is 16 KiB | done-verified | `TestGearsAndArenaAndQ`. |
| L-ATTACKS | Do not implement Rowhammer, ROP, fork bombs, or dopant trojans from the Atlas | partial | `docs/BOTTOM.md` and the `alife` package comment say CPU microcode is vendor-signed and those attacks are not a target. There is no test that the compiler rejects them, because there is nothing to reject. |

## Where the tree weakened, simplified, stubbed, or faked a requirement

1. **Verb ids.** The header previously named a different set of 48 (NOP, TURN, STEP, HALT, and others) than C00–C47. This commit replaces the names. Execution is still a stub: every call returns absent.
2. **`@energy` is not the ledger.** It is a process-local int64. Principle P2 and the chemistry row of the clean-room matrix require FP64 pool closure and call a scalar `energy -= constant` counter a banned shortcut. The counter is what shipped.
3. **Hot swap checks one integer.** A higher `@energy` is rejected. A function that does more work at the same declared cost is accepted. Capability narrowing is a different API and is not consulted except when `energy_limit` exceeds an open ceiling.
4. **Two Philox address layouts.** `alife.Draw` and the language `philox` are both Philox4x32-10 and they do not take the same key and counter packing. A draw in Go is not a draw in an FTL program. Only the Go function has the published zero-input known answer.
5. **Arena allocation evidence was a counter nothing incremented.** `Arena.Tick` never calls `NoteAlloc`. The old test only checked that counter. It now also uses `testing.AllocsPerRun` on that one buffer. It still does not prove a 10,000-tick creature.
6. **`slots()` copied the eleven pools into a new array** and returned a pointer at that copy. It was unused. It is deleted. `Sum` reads the fields.
7. **posit16 and q16 division go through float64.** That is a simplification of a correctly rounded posit and of a pure integer Q16.16 division.
8. **`mutate` is in place.** The returned genome shares the buffer. A caller who keeps the old name sees the flip.
9. **Genome literals are strings of `0` and `1`.** Not arbitrary bit patterns from integers. Not packed 5-trit bytes.
10. **e-graph and Ozaki are unwired libraries.** Their tests pass. They do not change generated code. Citing them as compiler optimizations would be false.
11. **Parity is two programs.** add and fib. Life types, regions, files, and threads are not in the manifest.
12. **Native ELF is one read/write/execute segment.** Describing it as a hardened executable would be false.
13. **PE is a header test.** It is not a Windows run. The emitted C runtime still uses Linux syscall numbers if those helpers are pulled in.
14. **Entropy is not QRNG.** The harvest's health tests, SHAKE256 conditioner, and Toeplitz extractor are not in this repo. The journal is an append of hex, not a hash chain.
15. **Unicode is a small table.** Prompts that ask for 100k glyphs, fonts, and color as syntax are not met by identifier letters plus a handful of operator glyphs.
16. **48 is not a ceiling in the prompt, and it is a ceiling in the running code.** The header comment says further verbs append. The compiler has no open registry. Unknown ids still return absent, same as known ids.
17. **Roadmap contradiction.** `docs/ROADMAP.md` used to say the native harness does not run and, in the next bullet, that it does. The stale bullet is removed. The remaining text matches `TestNativeLevenshteinChecksum`.
18. **Hoisted dot timings.** Runs that printed 0 ns or a few picoseconds were the compiler deleting a pure call. Those numbers are not in `docs/SPEED.md` and must not be cited.
19. **Chart versus this machine.** Blood 304.9 ms, C 391.5 ms, and Rust 399.3 ms on the screenshot are not comparable to 42.399 ms here. Upstream C on this VM was 70.687 ms in the same window as FTL.
20. **`substrate` status 1 is an honest stub**, not a successful verb. Docs that say FTL calls the creature verbs overstate it. The binding is a function signature and a header.

## Claims that are not backed by a measurement

- Single-digit nanoseconds, or picoseconds, for a Levenshtein cell. Measured cell cost is 0.944 ns (944 ps), amortized over 44,919,840 cells, one thread, this VM.
- Any speed on the Core Ultra 9 275HX.
- Any speed on the RTX 5070 Ti.
- A 24-thread speedup. On 4 cores, 24 threads were slower than 4.
- AVX-512 faster than AVX2 for this signed dot. It was not, on this host.
- Beating Blood, beating assembly, beating Fortran/Ada/SBCL in this commit. Fortran, Ada, and SBCL are older scoreboard rows, not re-run here. Blood cannot be built.
- Native ELF Levenshtein throughput. One observed call was about 411 ms. The test checks the checksum only.
- Operator cost tiers in the operator catalog. The catalog itself says those tiers are guesses and that nothing has been profiled.
- Emergence of engulfing, flocking, budding, or any of the 929 macros. None of those operators run in this repo.
- QRNG statistical health. Not implemented, so not measured here.
- Eshkol's own benchmark numbers. The harvest marks them as the upstream repo's claims. This repo did not rebuild Eshkol.
- The 748-run Omega drift figure in the framework (`2.463e-16`). That number is in the spec. This repo did not run that sweep.
- Humunculus acceptance targets (follow rate, p95 latency, miss rate). Not measured in this repo. The design study labels several of them Proposed, not measured.
- Fraser Price particle rates and open-endedness scores. They are in a private report about someone else's closed system. This repo does not reproduce them and does not claim them.

## Prompts P001–P126

Each row is the requirement, not the wording. Status is for `ftl-lang` only.

| Id | Requirement, as it touches the language | Status | Evidence |
| --- | --- | --- | --- |
| P001 | A language faster than C, Rust, Zig, assembly, Brainfuck, quantum languages, and Eshkol, without their failure modes, in nanoseconds, as a complete system. | partial | Levenshtein beats C and Rust on this VM (`docs/SPEED.md`). It does not beat a clock, and it does not cover those other languages. Eshkol was not rebuilt here. |
| P002 | A complete language, not a sketch. | partial | v1 surface in `CHANGELOG.md`. Life types are C-backend only. No modules beyond what v1 lists. |
| P003 | Beat Blood, Rust, Zig, and assembly down to picoseconds. | partial | Rust and C in `docs/SPEED.md`. Zig not re-measured this window. Blood missing. Picoseconds are amortized dot throughput, not the scoreboard cell's latency. |
| P004 | JIT and AOT in single-digit nanoseconds, and an FPGA path below that. | partial | JIT/AOT exist for the integer subset. FPGA missing. Levenshtein is 42 ms, not single-digit ns. |
| P005 | Go below assembly, Fortran, Ada, and Lisp, down to bits. | missing | No measurement below the ISA. Older Fortran/Ada/SBCL rows were not re-run. |
| P006 | A language that is what bits should have been. | partial | `trit` exists. The machine is still binary. |
| P007 | The historical binary stack is the thing being replaced. | partial | Design only, plus `trit` / `posit16` / `q16`. The compiler emits C and x86-64. |
| P008 | A non-binary number system, stacked upward from bits. | partial | `trit` is balanced ternary. Negabinary, base 2i, p-adics, and FRACTRAN are not types. |
| P009 | A world system, not only an OS, with many precisions and hybrid models. | partial | Several numeric types. No world runtime. |
| P010 | The system is for artificial life. | partial | L0 numeric kernel and life types. Not a creature. |
| P011 | The system is for AI. | missing | No model runtime, no training loop. |
| P012 | Use the attached files, from FPGA level up. | partial | Files read for this audit. FPGA not started. |
| P013 | Geometry beyond tensors: higher-dimensional structure as a computational object. | missing | No language construct. Operator catalog is notes, not code. |
| P014 | Design for A-Life and AI rather than a human application. | partial | Same as rows 10 and 11. |
| P015 | Confirm the attached files were received. | partial | They are in the notes store and were read. Not a compiler feature. |
| P016 | Build on the MSI Vector 16 HX (Core Ultra 9 275HX) and current Linux, from nothing. | partial | Linux x86-64 compiler. Not timed on that CPU. |
| P017 | Prefer world models, JEPA, liquid state machines, and state-space models over transformer chat. | missing | Not in this repo. |
| P018 | Use the Atlas as the math space of the system. | partial | Balanced ternary only, as `trit`. Exploits in D7 are refused in `docs/BOTTOM.md`. The other domains are not types. |
| P019 | Use all of the supplied material. | partial | This audit is the check. Most rows are missing. |
| P020 | The implementation is the FTL repo, not a C project. | partial | The compiler is Go. It emits C. The C backend is still the fast path. |
| P021 | Expect behavior that is not yet specified. | partial | Open-endedness is not implemented, so this is not demonstrated. |
| P022 | The design enters territory without a known result. | partial | Same. |
| P023 | Explain the system fully. | partial | `docs/DESIGN.md`, `docs/SPEED.md`, this file. They disagree with older sentences that this commit corrects. |
| P024 | No pull requests. Commit to main. Repo public. | partial | This commit is on `main`. License commit `18d89b0` is on `main`. |
| P025 | Tell the build agent the same rule. | partial | Followed for this commit. |
| P026 | The rule applies to both workspaces. | partial | This audit is `ftl-lang` only. |
| P027 | Handle the outstanding repo state. | partial | `main` is the branch. |
| P028 | Report where the language and the A-Life path actually are. | partial | This file. |
| P029 | The result should be allowed to be strange. | partial | No feral runtime. |
| P030 | Open-ended evolution, devolution, emergence, a primordial regime. | missing | No population, no selection, no novelty metric. |
| P031 | Wildly non-deterministic and feral, on purpose. | partial | Default streams are deterministic Philox. `entropy` is opt-in and not a world. |
| P032 | It keeps running. | missing | No long-lived world process. |
| P033 | Go further than the GOD lineage. | missing | Not in this repo. |
| P034 | Account for the Fraser Price report. | missing | FP-1 through FP-6 below. None are implemented here. |
| P035 | The Fraser point stands. | missing | Same. |
| P036 | Visuals of a binary-level system. | missing | No renderer. |
| P037 | Go beyond Fraser Price's scale and limits. | missing | No particle system. |
| P038 | Color, shape, morph, phase, and motion as first-class, near the metal. | partial | Core verb names exist in the header. None run. Unicode operators are a small table. |
| P039 | The motion list is the idea, not a closed list. | missing | No motion engine. |
| P040 | Draw operators from quantitative, learning, data-structure, and math vocabularies. | missing | 929 names exist only in the notes. Not in the compiler. |
| P041 | The mapping should be exhaustive. | missing | The catalog is 929 macros. The compiler has zero. |
| P042 | Behaviors such as phase, melt, slide, hook, engulf, expel, spin, swim arise. | missing | Not implemented. The catalog says these are predictions. |
| P043 | Give a thing the space of possible ways to exist, then let it run. | missing | No world. |
| P044 | Open-endedness, personalities, adaptation, as a large enumerated space. | missing | No personality log, no selection-versus-drift control. |
| P045 | Unknowns, feral, like a life. | missing | Same. |
| P046 | Visual richness on the order of OneLab and generative art. | missing | No viewer. |
| P047 | OneLab is the reference app. | missing | Not integrated. |
| P048 | Visuals are part of the system, not a skin. | missing | No visual state. |
| P049 | Stack visual computation in breadth and depth. | missing | No visual IR. |
| P050 | The language sits below assembly. | missing | Not measured. uop is not below the ISA. |
| P051 | The language is intentionally unusual. | partial | `trit`, `posit16`, `genome`, Unicode glyphs. The rest of the pipeline is ordinary. |
| P052 | Made for AI and A-Life. | partial | Types and L0 only. |
| P053 | Assembly is not the goal. | partial | The native backend is x86-64. That is a tool, not a claim of beating the ISA. |
| P054 | Continue from Asmodeus, Omega, and GOD. | missing | Not in this repo. |
| P055 | This is the next layer after those. | missing | Same. |
| P056 | Go look at those lineages. | partial | Read as private notes. Not ported. |
| P057 | There is more to add. | partial | This audit lists it. |
| P058 | Take the best of the Tsotchke repos. They were described as all MIT. | partial | Harvest: 13 of 28 are MIT. This repo reimplemented a few Eshkol designs and copied no source. See the inventory table. |
| P059 | Eshkol and QRNG are in scope. | partial | Eshkol designs: regions, caps, fsync, parity, unwired e-graph and Ozaki. QRNG plumbing: missing. |
| P060 | 48 core verbs is not a cap. | partial | Header comment says ids append. The running dispatch has no extension mechanism. |
| P061 | No numeric cap on verbs, colors, or motions. | missing | No open registry. |
| P062 | Open-ended, as a hard requirement. | missing | No open-endedness metric. |
| P063 | Millions to billions of colors. | missing | No color type. |
| P064 | A very large space of motions, angles, and degrees. | missing | No motion type. `q16` is not that space. |
| P065 | Expand each OneLab idea by a large factor. | missing | No OneLab port. |
| P066 | On the order of 100k Unicode characters as syntax and fonts. | partial | Identifier letters and a small operator table. Not 100k, not fonts. |
| P067 | Color count is in the millions or billions. | missing | Same as 63. |
| P068 | Movements and behaviors are not a finite animation list. | missing | No behavior runtime. |
| P069 | Refactor Eshkol and QRNG into FTL. | partial | Same as 59. |
| P070 | Eshkol is large; do not rush the harvest. | partial | Harvest note exists. Most modules are not ported. Eshkol was not rebuilt here. |
| P071 | FTL should be an unusual language. | partial | Same as 51. |
| P072 | Is any language this low? | partial | Answered by the uop IR and `docs/BOTTOM.md`. Not a lower ISA. |
| P073 | Is any language this fast? Blood was the rumor. | partial | Blood has no compiler to compare. C and Rust were compared. |
| P074 | Compare with JIT and AOT. | partial | Those backends exist for integers. |
| P075 | Blood is new and was announced publicly. | partial | Repo checked. No compiler. Chart image read. |
| P076 | Take real optimization tricks. | partial | Bounds checks are eliminated on the Levenshtein inner loop (`TestBoundsTrap`). AVX2 dot. No incremental compiler cache. |
| P077 | Single-digit nanoseconds down to picoseconds. | partial | See L-PS. The Levenshtein cell is sub-nanosecond amortized, not single-digit nanoseconds for the whole call, and not a picosecond cell. |
| P078 | Do the work. | partial | This commit. |
| P079 | Best pieces of other languages, without their failures. | partial | A selection is in the tree. The failures of a full language (UB, GC, aliasing) are argued in `docs/DESIGN.md`, not proven against every program. |
| P080 | Stay with the unusual PDF and the earlier prompts. | partial | This audit. The PDF's exploit section is refused. |
| P081 | The math PDF is in scope. | partial | D1.02 only, as `trit`. D7.07–D7.10 refused. |
| P082 | The early prompts stay in force. | partial | P001–P008 are not met as stated. |
| P083 | Keep a file of every prompt and every file. | partial | The log is in the private notes. It is not committed, on purpose. |
| P084 | Keep that log in Markdown. | partial | `PROMPT_LOG.md` in the notes store. 126 entries. |
| P085 | Number and organize the log. | partial | P001–P126 and F001–F011 in that file. |
| P086 | 100k glyphs plus millions of colors is an orders-of-magnitude claim. | missing | Not instantiated. Instantiating the full product was not attempted, because it is not a finite artifact. |
| P087 | The language should feel unlike a conventional one. | partial | Same as 51. |
| P088 | Would materializing that space crash the machine? | partial | It was not materialized. The compiler does not allocate per Unicode code point. |
| P089 | Unicode coverage is on the order of 200k–300k characters. | partial | The lexer uses Unicode letter classes, not a shipped 300k-glyph syntax. |
| P090 | Colors in the millions or billions. | missing | Same as 63. |
| P091 | Many appearance axes: shimmer, hue, opacity, and the rest. | missing | No appearance channel. |
| P092 | No limit on those axes. | missing | No axes. |
| P093 | The result should make the Fraser Price system look limited. | missing | Nothing visual is implemented to compare. |
| P094 | A very large space of visual styles. | missing | No style engine. |
| P095 | Styles merge and hybridize. | missing | Same. |
| P096 | Named styles (ink, watercolor, pointillism, halftone, voxels, and the rest) are a start, and they mix. | missing | No style runtime. |
| P097 | Any three styles can mix. | missing | Same. |
| P098 | Colors mix. | missing | Same. |
| P099 | Glyphs, fonts, and syntax mix. | partial | Identifiers and a few operators can be Unicode. They do not mix as a font system. |
| P100 | Art genres and visual modes mix. | missing | Same. |
| P101 | Light and texture mix. | missing | Same. |
| P102 | Physical shape and movement mix. | missing | Verb names only. |
| P103 | No limits. | missing | The compiler has many limits: C backend for life types, no GPU, no Mach-O, verb stub. |
| P104 | Totally open. | missing | Same. |
| P105 | Evolution and devolution. | missing | `mutate` and `crossover` are functions. There is no population. |
| P106 | Emergence, pruning, death, adaptation, morph, mutation. | partial | `mutate` and `crossover` only. |
| P107 | Reactive, responsive, adaptive, interactive, and a much larger word list. | missing | The word list is the operator catalog. It does not run. |
| P108 | Extend that word list. | missing | Same. |
| P109 | Exhaustive. | missing | Same. |
| P110 | The language has to be unusual because of the above. | partial | Same as 51. |
| P111 | A system for AI and A-Life, not a chat bot and not a video generator. | partial | This repo is a compiler. It is not a chat bot. It is also not an A-Life world. |
| P112 | Confirm the prompt log is being kept. | partial | It is, in private notes. |
| P113 | Go through every prompt and do the work. | partial | This audit. Most prompts are missing or partial. |
| P114 | Include Humunculus, the math PDF, and the A-Life files. | partial | Read. Implementation status is in the sections below. |
| P115 | Include the Tsotchke repos. | partial | Inventory table below. Copying stopped at the MIT designs already noted. |
| P116 | Not a Windows app, not a SaaS, not a token, not a game, not a webpage. | partial | The compiler is none of those. The PE backend is an executable format, not an app. |
| P117 | The visuals should be genuinely surprising. | missing | No visuals. |
| P118 | Honest, verifiable, falsifiable, not cosmetic. | partial | This file, `docs/SPEED.md`, and the tests. Several earlier claims were ahead of measurement; they are listed above. |
| P119 | The math PDF is in scope and is difficult. | partial | Same as 81. |
| P120 | The corpus is hard for a model to hold at once. | partial | This audit itemizes ids so later passes do not depend on memory. |
| P121 | CPU is Intel Core Ultra 9 275HX. | partial | Not measured on it. |
| P122 | GPU is RTX 5070 Ti, 12 GB GDDR7. | missing | No GPU backend. |
| P123 | Check every file and every prompt. | partial | This file. Master package files were not present. |
| P124 | Nothing omitted. | partial | Every id in the corpora below is a row. The master package was not on disk. |
| P125 | Keep working. | partial | This commit. |
| P126 | License: MIT, Apache, and CC were named, and use is non-commercial only. | partial | PolyForm Noncommercial 1.0.0 for code. CC BY-NC 4.0 for docs. Third-party MIT notices stay MIT. Not Apache. No test. |

## Harvest items that touch this repo

| Id | Pick | Status | Evidence |
| --- | --- | --- | --- |
| H1 | QRNG entropy chain and RCT/APT health tests | partial | `compiler/internal/health` matches the substrate RCT/APT cutoffs and a stuck-byte failure. The full source chain (RDSEED, jitter, fail-closed) is the substrate's `fsa_feral_draw`, which `entropy` calls. Not a quantum source. |
| H2 | SHAKE256 conditioner and Toeplitz extractor | missing | Not in the tree. |
| H3 | Factor-graph active inference | missing | Not in ftl-lang. Harvest assigns it to the substrate. |
| H4 | Global workspace and complementary-learning memory | missing | Not in ftl-lang. |
| H5 | Bounded arenas and free-once ownership | partial | C runtime regions. See L-REGIONS. |
| H6 | Narrow-only capability policy | partial | C runtime. See L-CAPS. Not applied to hot swap beyond the energy integer. |
| H7 | Ozaki-II exact dot | missing | Library only. See L-OZAKI. |
| H8 | DBSP Z-set deltas | missing | Not in the tree. |
| H9 | Predictive coding and GFlowNet | missing | Not in ftl-lang. |
| H10 | Atomic checkpoint with a hash chain | partial | fsync checkpoint, no prev-digest chain. |
| H11 | Backend parity manifest | partial | Two programs. See L-PARITY. |
| H12 | Supervisor releases resources on death | missing | Not in the tree. |
| H13 | CDCL SAT and DRAT | missing | Not in the tree. |
| H14 | Colored e-graph on the IR | missing | Library only. See L-EGRAPH. |
| H15 | GPU tensor runtime for the 5070 Ti | missing | Not in the tree. |

License constraint from the harvest, which the prompt did not state: only 13 of the 28 repos are MIT. Apache, AGPL, GPL, proprietary, and missing-license trees were not copied. The inventory rows below record that verdict. `ftl-lang` contains no source from those trees. The harvest's attribution plan also assumed this repo would stay MIT. The owner later required non-commercial terms. `LICENSE` is PolyForm Noncommercial 1.0.0. The MIT notices in `THIRD_PARTY.md` cover the Eshkol designs only. They are not a license for FTL's own code. Eshkol's published test counts and benchmark numbers disagree inside that repo and were not re-run here. Its `qrandom` is a classical mixer, not a quantum source. Those claims stay out of this repo's docs.

## Tsotchke inventory (28)

| Repo | License verdict in the harvest | In ftl-lang |
| --- | --- | --- |
| eshkol | MIT | partial: designs reimplemented; no source copied |
| quantum_rng | MIT | missing: not imported |
| moonlab | MIT | missing: not imported |
| quantum_geometric_tensor | MIT | missing: not imported |
| quantum-quake | GPLv2 - NOT MIT, no top-level LICENSE | missing: not imported |
| Quantum-RNG-API | MIT | missing: not imported |
| SolanaQuantumFlux | PROPRIETARY - NOT MIT | missing: not imported |
| classical_rng | MIT | missing: not imported |
| libirrep | MIT | missing: not imported |
| spin_based_neural_network | MIT | missing: not imported |
| tensorcore | MIT | missing: not imported |
| GeoRefine | Apache-2.0 - NOT MIT | missing: not imported |
| bonsai-fidelity-study | Apache-2.0 - NOT MIT | missing: not imported |
| mothra-sdk | Apache-2.0 for SDK modules; LICENSE-BINARY is a separate Tsotchke binary license - NOT MIT | missing: not imported |
| pq-consensus-bandwidth | Apache-2.0 - NOT MIT | missing: not imported |
| rosette-wire | Apache-2.0 - NOT MIT | missing: not imported |
| OBLITERATUS | AGPL-3.0 - NOT MIT | missing: not imported |
| gpt2-basic | MIT | missing: not imported |
| llm-arbitrator | MIT | missing: not imported |
| simple_mnist | MIT | missing: not imported |
| asteroids | MIT | missing: not imported |
| PINN | README says MIT; NO LICENSE file, no copyright line | missing: not imported |
| PIMC | README says MIT; NO LICENSE file, no copyright line | missing: not imported |
| homebrew-eshkol | Formula says license MIT; no LICENSE file | missing: not imported |
| homebrew-moonlab | Formula says license MIT; no LICENSE file | missing: not imported |
| logo-lab | NO LICENSE (all rights reserved by default) | missing: not imported |
| ulg | NO LICENSE (all rights reserved by default) | missing: not imported |
| .github | NO LICENSE (org profile README only) | missing: not imported |

## Principles P1–P10

These are the framework invariants. The chemistry row also bans a scalar energy counter. That conflict is item 2 in the weakened list.

| Id | Invariant | Status | Evidence |
| --- | --- | --- | --- |
| P1 | Clean-room originality | partial | `THIRD_PARTY.md` says Eshkol designs were reimplemented and no source was copied. No scan proves the whole tree. |
| P2 | FP64 11-pool Kahan-Neumaier closure, never Q16.16 for that ledger | partial | `TestLedgerClosureAndLeak`. The language `@energy` counter is the banned shortcut and is not this ledger. `q16` exists as a separate type. |
| P3 | No cosmetic parts | missing | No organ graph. |
| P4 | Seed firewall and domain-isolated Philox | partial | `TestPhiloxIsolation` for `alife.Draw`. No practice/tuning/held-out seed firewall. Language `philox` packing differs. |
| P5 | Soft body, chemoton, mortality | missing | Not in ftl-lang. |
| P6 | Multi-arm statistics and FWER | missing | Not in ftl-lang. |
| P7 | Anti-LARP mutants as a gate | partial | `TestLedgerClosureAndLeak` rejects a negative numerical-damping step and heat backflow. Not the five named mutants, not a CI gate over a creature. |
| P8 | Ontogeny and open-ended biosphere | missing | Not in ftl-lang. |
| P9 | Observer independence: viewer on/off hash equal | missing | No viewer. |
| P10 | Arenas, multirate clocks, Q≤10 | partial | L-ARENA, L-GEARS, L-Q. The arena test is one buffer. |

## Eight dimensions

| Id | Dimension | Status | Evidence |
| --- | --- | --- | --- |
| D1 | Computational | missing | No dimension runtime in ftl-lang. |
| D2 | Operational | missing | No dimension runtime in ftl-lang. |
| D3 | Functional | missing | No dimension runtime in ftl-lang. |
| D4 | Systems | missing | No dimension runtime in ftl-lang. |
| D5 | Design | missing | No dimension runtime in ftl-lang. |
| D6 | Orders | missing | No dimension runtime in ftl-lang. |
| D7 | Processes | missing | No dimension runtime in ftl-lang. |
| D8 | Stages | missing | No dimension runtime in ftl-lang. |

## Build stages (9) and release gates (13)

| Id | Item | Status | Evidence |
| --- | --- | --- | --- |
| STAGE-1 | Preregistration, Repo & Tier Contract | missing | Not a compiler stage. |
| STAGE-2 | SoA Arena, Deterministic Math & Ledger | partial | L0 ledger, gears, and one arena buffer. Not the creature stage. |
| STAGE-3 | Wet Autopoietic Chemoton Soma | missing | Not a compiler stage. |
| STAGE-4 | Soft Hydrostat & Omnimodal Sensorium | missing | Not a compiler stage. |
| STAGE-5 | Sparse Spiking, sLTC/CfC & Ganglia | missing | Not a compiler stage. |
| STAGE-6 | Associative, Hopfield & Replay Memory | missing | Not a compiler stage. |
| STAGE-7 | Workspace, HOT, Geodesics & Safe WSE | missing | Not a compiler stage. |
| STAGE-8 | Affective Selfhood & Forked `PCI*` Audit | missing | Not a compiler stage. |
| STAGE-9 | Ontogeny, Metamorphosis & Biosphere | missing | Not a compiler stage. |
| GATE-01 | Standalone Git and burn-on-fail seed firewall | missing | Not in ftl-lang. |
| GATE-02 | 10,000-tick zero-alloc arena and tier RAM fit | partial | See L-ARENA / L-LEDGER / THIRD_PARTY.md. Not the full gate. |
| GATE-03 | 11-pool FP64 first-law and second-law closure | partial | See L-ARENA / L-LEDGER / THIRD_PARTY.md. Not the full gate. |
| GATE-04 | Five anti-LARP mutants | missing | Not in ftl-lang. |
| GATE-05 | Wet chemoton, antithetic control, 3-phase fasting | missing | Not in ftl-lang. |
| GATE-06 | XPBD soft hydrostat | missing | Not in ftl-lang. |
| GATE-07 | Packed multi-precision brain and offload | missing | Not in ftl-lang. |
| GATE-08 | Multi-arm Holm-Bonferroni FWER | missing | Not in ftl-lang. |
| GATE-09 | Ring-0 weight-space rollback | missing | Not in ftl-lang. |
| GATE-10 | Ontogeny, metamorphosis, heredity | missing | Not in ftl-lang. |
| GATE-11 | 10,000-tick observer independence | missing | Not in ftl-lang. |
| GATE-12 | Clean-room originality | partial | See L-ARENA / L-LEDGER / THIRD_PARTY.md. Not the full gate. |
| GATE-13 | Provenance, citation, and errata closure | missing | Not in ftl-lang. |

## Milestones M001–M100

| Id | Title | Status | Evidence |
| --- | --- | --- | --- |
| M001 | SoA TypedArray Memory Arena | partial | partial: Go `Arena`, one buffer, `testing.AllocsPerRun`. Not a SoA creature arena. |
| M002 | Domain-Isolated Philox4x32 PRNG | partial | partial: `TestPhiloxKat` and `TestPhiloxIsolation`. Language `philox` uses a different packing. |
| M003 | Seed Firewall, Repo & Manifest | missing | Not in ftl-lang. |
| M004 | 11-Pool FP64 Kahan-Neumaier Ledger | partial | partial: `TestLedgerClosureAndLeak`. |
| M005 | 5-Gear Deterministic Multirate Clock | partial | partial: `TestGearsAndArenaAndQ` gear-4 period. |
| M006 | Canonical `.alifebin` & XOR Diff | missing | Not in ftl-lang. |
| M007 | Integer-Guarded Q≤10 Register | partial | partial: `Qubits` rejects Q outside 0..10. |
| M008 | Universal Typed Organ Adapter | missing | Not in ftl-lang. |
| M009 | No-Cosmetic-Parts (`C-NC`) Sweep | missing | Not in ftl-lang. |
| M010 | Originality & 5-Mutant CI Gate | missing | Not in ftl-lang. |
| M011 | Gánti Chemoton Polymer Triad | missing | Not in ftl-lang. |
| M012 | Michaelis-Menten Saturating Gut | missing | Not in ftl-lang. |
| M013 | 3-Phase Fasting & Ketone Sparing | missing | Not in ftl-lang. |
| M014 | Positive-Orthant Antithetic Clamp | missing | Not in ftl-lang. |
| M015 | 3-Timescale Satiation & TTC Drive | missing | Not in ftl-lang. |
| M016 | Osmotic Pump & Cori Lactate Loop | missing | Not in ftl-lang. |
| M017 | Garcia Delayed Taste Aversion | missing | Not in ftl-lang. |
| M018 | Post-Absorptive Enthalpy Audit | missing | Not in ftl-lang. |
| M019 | Ring-0 Cardiac & O2 Perfusion | missing | Not in ftl-lang. |
| M020 | CYP Detox, ROS & Immune Memory | missing | Not in ftl-lang. |
| M021 | Incompressible Hydrostatic Coelom | missing | Not in ftl-lang. |
| M022 | XPBD Viscoelastic Membrane & Damping | missing | Not in ftl-lang. |
| M023 | Biotensegrity & Crevice Squeeze | missing | Not in ftl-lang. |
| M024 | 0-Brain Passive Terrain Stability | missing | Not in ftl-lang. |
| M025 | Dual-Medium Peristaltic & Swim Gaits | missing | Not in ftl-lang. |
| M026 | Switchable Wet Adhesion & Slime | missing | Not in ftl-lang. |
| M027 | Puncture Leak, Clotting & Blastema | missing | Not in ftl-lang. |
| M028 | Local Nociceptive Reflex & Autotomy | missing | Not in ftl-lang. |
| M029 | Arrhenius Q10 & Insulation Trade-Off | missing | Not in ftl-lang. |
| M030 | Turing Chromatophore Crypsis Skin | missing | Not in ftl-lang. |
| M031 | Unified Typed Omnimodal Bus | missing | Not in ftl-lang. |
| M032 | Continuum Skin Strain & Slip Sheet | missing | Not in ftl-lang. |
| M033 | Active Saccades & Motion Parallax | missing | Not in ftl-lang. |
| M034 | Bilateral Plume Chemotaxis & Taste | missing | Not in ftl-lang. |
| M035 | Log-Cochlea & Lateral-Line Array | missing | Not in ftl-lang. |
| M036 | ATP-Priced Nocturnal Active Sense | missing | Not in ftl-lang. |
| M037 | Topographic Visceral Insula Map | missing | Not in ftl-lang. |
| M038 | Földiák Decorrelation & Reafference | missing | Not in ftl-lang. |
| M039 | Attenuated In-World Field Senses | missing | Not in ftl-lang. |
| M040 | Immutable `.sensorlog` Replay Ring | missing | Not in ftl-lang. |
| M041 | Packed CSR Event-Driven Spiking Core | missing | Not in ftl-lang. |
| M042 | Adaptive sLTC / CfC Liquid Constants | missing | Not in ftl-lang. |
| M043 | Two-Compartment Apical dCaAP XOR | missing | Not in ftl-lang. |
| M044 | Peripheral Ganglia & 50% Spike Offload | missing | Not in ftl-lang. |
| M045 | Homeostatic iSTDP, BCM & `‖W‖_2` Clamp | missing | Not in ftl-lang. |
| M046 | 7 Precursor-Limited Neuromodulators | missing | Not in ftl-lang. |
| M047 | Bounded Eligibility, e-prop & BTSP | missing | Not in ftl-lang. |
| M048 | PV+ Gamma Coherence & Delay Tuning | missing | Not in ftl-lang. |
| M049 | SCN Circadian × Adenosine Flip-Flop | missing | Not in ftl-lang. |
| M050 | Size-Scaled NREM SHY & Pruning | missing | Not in ftl-lang. |
| M051 | Theta-Gamma 4-Slot Working Memory | missing | Not in ftl-lang. |
| M052 | Fusi Metaplastic Cascade Retention | missing | Not in ftl-lang. |
| M053 | 2% SDR Expansion & Configural XOR | missing | Not in ftl-lang. |
| M054 | Modern Hopfield + VSA CA3 Recall | missing | Not in ftl-lang. |
| M055 | Prioritized NREM & Counterfactual REM | missing | Not in ftl-lang. |
| M056 | Perceptual & REM Reality Monitoring | missing | Not in ftl-lang. |
| M057 | Kamin Blocking & Conditioned Inhib. | missing | Not in ftl-lang. |
| M058 | Latent Regime Context Switching | missing | Not in ftl-lang. |
| M059 | Toroidal Grid & 45-Tick Permanence | missing | Not in ftl-lang. |
| M060 | Memory Reconsolidation & Checkpoint | missing | Not in ftl-lang. |
| M061 | Global Workspace & Lags 2–5 Blink | missing | Not in ftl-lang. |
| M062 | Multiplicative Urgency-Gated EFE | missing | Not in ftl-lang. |
| M063 | Endogenous & Social Attention Schema | missing | Not in ftl-lang. |
| M064 | Calibrated HOT Confidence Opt-Out | missing | Not in ftl-lang. |
| M065 | 0-Trial Outcome Devaluation Arbiter | missing | Not in ftl-lang. |
| M066 | Riemannian Danger-Geodesic Planner | missing | Not in ftl-lang. |
| M067 | Counterfactual Regret & Subgoals | missing | Not in ftl-lang. |
| M068 | Pre-Motor Visceral 'Free Won't' Veto | missing | Not in ftl-lang. |
| M069 | Unlearnable-Noise Humility Gate | missing | Not in ftl-lang. |
| M070 | Ring-0 Guarded Tokenless WSE-12 | missing | Not in ftl-lang. |
| M071 | 4-Timescale Affective Architecture | missing | Not in ftl-lang. |
| M072 | Context-Gated Play, Care & Defense | missing | Not in ftl-lang. |
| M073 | Efference-Copy Self-Recognition (`AE-2`) | missing | Not in ftl-lang. |
| M074 | Trajectory-Curvature & Glitch Caution | missing | Not in ftl-lang. |
| M075 | Sandboxed Physical Lever Mastery | missing | Not in ftl-lang. |
| M076 | Metric-Preconditioned & Winding State | missing | Not in ftl-lang. |
| M077 | Salience-Ordered Famine Triage (`N100`) | missing | Not in ftl-lang. |
| M078 | Forked-Snapshot Perturbational `PCI*` | missing | Not in ftl-lang. |
| M079 | Markov Blanket & Traveling Waves | missing | Not in ftl-lang. |
| M080 | Controlled Butlin-14 + F10 Scorecard | missing | Not in ftl-lang. |
| M081 | Yolk-Conserved Cleavage & Adhesion | missing | Not in ftl-lang. |
| M082 | Critical-Period Overgrowth & Prune | missing | Not in ftl-lang. |
| M083 | Kleiber M^0.75 Allometry & Stages | missing | Not in ftl-lang. |
| M084 | Blackiston Metamorphosis Retention | missing | Not in ftl-lang. |
| M085 | Bioelectric `V_mem` Polarity & Molt | missing | Not in ftl-lang. |
| M086 | Cryptobiotic Vitrification Survival | missing | Not in ftl-lang. |
| M087 | Disposable-Soma Senescence Trade-Off | missing | Not in ftl-lang. |
| M088 | Stress Evolvability & F1 Thrift Mark | missing | Not in ftl-lang. |
| M089 | Recombination & Zahavi/MHC Mate Choice | missing | Not in ftl-lang. |
| M090 | Compensated Nursing & Baldwin Effect | missing | Not in ftl-lang. |
| M091 | `O(N_pop+C_pairs)` Closed Biosphere | missing | Not in ftl-lang. |
| M092 | ATP-Honest Calls & Dialect Divergence | missing | Not in ftl-lang. |
| M093 | Kin Alarm, Trophallaxis & Reciprocity | missing | Not in ftl-lang. |
| M094 | Elder Demonstration & Sentinel Sleep | missing | Not in ftl-lang. |
| M095 | Conformable Tool Use & Spoilage Cache | missing | Not in ftl-lang. |
| M096 | Swarm Gradient Pooling & Zooid Castes | missing | Not in ftl-lang. |
| M097 | 3-Guild Food Web & Zoopharmacognosy | missing | Not in ftl-lang. |
| M098 | Daisyworld Albedo, Bridges & QD Map | missing | Not in ftl-lang. |
| M099 | 19-Tab SeqLock Center & Governor Gate | missing | Not in ftl-lang. |
| M100 | Unified 825-Check & 13-Gate CI Sign-Off | missing | Not in ftl-lang. |

## Core verbs C00–C47

The header names match this table (`TestVerbHeaderMatchesCore`). None of them execute. Status is partial for the name and missing for the behavior. The row status is **partial** because a locked header without behavior is not the verb.

| Id | Verb | Status | Evidence |
| --- | --- | --- | --- |
| C00 | TRANSLATE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C01 | ROTATE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C02 | SCALE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C03 | SHEAR | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C04 | REFLECT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C05 | TWIST | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C06 | BEND | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C07 | FOLD | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C08 | INVERT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C09 | GLUE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C10 | PROJECT4 | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C11 | GROW | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C12 | CUT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C13 | SPLIT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C14 | MERGE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C15 | PHASE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C16 | DRIVE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C17 | DAMP | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C18 | OSC | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C19 | NOISE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C20 | DELAY | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C21 | FEEDBACK | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C22 | THRESH | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C23 | SMOOTH | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C24 | SHARPEN | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C25 | QUANT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C26 | SENSE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C27 | ATTRACT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C28 | REPEL | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C29 | ADHERE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C30 | ENCLOSE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C31 | EXCHANGE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C32 | EMIT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C33 | ABSORB | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C34 | ALIGN | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C35 | COUPLE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C36 | COLOR | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C37 | BLEND | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C38 | COPY | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C39 | SELECT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C40 | RANK | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C41 | ACCUM | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C42 | SCRAMBLE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C43 | COMPRESS | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C44 | DECAY | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C45 | ADAPT | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C46 | SYMMETRIZE | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |
| C47 | CA | partial | Named in `include/ftl_substrate.h`. `substrate` returns status 1. |

## Derived operators (929)

Every row is missing from the compiler. Cost tiers in the source catalog are unmeasured guesses. `sim_effect` counts in the catalog notes: 873 simulation-state, 5 state-and-appearance, 51 visual-only. None run.

| Id | Name | Domain | Status |
| --- | --- | --- | --- |
| QF001 | Drift | quant finance | missing |
| QF002 | Volatility Pulse | quant finance | missing |
| QF003 | Mean Reversion | quant finance | missing |
| QF004 | Momentum | quant finance | missing |
| QF005 | Jump Diffusion | quant finance | missing |
| QF006 | Stochastic Clock | quant finance | missing |
| QF007 | Hedge | quant finance | missing |
| QF008 | Leverage | quant finance | missing |
| QF009 | Arbitrage | quant finance | missing |
| QF010 | Stop Loss | quant finance | missing |
| QF011 | Take Profit | quant finance | missing |
| QF012 | Drawdown Shrink | quant finance | missing |
| QF013 | Kelly Sizing | quant finance | missing |
| QF014 | Straddle | quant finance | missing |
| QF015 | Gamma Squeeze | quant finance | missing |
| QF016 | Covariance Coupling | quant finance | missing |
| QF017 | Correlation Breakdown | quant finance | missing |
| QF018 | Risk Parity | quant finance | missing |
| QF019 | Bid-Ask Spread | quant finance | missing |
| QF020 | Order Book Depth | quant finance | missing |
| QF021 | Market Making | quant finance | missing |
| QF022 | Flash Crash | quant finance | missing |
| QF023 | Cointegrated Pair | quant finance | missing |
| QF024 | Sharpe Selection | quant finance | missing |
| QF025 | Term Structure | quant finance | missing |
| QF026 | Compounding | quant finance | missing |
| QF027 | Discounting | quant finance | missing |
| QF028 | Margin Call | quant finance | missing |
| QF029 | Short Squeeze | quant finance | missing |
| QF030 | Dark Pool | quant finance | missing |
| QF031 | Carry Trade | quant finance | missing |
| QF032 | VaR Cap | quant finance | missing |
| ML001 | Attention Focus | ML / deep learning | missing |
| ML002 | Dropout | ML / deep learning | missing |
| ML003 | Residual Skip | ML / deep learning | missing |
| ML004 | Batch Normalisation | ML / deep learning | missing |
| ML005 | Layer Normalisation | ML / deep learning | missing |
| ML006 | Weight Decay | ML / deep learning | missing |
| ML007 | Pruning | ML / deep learning | missing |
| ML008 | Distillation | ML / deep learning | missing |
| ML009 | Learning-Rate Anneal | ML / deep learning | missing |
| ML010 | Momentum Optimiser | ML / deep learning | missing |
| ML011 | Gradient Ascent | ML / deep learning | missing |
| ML012 | Gradient Descent | ML / deep learning | missing |
| ML013 | Gradient Clipping | ML / deep learning | missing |
| ML014 | Nonlinearity ReLU | ML / deep learning | missing |
| ML015 | Soft Saturation | ML / deep learning | missing |
| ML016 | Convolution Kernel | ML / deep learning | missing |
| ML017 | Deconvolution | ML / deep learning | missing |
| ML018 | Max Pooling | ML / deep learning | missing |
| ML019 | Upsample | ML / deep learning | missing |
| ML020 | Embedding Lookup | ML / deep learning | missing |
| ML021 | Positional Encoding | ML / deep learning | missing |
| ML022 | Latent Interpolation | ML / deep learning | missing |
| ML023 | Mixture of Experts Gate | ML / deep learning | missing |
| ML024 | Contrastive Push-Pull | ML / deep learning | missing |
| ML025 | Reward Shaping | ML / deep learning | missing |
| ML026 | Exploration Noise | ML / deep learning | missing |
| ML027 | Experience Replay | ML / deep learning | missing |
| ML028 | Target Network Lag | ML / deep learning | missing |
| ML029 | Adversarial Perturbation | ML / deep learning | missing |
| ML030 | Mode Collapse | ML / deep learning | missing |
| ML031 | Diffusion Denoise | ML / deep learning | missing |
| ML032 | Noise Injection | ML / deep learning | missing |
| ML033 | Sparse Coding | ML / deep learning | missing |
| ML034 | Autoencoder Bottleneck | ML / deep learning | missing |
| ML035 | Hebbian Strengthening | ML / deep learning | missing |
| ML036 | Synaptic Regrowth | ML / deep learning | missing |
| ML037 | Catastrophic Forgetting | ML / deep learning | missing |
| ML038 | Recurrent Memory Gate | ML / deep learning | missing |
| ML039 | Beam Search | ML / deep learning | missing |
| DS001 | Binary Search Bisect | data structures & algorithms | missing |
| DS002 | Heapify | data structures & algorithms | missing |
| DS003 | Sift Down | data structures & algorithms | missing |
| DS004 | Quicksort Partition | data structures & algorithms | missing |
| DS005 | Merge Sort Weave | data structures & algorithms | missing |
| DS006 | Union Find Join | data structures & algorithms | missing |
| DS007 | Path Compression | data structures & algorithms | missing |
| DS008 | Tree Rotation | data structures & algorithms | missing |
| DS009 | Trie Branching | data structures & algorithms | missing |
| DS010 | Hash Scatter | data structures & algorithms | missing |
| DS011 | Hash Collision Chain | data structures & algorithms | missing |
| DS012 | Bloom Filter Haze | data structures & algorithms | missing |
| DS013 | Skip List Express | data structures & algorithms | missing |
| DS014 | Ring Buffer Wrap | data structures & algorithms | missing |
| DS015 | Stack Push Pop | data structures & algorithms | missing |
| DS016 | Queue Dequeue | data structures & algorithms | missing |
| DS017 | Dynamic Array Doubling | data structures & algorithms | missing |
| DS018 | Dynamic Programming Memo | data structures & algorithms | missing |
| DS019 | Greedy Choice | data structures & algorithms | missing |
| DS020 | Backtrack | data structures & algorithms | missing |
| DS021 | Divide and Conquer Halving | data structures & algorithms | missing |
| DS022 | Memory Garbage Collect | data structures & algorithms | missing |
| DS023 | Pointer Chase | data structures & algorithms | missing |
| DS024 | Cache Locality Clumping | data structures & algorithms | missing |
| DS025 | Radix Sort Buckets | data structures & algorithms | missing |
| DS026 | Dijkstra Wavefront | data structures & algorithms | missing |
| DS027 | Interval Tree Overlap | data structures & algorithms | missing |
| DS028 | Segment Tree Reduce | data structures & algorithms | missing |
| DS029 | Binary Counter Carry | data structures & algorithms | missing |
| LA001 | Eigen Mode Shape | linear algebra | missing |
| LA002 | Principal Axis Align | linear algebra | missing |
| LA003 | SVD Low Rank | linear algebra | missing |
| LA004 | Rotation Matrix | linear algebra | missing |
| LA005 | Shear Matrix | linear algebra | missing |
| LA006 | Reflection Matrix | linear algebra | missing |
| LA007 | Matrix Exponential Flow | linear algebra | missing |
| LA008 | Kronecker Tiling | linear algebra | missing |
| LA009 | Orthogonalise | linear algebra | missing |
| LA010 | Determinant Collapse | linear algebra | missing |
| LA011 | Rank Inflation | linear algebra | missing |
| LA012 | Null Space Slide | linear algebra | missing |
| LA013 | Power Iteration | linear algebra | missing |
| LA014 | Jacobi Rotation | linear algebra | missing |
| LA015 | Cholesky Shell | linear algebra | missing |
| LA016 | Pseudoinverse Reach | linear algebra | missing |
| LA017 | Condition Number Stretch | linear algebra | missing |
| LA018 | Cross Product Torque | linear algebra | missing |
| LA019 | Dot Product Alignment | linear algebra | missing |
| LA020 | Quaternion Slerp | linear algebra | missing |
| LA021 | Gimbal Lock | linear algebra | missing |
| LA022 | Toeplitz Shift Chain | linear algebra | missing |
| LA023 | Circulant Wrap | linear algebra | missing |
| LA024 | Hadamard Mix | linear algebra | missing |
| LA025 | Sparse Matrix Skip | linear algebra | missing |
| LA026 | Schur Triangularise | linear algebra | missing |
| LA027 | Trace Sum | linear algebra | missing |
| LA028 | Matrix Commutator | linear algebra | missing |
| LA029 | Lie Bracket Wobble | linear algebra | missing |
| AN001 | Derivative Edge | calculus / analysis | missing |
| AN002 | Integral Smear | calculus / analysis | missing |
| AN003 | Second Derivative Curvature | calculus / analysis | missing |
| AN004 | Laplacian Diffusion | calculus / analysis | missing |
| AN005 | Anti-Diffusion Sharpen | calculus / analysis | missing |
| AN006 | Divergence Source | calculus / analysis | missing |
| AN007 | Divergence Sink | calculus / analysis | missing |
| AN008 | Curl Swirl | calculus / analysis | missing |
| AN009 | Taylor Truncation | calculus / analysis | missing |
| AN010 | Fourier Series Sum | calculus / analysis | missing |
| AN011 | Newton Step | calculus / analysis | missing |
| AN012 | Lipschitz Limit | calculus / analysis | missing |
| AN013 | Mean Value Pin | calculus / analysis | missing |
| AN014 | Contraction Mapping | calculus / analysis | missing |
| AN015 | Weierstrass Roughening | calculus / analysis | missing |
| AN016 | Dirac Impulse | calculus / analysis | missing |
| AN017 | Heaviside Step | calculus / analysis | missing |
| AN018 | Green's Function Kernel | calculus / analysis | missing |
| AN019 | Calculus of Variations Path | calculus / analysis | missing |
| AN020 | Stokes Boundary Flux | calculus / analysis | missing |
| AN021 | Lebesgue Dust | calculus / analysis | missing |
| AN022 | Limit Approach | calculus / analysis | missing |
| AN023 | Singular Blow-up | calculus / analysis | missing |
| AN024 | Jacobian Deform | calculus / analysis | missing |
| AN025 | Hessian Saddle | calculus / analysis | missing |
| TG001 | Mobius Twist Glue | topology & geometry | missing |
| TG002 | Klein Bottle Fusion | topology & geometry | missing |
| TG003 | Torus Wrap | topology & geometry | missing |
| TG004 | Cylinder Roll | topology & geometry | missing |
| TG005 | Plane Unroll | topology & geometry | missing |
| TG006 | Real Projective Plane Cap | topology & geometry | missing |
| TG007 | Tesseract Rotation | topology & geometry | missing |
| TG008 | Hypercube Unfold | topology & geometry | missing |
| TG009 | Stereographic Pole | topology & geometry | missing |
| TG010 | Sphere Eversion | topology & geometry | missing |
| TG011 | Inversion in a Sphere | topology & geometry | missing |
| TG012 | Homeomorphic Squish | topology & geometry | missing |
| TG013 | Handle Attach | topology & geometry | missing |
| TG014 | Handle Collapse | topology & geometry | missing |
| TG015 | Surgery Cut Glue | topology & geometry | missing |
| TG016 | Knot Tie | topology & geometry | missing |
| TG017 | Knot Untie | topology & geometry | missing |
| TG018 | Torus Knot Winding | topology & geometry | missing |
| TG019 | Hopf Fibration Link | topology & geometry | missing |
| TG020 | Linking Number Chain | topology & geometry | missing |
| TG021 | Convex Hull Shrink-Wrap | topology & geometry | missing |
| TG022 | Voronoi Partition | topology & geometry | missing |
| TG023 | Delaunay Mesh | topology & geometry | missing |
| TG024 | Minkowski Sum Inflate | topology & geometry | missing |
| TG025 | Offset Curve Shell | topology & geometry | missing |
| TG026 | Geodesic Walk | topology & geometry | missing |
| TG027 | Parallel Transport Drift | topology & geometry | missing |
| TG028 | Gauss Curvature Dimple | topology & geometry | missing |
| TG029 | Hyperbolic Ruffle | topology & geometry | missing |
| TG030 | Fractal Dimension Roughen | topology & geometry | missing |
| TG031 | Penrose Tiling Quasi | topology & geometry | missing |
| TG032 | Mobius Strip Walk | topology & geometry | missing |
| TG033 | Hole Punch (Betti) | topology & geometry | missing |
| TG034 | Hole Fill | topology & geometry | missing |
| GT001 | Cyclic Rotation Group | group theory & symmetry | missing |
| GT002 | Dihedral Mirror Ring | group theory & symmetry | missing |
| GT003 | Symmetry Break | group theory & symmetry | missing |
| GT004 | Symmetry Restore | group theory & symmetry | missing |
| GT005 | Wallpaper Group Tile | group theory & symmetry | missing |
| GT006 | Point Group Facets | group theory & symmetry | missing |
| GT007 | Coset Shift | group theory & symmetry | missing |
| GT008 | Conjugation Relabel | group theory & symmetry | missing |
| GT009 | Commutator Loop | group theory & symmetry | missing |
| GT010 | Group Action Orbit | group theory & symmetry | missing |
| GT011 | Stabiliser Pin | group theory & symmetry | missing |
| GT012 | Permutation Shuffle | group theory & symmetry | missing |
| GT013 | Cycle Decomposition Rotor | group theory & symmetry | missing |
| GT014 | Transposition Swap | group theory & symmetry | missing |
| GT015 | Klein Four Flip | group theory & symmetry | missing |
| GT016 | Rubik Twist Layer | group theory & symmetry | missing |
| GT017 | Lie Algebra Generator | group theory & symmetry | missing |
| GT018 | SO(3) Tumble | group theory & symmetry | missing |
| GT019 | SU(2) Spin Flip | group theory & symmetry | missing |
| GT020 | Homomorphic Image | group theory & symmetry | missing |
| GT021 | Quotient Collapse | group theory & symmetry | missing |
| GT022 | Direct Product Pair | group theory & symmetry | missing |
| GT023 | Free Group Word | group theory & symmetry | missing |
| GT024 | Cayley Graph Walk | group theory & symmetry | missing |
| GT025 | Burnside Count Dedup | group theory & symmetry | missing |
| GT026 | Noether Conserved Charge | group theory & symmetry | missing |
| GT027 | Chirality Handedness | group theory & symmetry | missing |
| GT028 | Gauge Shift | group theory & symmetry | missing |
| DY001 | Logistic Bifurcation | dynamical systems & chaos | missing |
| DY002 | Saddle-Node Tipping | dynamical systems & chaos | missing |
| DY003 | Hopf Limit Cycle | dynamical systems & chaos | missing |
| DY004 | Pitchfork Split | dynamical systems & chaos | missing |
| DY005 | Strange Attractor Orbit | dynamical systems & chaos | missing |
| DY006 | Lyapunov Amplify | dynamical systems & chaos | missing |
| DY007 | Henon Fold Map | dynamical systems & chaos | missing |
| DY008 | Arnold Cat Map | dynamical systems & chaos | missing |
| DY009 | Baker's Map Knead | dynamical systems & chaos | missing |
| DY010 | Horseshoe Stretch-Fold | dynamical systems & chaos | missing |
| DY011 | Intermittency Burst | dynamical systems & chaos | missing |
| DY012 | Crisis Merge | dynamical systems & chaos | missing |
| DY013 | Limit Torus Quasi-Periodic | dynamical systems & chaos | missing |
| DY014 | Phase Locking Arnold Tongue | dynamical systems & chaos | missing |
| DY015 | Coupled Map Lattice | dynamical systems & chaos | missing |
| DY016 | Edge of Chaos Tune | dynamical systems & chaos | missing |
| DY017 | Self-Organised Criticality Sandpile | dynamical systems & chaos | missing |
| DY018 | Fixed Point Attractor Basin | dynamical systems & chaos | missing |
| DY019 | Repeller Push-Off | dynamical systems & chaos | missing |
| DY020 | Poincare Section Sample | dynamical systems & chaos | missing |
| DY021 | Delay Embedding Echo | dynamical systems & chaos | missing |
| DY022 | Hysteresis Loop | dynamical systems & chaos | missing |
| DY023 | Excitable Spike Wave | dynamical systems & chaos | missing |
| DY024 | Reaction Diffusion Spots | dynamical systems & chaos | missing |
| DY025 | Spiral Wave Core | dynamical systems & chaos | missing |
| DY026 | Synchronisation Kuramoto | dynamical systems & chaos | missing |
| DY027 | Chimera State | dynamical systems & chaos | missing |
| DY028 | Stochastic Resonance | dynamical systems & chaos | missing |
| DY029 | Multistable Switch | dynamical systems & chaos | missing |
| DY030 | Ergodic Wander | dynamical systems & chaos | missing |
| DY031 | Ghost Attractor Slowdown | dynamical systems & chaos | missing |
| SP001 | Fourier Decompose | signal processing | missing |
| SP002 | Inverse Fourier | signal processing | missing |
| SP003 | Low-Pass Smooth | signal processing | missing |
| SP004 | High-Pass Twitch | signal processing | missing |
| SP005 | Band-Pass Resonance | signal processing | missing |
| SP006 | Notch Filter | signal processing | missing |
| SP007 | Comb Filter | signal processing | missing |
| SP008 | Aliasing Fold | signal processing | missing |
| SP009 | Windowing Taper | signal processing | missing |
| SP010 | Cross-Correlation Seek | signal processing | missing |
| SP011 | Autocorrelation Periodicity | signal processing | missing |
| SP012 | Hilbert Phase Extract | signal processing | missing |
| SP013 | Wavelet Zoom | signal processing | missing |
| SP014 | Chirp Sweep | signal processing | missing |
| SP015 | Amplitude Modulation | signal processing | missing |
| SP016 | Frequency Modulation | signal processing | missing |
| SP017 | Phase Vocoder Stretch | signal processing | missing |
| SP018 | Beamforming Aim | signal processing | missing |
| SP019 | Doppler Shift | signal processing | missing |
| SP020 | Matched Filter Detect | signal processing | missing |
| SP021 | Kalman Estimate | signal processing | missing |
| SP022 | Dithering | signal processing | missing |
| SP023 | Decimation Skip | signal processing | missing |
| SP024 | Zero Crossing Trigger | signal processing | missing |
| SP025 | Envelope Follower | signal processing | missing |
| SP026 | Spectral Whitening | signal processing | missing |
| SP027 | Phase Cancellation | signal processing | missing |
| PM001 | Spring Restoring Force | physics: mechanics | missing |
| PM002 | Pendulum Swing | physics: mechanics | missing |
| PM003 | Torque Spin-Up | physics: mechanics | missing |
| PM004 | Angular Brake | physics: mechanics | missing |
| PM005 | Angular Momentum Spin-In | physics: mechanics | missing |
| PM006 | Angular Momentum Spin-Out | physics: mechanics | missing |
| PM007 | Elastic Collision Bounce | physics: mechanics | missing |
| PM008 | Inelastic Squish | physics: mechanics | missing |
| PM009 | Impulse Kick | physics: mechanics | missing |
| PM010 | Centripetal Orbit | physics: mechanics | missing |
| PM011 | Kepler Ellipse | physics: mechanics | missing |
| PM012 | Lever Amplify | physics: mechanics | missing |
| PM013 | Gear Mesh | physics: mechanics | missing |
| PM014 | Cam Follower | physics: mechanics | missing |
| PM015 | Ratchet Pawl | physics: mechanics | missing |
| PM016 | Buckling Snap | physics: mechanics | missing |
| PM017 | Resonance Ringing | physics: mechanics | missing |
| PM018 | Standing Wave Nodes | physics: mechanics | missing |
| PM019 | Wave Propagation Ripple | physics: mechanics | missing |
| PM020 | Tension Cable Pull | physics: mechanics | missing |
| PM021 | Rolling Without Slip | physics: mechanics | missing |
| PM022 | Friction Static Kinetic | physics: mechanics | missing |
| PM023 | Terminal Velocity | physics: mechanics | missing |
| PM024 | Buoyancy Float | physics: mechanics | missing |
| PM025 | Centre of Mass Balance | physics: mechanics | missing |
| PM026 | Stress Fracture | physics: mechanics | missing |
| PT001 | Heat Diffusion Equalise | physics: thermodynamics & phase transitions | missing |
| PT002 | Cooling Law | physics: thermodynamics & phase transitions | missing |
| PT003 | Heating Pulse | physics: thermodynamics & phase transitions | missing |
| PT004 | Simulated Annealing | physics: thermodynamics & phase transitions | missing |
| PT005 | Flash Heating | physics: thermodynamics & phase transitions | missing |
| PT006 | Entropy Dispersal | physics: thermodynamics & phase transitions | missing |
| PT007 | Negentropy Pump | physics: thermodynamics & phase transitions | missing |
| PT008 | Boltzmann Acceptance | physics: thermodynamics & phase transitions | missing |
| PT009 | Maxwell Sorting Demon | physics: thermodynamics & phase transitions | missing |
| PT010 | Carnot Engine Cycle | physics: thermodynamics & phase transitions | missing |
| PT011 | Freezing Crystallise | physics: thermodynamics & phase transitions | missing |
| PT012 | Melting Liquefy | physics: thermodynamics & phase transitions | missing |
| PT013 | Boiling Vaporise | physics: thermodynamics & phase transitions | missing |
| PT014 | Condensation Droplet | physics: thermodynamics & phase transitions | missing |
| PT015 | Sublimation Skip | physics: thermodynamics & phase transitions | missing |
| PT016 | Deposition Frost | physics: thermodynamics & phase transitions | missing |
| PT017 | Ising Spin Alignment | physics: thermodynamics & phase transitions | missing |
| PT018 | Percolation Connect | physics: thermodynamics & phase transitions | missing |
| PT019 | Critical Opalescence | physics: thermodynamics & phase transitions | missing |
| PT020 | Spinodal Decomposition | physics: thermodynamics & phase transitions | missing |
| PT021 | Nucleation Seed | physics: thermodynamics & phase transitions | missing |
| PT022 | Supercooling Metastable | physics: thermodynamics & phase transitions | missing |
| PT023 | Glass Transition Jam | physics: thermodynamics & phase transitions | missing |
| PT024 | Specific Heat Buffer | physics: thermodynamics & phase transitions | missing |
| PT025 | Radiative Glow | physics: thermodynamics & phase transitions | missing |
| PT026 | Thermal Expansion | physics: thermodynamics & phase transitions | missing |
| PT027 | Thermal Runaway | physics: thermodynamics & phase transitions | missing |
| PF001 | Laminar Flow Streaming | physics: fluids | missing |
| PF002 | Turbulent Eddies | physics: fluids | missing |
| PF003 | Vortex Shedding | physics: fluids | missing |
| PF004 | Viscous Drag | physics: fluids | missing |
| PF005 | Surface Tension Round | physics: fluids | missing |
| PF006 | Capillary Climb | physics: fluids | missing |
| PF007 | Plateau-Rayleigh Pinch | physics: fluids | missing |
| PF008 | Droplet Coalesce | physics: fluids | missing |
| PF009 | Droplet Fission | physics: fluids | missing |
| PF010 | Bernoulli Lift | physics: fluids | missing |
| PF011 | Venturi Constriction | physics: fluids | missing |
| PF012 | Hydraulic Jump | physics: fluids | missing |
| PF013 | Shock Wave Front | physics: fluids | missing |
| PF014 | Rayleigh-Benard Cells | physics: fluids | missing |
| PF015 | Marangoni Flow | physics: fluids | missing |
| PF016 | Kelvin-Helmholtz Curl | physics: fluids | missing |
| PF017 | Rayleigh-Taylor Fingers | physics: fluids | missing |
| PF018 | Cavitation Collapse | physics: fluids | missing |
| PF019 | Bubble Nucleation | physics: fluids | missing |
| PF020 | Diffusion Gradient Spread | physics: fluids | missing |
| PF021 | Osmotic Swell | physics: fluids | missing |
| PF022 | Sedimentation Settle | physics: fluids | missing |
| PO001 | Refraction Bend | physics: optics | missing |
| PO002 | Total Internal Reflection | physics: optics | missing |
| PO003 | Diffraction Fringes | physics: optics | missing |
| PO004 | Interference Moire | physics: optics | missing |
| PO005 | Dispersion Rainbow | physics: optics | missing |
| PO006 | Polarisation Filter | physics: optics | missing |
| PO007 | Birefringence Double Image | physics: optics | missing |
| PO008 | Lens Focus | physics: optics | missing |
| PO009 | Lens Diverge | physics: optics | missing |
| PO010 | Chromatic Aberration | physics: optics | missing |
| PO011 | Mirror Corridor Infinite | physics: optics | missing |
| PO012 | Caustic Network | physics: optics | missing |
| PO013 | Fresnel Edge Glow | physics: optics | missing |
| PO014 | Scattering Haze | physics: optics | missing |
| PO015 | Absorption Shadow | physics: optics | missing |
| PO016 | Fluorescence Shift | physics: optics | missing |
| PO017 | Laser Coherent Lock | physics: optics | missing |
| PO018 | Holographic Interference | physics: optics | missing |
| PO019 | Mirage Displacement | physics: optics | missing |
| PO020 | Pinhole Inversion | physics: optics | missing |
| PO021 | Gravitational Lens Ring | physics: optics | missing |
| PO022 | Structural Colour Shimmer | physics: optics | missing |
| PQ001 | Superposition Blur | physics: quantum-inspired | missing |
| PQ002 | Collapse Measure | physics: quantum-inspired | missing |
| PQ003 | Entanglement Link | physics: quantum-inspired | missing |
| PQ004 | Tunnelling Leak | physics: quantum-inspired | missing |
| PQ005 | Uncertainty Trade | physics: quantum-inspired | missing |
| PQ006 | Zeno Freeze | physics: quantum-inspired | missing |
| PQ007 | Interference Double Slit | physics: quantum-inspired | missing |
| PQ008 | Spin Flip Pulse | physics: quantum-inspired | missing |
| PQ009 | Bell Test Correlation | physics: quantum-inspired | missing |
| PQ010 | Quantum Walk Spread | physics: quantum-inspired | missing |
| PQ011 | Grover Amplify | physics: quantum-inspired | missing |
| PQ012 | Decoherence Fade | physics: quantum-inspired | missing |
| PQ013 | No-Cloning Move | physics: quantum-inspired | missing |
| PQ014 | Teleport Handoff | physics: quantum-inspired | missing |
| PQ015 | Pauli Exclusion Repel | physics: quantum-inspired | missing |
| PQ016 | Bose Clumping | physics: quantum-inspired | missing |
| PQ017 | Zero-Point Jitter | physics: quantum-inspired | missing |
| PQ018 | Virtual Particle Flicker | physics: quantum-inspired | missing |
| PQ019 | Spin-Statistic Swap | physics: quantum-inspired | missing |
| PQ020 | Born Rule Weighting | physics: quantum-inspired | missing |
| PQ021 | Weak Measurement Nudge | physics: quantum-inspired | missing |
| PQ022 | Hilbert Basis Rotation | physics: quantum-inspired | missing |
| PQ023 | Quantum Switch Order | physics: quantum-inspired | missing |
| PQ024 | Squeezed Noise | physics: quantum-inspired | missing |
| CH001 | Covalent Bond Share | chemistry | missing |
| CH002 | Bond Cleavage | chemistry | missing |
| CH003 | Ionic Attract | chemistry | missing |
| CH004 | Hydrogen Bond Hinge | chemistry | missing |
| CH005 | Van der Waals Cling | chemistry | missing |
| CH006 | Catalyst Speedup | chemistry | missing |
| CH007 | Inhibitor | chemistry | missing |
| CH008 | Autocatalytic Loop | chemistry | missing |
| CH009 | Le Chatelier Shift | chemistry | missing |
| CH010 | Equilibrium Constant Balance | chemistry | missing |
| CH011 | Acid Dissolve | chemistry | missing |
| CH012 | Base Neutralise | chemistry | missing |
| CH013 | Redox Transfer | chemistry | missing |
| CH014 | Polymerise Chain | chemistry | missing |
| CH015 | Depolymerise | chemistry | missing |
| CH016 | Cross-Link Network | chemistry | missing |
| CH017 | Self-Assembly Lock | chemistry | missing |
| CH018 | Micelle Cluster | chemistry | missing |
| CH019 | Lipid Bilayer Membrane | chemistry | missing |
| CH020 | Osmotic Gate Pore | chemistry | missing |
| CH021 | Crystal Lattice Growth | chemistry | missing |
| CH022 | Dendritic Growth | chemistry | missing |
| CH023 | Chirality Racemise | chemistry | missing |
| CH024 | Isotope Weight Shift | chemistry | missing |
| CH025 | Radioactive Half-Life | chemistry | missing |
| CH026 | Chemical Gradient Chemotaxis Field | chemistry | missing |
| CH027 | Titration Endpoint | chemistry | missing |
| CH028 | Chromatography Separation | chemistry | missing |
| CH029 | Combustion Burn | chemistry | missing |
| CH030 | Ash Residue | chemistry | missing |
| CH031 | Fermentation Bubbling | chemistry | missing |
| BI001 | Gastrulation Fold-In | biology / morphogenesis / development | missing |
| BI002 | Neural Tube Closure | biology / morphogenesis / development | missing |
| BI003 | Somite Segmentation | biology / morphogenesis / development | missing |
| BI004 | Hox Positional Identity | biology / morphogenesis / development | missing |
| BI005 | Morphogen Gradient | biology / morphogenesis / development | missing |
| BI006 | French Flag Thresholds | biology / morphogenesis / development | missing |
| BI007 | Turing Stripes Patterning | biology / morphogenesis / development | missing |
| BI008 | Lateral Inhibition | biology / morphogenesis / development | missing |
| BI009 | Apoptosis Programmed Death | biology / morphogenesis / development | missing |
| BI010 | Regeneration Blastema | biology / morphogenesis / development | missing |
| BI011 | Cell Division Mitosis | biology / morphogenesis / development | missing |
| BI012 | Cell Fusion | biology / morphogenesis / development | missing |
| BI013 | Differentiation Commit | biology / morphogenesis / development | missing |
| BI014 | Dedifferentiation Reset | biology / morphogenesis / development | missing |
| BI015 | Branching Morphogenesis | biology / morphogenesis / development | missing |
| BI016 | Phyllotaxis Spiral | biology / morphogenesis / development | missing |
| BI017 | L-System Grow | biology / morphogenesis / development | missing |
| BI018 | Gastric Peristalsis Wave | biology / morphogenesis / development | missing |
| BI019 | Heartbeat Pacemaker | biology / morphogenesis / development | missing |
| BI020 | Circadian Clock | biology / morphogenesis / development | missing |
| BI021 | Metamorphosis Pupa | biology / morphogenesis / development | missing |
| BI022 | Moulting Ecdysis | biology / morphogenesis / development | missing |
| BI023 | Left-Right Asymmetry Cilia | biology / morphogenesis / development | missing |
| BI024 | Compartment Boundary | biology / morphogenesis / development | missing |
| BI025 | Convergent Extension | biology / morphogenesis / development | missing |
| BI026 | Tissue Folding Villi | biology / morphogenesis / development | missing |
| BI027 | Allometric Scaling | biology / morphogenesis / development | missing |
| BI028 | Hormone Broadcast | biology / morphogenesis / development | missing |
| BI029 | Epigenetic Silencing | biology / morphogenesis / development | missing |
| BI030 | Genetic Switch Toggle | biology / morphogenesis / development | missing |
| EC001 | Predator Chase | ecology & evolution | missing |
| EC002 | Prey Flee | ecology & evolution | missing |
| EC003 | Lotka-Volterra Boom Bust | ecology & evolution | missing |
| EC004 | Carrying Capacity Limit | ecology & evolution | missing |
| EC005 | Niche Partition | ecology & evolution | missing |
| EC006 | Competitive Exclusion | ecology & evolution | missing |
| EC007 | Mutualism Pair | ecology & evolution | missing |
| EC008 | Parasitic Drain | ecology & evolution | missing |
| EC009 | Symbiogenesis Merge | ecology & evolution | missing |
| EC010 | Trophic Cascade | ecology & evolution | missing |
| EC011 | Keystone Dependency | ecology & evolution | missing |
| EC012 | Island Biogeography Founder | ecology & evolution | missing |
| EC013 | Mutation Point Flip | ecology & evolution | missing |
| EC014 | Crossover Recombination | ecology & evolution | missing |
| EC015 | Gene Duplication Copy | ecology & evolution | missing |
| EC016 | Deletion Prune | ecology & evolution | missing |
| EC017 | Horizontal Gene Transfer | ecology & evolution | missing |
| EC018 | Genetic Drift Random Walk | ecology & evolution | missing |
| EC019 | Bottleneck Cull | ecology & evolution | missing |
| EC020 | Sexual Selection Display | ecology & evolution | missing |
| EC021 | Kin Selection Altruism | ecology & evolution | missing |
| EC022 | Red Queen Arms Race | ecology & evolution | missing |
| EC023 | Convergent Mimicry | ecology & evolution | missing |
| EC024 | Camouflage Match | ecology & evolution | missing |
| EC025 | Spore Dispersal | ecology & evolution | missing |
| EC026 | Dormancy Cryptobiosis | ecology & evolution | missing |
| EC027 | Succession Pioneer | ecology & evolution | missing |
| EC028 | Extinction Event Cull | ecology & evolution | missing |
| EC029 | Adaptive Radiation Burst | ecology & evolution | missing |
| EC030 | Novelty Search Bonus | ecology & evolution | missing |
| GN001 | Preferential Attachment | graph / network theory | missing |
| GN002 | Small-World Rewire | graph / network theory | missing |
| GN003 | Triadic Closure | graph / network theory | missing |
| GN004 | Betweenness Hub Bridge | graph / network theory | missing |
| GN005 | Community Detect Cluster | graph / network theory | missing |
| GN006 | PageRank Flow | graph / network theory | missing |
| GN007 | Minimum Spanning Tree Prune | graph / network theory | missing |
| GN008 | Max-Flow Bottleneck | graph / network theory | missing |
| GN009 | Graph Coloring Separate | graph / network theory | missing |
| GN010 | Random Walk Diffusion on Graph | graph / network theory | missing |
| GN011 | Laplacian Spectral Embed | graph / network theory | missing |
| GN012 | Network Motif Insert | graph / network theory | missing |
| GN013 | Cascade Failure | graph / network theory | missing |
| GN014 | Percolating Epidemic | graph / network theory | missing |
| GN015 | Rich Club Core | graph / network theory | missing |
| GN016 | Assortative Mixing | graph / network theory | missing |
| GN017 | Link Prediction Closure | graph / network theory | missing |
| GN018 | Eulerian Trail Tour | graph / network theory | missing |
| GN019 | Hamiltonian Visit | graph / network theory | missing |
| GN020 | Bipartite Matching Pair | graph / network theory | missing |
| GN021 | Cut Vertex Isolate | graph / network theory | missing |
| GN022 | Hypergraph Bundle | graph / network theory | missing |
| GN023 | Edge Bundling Trunk | graph / network theory | missing |
| GN024 | Graph Contraction | graph / network theory | missing |
| GN025 | Line Graph Dual | graph / network theory | missing |
| CL001 | Conway Life Step | cellular automata | missing |
| CL002 | Elementary Rule 110 | cellular automata | missing |
| CL003 | Rule 30 Chaos Generator | cellular automata | missing |
| CL004 | Rule 90 Sierpinski | cellular automata | missing |
| CL005 | Totalistic Rule Code | cellular automata | missing |
| CL006 | Margolus Block Partition | cellular automata | missing |
| CL007 | Reversible CA Second Order | cellular automata | missing |
| CL008 | Larger Than Life Radius | cellular automata | missing |
| CL009 | Lenia Continuous Blob | cellular automata | missing |
| CL010 | Langton's Ant Highway | cellular automata | missing |
| CL011 | Brian's Brain Refractory | cellular automata | missing |
| CL012 | Wireworld Signal | cellular automata | missing |
| CL013 | Generations Decay Trail | cellular automata | missing |
| CL014 | Cyclic CA Spiral | cellular automata | missing |
| CL015 | Hodge Podge Wave | cellular automata | missing |
| CL016 | Sandpile Toppling | cellular automata | missing |
| CL017 | Majority Vote Smoothing | cellular automata | missing |
| CL018 | Voter Model Drift | cellular automata | missing |
| CL019 | Greenberg-Hastings Pulse | cellular automata | missing |
| CL020 | Self-Replicating Loop | cellular automata | missing |
| CL021 | Glider Emission | cellular automata | missing |
| CL022 | Garden of Eden Hole | cellular automata | missing |
| CL023 | Neighbourhood Shape Swap | cellular automata | missing |
| IT001 | Shannon Entropy Gauge | information theory | missing |
| IT002 | Huffman Compaction | information theory | missing |
| IT003 | Run Length Squash | information theory | missing |
| IT004 | Run Length Expand | information theory | missing |
| IT005 | Kolmogorov Simplify | information theory | missing |
| IT006 | Mutual Information Link | information theory | missing |
| IT007 | Channel Noise Corrupt | information theory | missing |
| IT008 | Hamming Parity Guard | information theory | missing |
| IT009 | Reed-Solomon Burst Repair | information theory | missing |
| IT010 | Error Detect Checksum | information theory | missing |
| IT011 | Rate-Distortion Trade | information theory | missing |
| IT012 | Cross-Entropy Surprise | information theory | missing |
| IT013 | KL Divergence Steer | information theory | missing |
| IT014 | Fisher Sensitivity | information theory | missing |
| IT015 | Arithmetic Coding Interval | information theory | missing |
| IT016 | Source Separation Unmix | information theory | missing |
| IT017 | Information Bottleneck | information theory | missing |
| IT018 | Maximum Entropy Spread | information theory | missing |
| IT019 | Perfect Hash Index | information theory | missing |
| IT020 | One-Time Pad Mask | information theory | missing |
| IT021 | Steganographic Hide | information theory | missing |
| CT001 | PID Correct | control theory | missing |
| CT002 | Bang-Bang Switch | control theory | missing |
| CT003 | Lead Compensator | control theory | missing |
| CT004 | Lag Compensator | control theory | missing |
| CT005 | Feedforward Anticipate | control theory | missing |
| CT006 | Integral Windup Clamp | control theory | missing |
| CT007 | Dead Zone | control theory | missing |
| CT008 | Backlash Slop | control theory | missing |
| CT009 | Saturation Actuator | control theory | missing |
| CT010 | Slew Rate Limit | control theory | missing |
| CT011 | Sliding Mode Chatter | control theory | missing |
| CT012 | Model Predictive Plan | control theory | missing |
| CT013 | Observer State Estimate | control theory | missing |
| CT014 | Adaptive Gain Schedule | control theory | missing |
| CT015 | Cascade Loop Nest | control theory | missing |
| CT016 | Smith Predictor Deadtime | control theory | missing |
| CT017 | Notch Disturbance Reject | control theory | missing |
| CT018 | Gain Margin Back-Off | control theory | missing |
| CT019 | Lyapunov Descent Guarantee | control theory | missing |
| CT020 | Zero-Order Hold Staircase | control theory | missing |
| CT021 | Dither Limit Cycle | control theory | missing |
| CT022 | Bode Roll-Off | control theory | missing |
| CT023 | Kill Switch Safe State | control theory | missing |
| GM001 | Nash Equilibrium Settle | game theory | missing |
| GM002 | Prisoner's Dilemma Round | game theory | missing |
| GM003 | Tit for Tat Mirror | game theory | missing |
| GM004 | Grim Trigger | game theory | missing |
| GM005 | Stag Hunt Coordination | game theory | missing |
| GM006 | Hawk Dove Contest | game theory | missing |
| GM007 | Evolutionarily Stable Mix | game theory | missing |
| GM008 | Replicator Dynamics | game theory | missing |
| GM009 | Minimax Cautious Move | game theory | missing |
| GM010 | Zero-Sum Contest | game theory | missing |
| GM011 | Auction Bid | game theory | missing |
| GM012 | Public Goods Pool | game theory | missing |
| GM013 | Tragedy of Commons Overgraze | game theory | missing |
| GM014 | Signalling Game Handshake | game theory | missing |
| GM015 | Cheap Talk Babble | game theory | missing |
| GM016 | Coalition Shapley Share | game theory | missing |
| GM017 | Bargaining Split | game theory | missing |
| GM018 | Matching Pennies Mixed | game theory | missing |
| GM019 | Pursuit Evasion Pairing | game theory | missing |
| GM020 | Mechanism Design Incentive | game theory | missing |
| GM021 | Reputation Ledger Score | game theory | missing |
| GM022 | Punishment Costly Sanction | game theory | missing |
| LT001 | Modus Ponens Chain | logic & type theory | missing |
| LT002 | Contrapositive Flip | logic & type theory | missing |
| LT003 | Negation Invert | logic & type theory | missing |
| LT004 | Belnap Four-Valued Tag | logic & type theory | missing |
| LT005 | Unification Match | logic & type theory | missing |
| LT006 | Resolution Clash | logic & type theory | missing |
| LT007 | Fixpoint Operator | logic & type theory | missing |
| LT008 | Lambda Abstraction Hole | logic & type theory | missing |
| LT009 | Beta Reduction Fill | logic & type theory | missing |
| LT010 | Type Check Reject | logic & type theory | missing |
| LT011 | Subtyping Coerce | logic & type theory | missing |
| LT012 | Dependent Type Shape | logic & type theory | missing |
| LT013 | Linear Resource Use Once | logic & type theory | missing |
| LT014 | Monad Sequencing | logic & type theory | missing |
| LT015 | Continuation Capture | logic & type theory | missing |
| LT016 | Pattern Match Branch | logic & type theory | missing |
| LT017 | Curry-Howard Proof Body | logic & type theory | missing |
| LT018 | Gödel Self-Reference | logic & type theory | missing |
| LT019 | Halting Probe Timeout | logic & type theory | missing |
| LT020 | Non-Monotonic Retract | logic & type theory | missing |
| LT021 | Fuzzy Membership Soften | logic & type theory | missing |
| LT022 | Modal Possibility Branch | logic & type theory | missing |
| CV001 | Hue Rotate | color science & visual design | missing |
| CV002 | Saturation Pump | color science & visual design | missing |
| CV003 | Complementary Flip | color science & visual design | missing |
| CV004 | Triadic Split | color science & visual design | missing |
| CV005 | Analogous Drift | color science & visual design | missing |
| CV006 | Gradient Ramp | color science & visual design | missing |
| CV007 | Radial Gradient Glow | color science & visual design | missing |
| CV008 | Value Contrast Edge | color science & visual design | missing |
| CV009 | Gamma Curve Warp | color science & visual design | missing |
| CV010 | Posterise Bands | color science & visual design | missing |
| CV011 | Colour Temperature Shift | color science & visual design | missing |
| CV012 | Iridescent Angle Shift | color science & visual design | missing |
| CV013 | Afterimage Complement Fade | color science & visual design | missing |
| CV014 | Simultaneous Contrast Pop | color science & visual design | missing |
| CV015 | Alpha Transparency Fade | color science & visual design | missing |
| CV016 | Additive Glow Blend | color science & visual design | missing |
| CV017 | Multiply Shadow Blend | color science & visual design | missing |
| CV018 | Golden Ratio Proportion | color science & visual design | missing |
| CV019 | Rule of Thirds Offset | color science & visual design | missing |
| CV020 | Negative Space Carve | color science & visual design | missing |
| CV021 | Rhythm Repetition Motif | color science & visual design | missing |
| CV022 | Emphasis Focal Accent | color science & visual design | missing |
| CV023 | Visual Weight Balance | color science & visual design | missing |
| CV024 | Optical Illusion Warp | color science & visual design | missing |
| CV025 | Chromatic Neighbour Bleed | color science & visual design | missing |
| MU001 | Tempo Accelerate | music & rhythm | missing |
| MU002 | Rubato Stretch | music & rhythm | missing |
| MU003 | Syncopation Offbeat | music & rhythm | missing |
| MU004 | Polyrhythm 3 Against 2 | music & rhythm | missing |
| MU005 | Euclidean Rhythm Spread | music & rhythm | missing |
| MU006 | Swing Shuffle | music & rhythm | missing |
| MU007 | Accelerando Ramp | music & rhythm | missing |
| MU008 | Ritardando Slow | music & rhythm | missing |
| MU009 | Crescendo Swell | music & rhythm | missing |
| MU010 | Diminuendo Fade | music & rhythm | missing |
| MU011 | Staccato Clip | music & rhythm | missing |
| MU012 | Legato Glide | music & rhythm | missing |
| MU013 | Arpeggio Sequence | music & rhythm | missing |
| MU014 | Harmonic Overtone Stack | music & rhythm | missing |
| MU015 | Consonance Lock | music & rhythm | missing |
| MU016 | Dissonance Beating | music & rhythm | missing |
| MU017 | Canon Delay Echo | music & rhythm | missing |
| MU018 | Fugue Voice Entry | music & rhythm | missing |
| MU019 | Retrograde Reverse | music & rhythm | missing |
| MU020 | Inversion Motif Flip | music & rhythm | missing |
| MU021 | Ostinato Loop | music & rhythm | missing |
| MU022 | Drone Pedal | music & rhythm | missing |
| MU023 | Call and Response | music & rhythm | missing |
| MU024 | Time Signature Meter Shift | music & rhythm | missing |
| MU025 | Pitch Quantise Scale | music & rhythm | missing |
| MU026 | Reverb Tail | music & rhythm | missing |
| TY001 | Kerning Tighten | typography / shape grammar | missing |
| TY002 | Serif Foot | typography / shape grammar | missing |
| TY003 | Sans Strip | typography / shape grammar | missing |
| TY004 | Stroke Contrast Modulate | typography / shape grammar | missing |
| TY005 | Counter Hollow | typography / shape grammar | missing |
| TY006 | Ligature Join | typography / shape grammar | missing |
| TY007 | Italic Slant | typography / shape grammar | missing |
| TY008 | Variable Weight Axis | typography / shape grammar | missing |
| TY009 | Optical Size Compensate | typography / shape grammar | missing |
| TY010 | Baseline Shift Offset | typography / shape grammar | missing |
| TY011 | Tracking Spread | typography / shape grammar | missing |
| TY012 | Ascender Reach | typography / shape grammar | missing |
| TY013 | Descender Drop | typography / shape grammar | missing |
| TY014 | Stencil Bridge Break | typography / shape grammar | missing |
| TY015 | Glyph Substitution | typography / shape grammar | missing |
| TY016 | Split Grammar Rewrite | typography / shape grammar | missing |
| TY017 | Subdivision Recursion | typography / shape grammar | missing |
| TY018 | Stroke Order Draw | typography / shape grammar | missing |
| TY019 | Outline Inline | typography / shape grammar | missing |
| TY020 | Blackletter Angular | typography / shape grammar | missing |
| TY021 | Ornament Flourish | typography / shape grammar | missing |
| TY022 | Dingbat Replace | typography / shape grammar | missing |
| OR001 | Valley Fold | origami / folding | missing |
| OR002 | Mountain Fold | origami / folding | missing |
| OR003 | Reverse Fold Tuck | origami / folding | missing |
| OR004 | Squash Fold Open | origami / folding | missing |
| OR005 | Petal Fold Lift | origami / folding | missing |
| OR006 | Rabbit Ear Pinch | origami / folding | missing |
| OR007 | Sink Fold Dent | origami / folding | missing |
| OR008 | Pleat Accordion | origami / folding | missing |
| OR009 | Crimp Step | origami / folding | missing |
| OR010 | Waterbomb Collapse | origami / folding | missing |
| OR011 | Miura Ori Compress | origami / folding | missing |
| OR012 | Kirigami Cut Expand | origami / folding | missing |
| OR013 | Twist Fold Tower | origami / folding | missing |
| OR014 | Bird Base Four Flaps | origami / folding | missing |
| OR015 | Flat-Foldable Check | origami / folding | missing |
| OR016 | Origami Unfold | origami / folding | missing |
| OR017 | Origami Refold | origami / folding | missing |
| OR018 | Tuck Pocket Lock | origami / folding | missing |
| OR019 | Curved Crease Saddle | origami / folding | missing |
| OR020 | Fractal Fold Recursion | origami / folding | missing |
| OR021 | Self-Folding Actuate | origami / folding | missing |
| OR022 | Fold Rotation Hinge | origami / folding | missing |
| OR023 | Box Pleat Corner | origami / folding | missing |
| MA001 | Elastic Stretch | materials science | missing |
| MA002 | Plastic Set | materials science | missing |
| MA003 | Work Hardening Stiffen | materials science | missing |
| MA004 | Fatigue Crack | materials science | missing |
| MA005 | Creep Slump | materials science | missing |
| MA006 | Brittle Shatter | materials science | missing |
| MA007 | Ductile Neck | materials science | missing |
| MA008 | Shape Memory Recall | materials science | missing |
| MA009 | Auxetic Expand | materials science | missing |
| MA010 | Foam Cell Porosity | materials science | missing |
| MA011 | Composite Layup | materials science | missing |
| MA012 | Sintering Fuse | materials science | missing |
| MA013 | Annealing Soften | materials science | missing |
| MA014 | Quenching Harden | materials science | missing |
| MA015 | Grain Boundary Seam | materials science | missing |
| MA016 | Dislocation Glide | materials science | missing |
| MA017 | Corrosion Pit | materials science | missing |
| MA018 | Piezo Voltage | materials science | missing |
| MA019 | Magnetostrictive Twitch | materials science | missing |
| MA020 | Self-Healing Seal | materials science | missing |
| MA021 | Weld Bond | materials science | missing |
| MA022 | Metamaterial Cell Tile | materials science | missing |
| MA023 | Viscoelastic Lag | materials science | missing |
| OB001 | Phase Through Contact | organic / bodily | missing |
| OB002 | Solidify Lock | organic / bodily | missing |
| OB003 | Phase Flicker | organic / bodily | missing |
| OB004 | Dematerialise Dissolve | organic / bodily | missing |
| OB005 | Rematerialise Coalesce | organic / bodily | missing |
| OB006 | Evaporate Wisp | organic / bodily | missing |
| OB007 | Condense Gather | organic / bodily | missing |
| OB008 | Explode Burst | organic / bodily | missing |
| OB009 | Implode Collapse | organic / bodily | missing |
| OB010 | Slide Glide | organic / bodily | missing |
| OB011 | Slip Lose Grip | organic / bodily | missing |
| OB012 | Hook Grapple | organic / bodily | missing |
| OB013 | Hug Embrace | organic / bodily | missing |
| OB014 | Engulf Wrap | organic / bodily | missing |
| OB015 | Expel Retch | organic / bodily | missing |
| OB016 | Regurgitate Offer | organic / bodily | missing |
| OB017 | Spike Extrude | organic / bodily | missing |
| OB018 | Spike Retract | organic / bodily | missing |
| OB019 | Swim Undulate | organic / bodily | missing |
| OB020 | Paddle Row | organic / bodily | missing |
| OB021 | Jet Propel | organic / bodily | missing |
| OB022 | Ooze Creep | organic / bodily | missing |
| OB023 | Bud Offshoot | organic / bodily | missing |
| OB024 | Pinch Off | organic / bodily | missing |
| OB025 | Latch On | organic / bodily | missing |
| OB026 | Latch Release | organic / bodily | missing |
| OB027 | Coil Spiral Up | organic / bodily | missing |
| OB028 | Uncoil Spring | organic / bodily | missing |
| OB029 | Wriggle | organic / bodily | missing |
| OB030 | Pulse Throb | organic / bodily | missing |
| OB031 | Shed Skin | organic / bodily | missing |
| OB032 | Swarm Flock | organic / bodily | missing |
| OB033 | Fuse Flesh | organic / bodily | missing |
| OB034 | Tear Rip | organic / bodily | missing |
| OB035 | Reach Pseudopod | organic / bodily | missing |
| OB036 | Retract Recoil | organic / bodily | missing |
| OB037 | Inflate Puff | organic / bodily | missing |
| OB038 | Deflate Sag | organic / bodily | missing |
| OB039 | Flatten Squash | organic / bodily | missing |
| OB040 | Bulge Swell | organic / bodily | missing |
| OB041 | Dimple Pit | organic / bodily | missing |
| OB042 | Pucker Purse | organic / bodily | missing |
| OB043 | Gape Open | organic / bodily | missing |
| OB044 | Gulp Swallow | organic / bodily | missing |
| OB045 | Bite Nip | organic / bodily | missing |
| OB046 | Chew Grind | organic / bodily | missing |
| OB047 | Lick Probe | organic / bodily | missing |
| OB048 | Tentacle Whip | organic / bodily | missing |
| OB049 | Flail Thrash | organic / bodily | missing |
| OB050 | Slither Glide | organic / bodily | missing |
| OB051 | Inchworm Crawl | organic / bodily | missing |
| OB052 | Hop Spring | organic / bodily | missing |
| OB053 | Pounce Lunge | organic / bodily | missing |
| OB054 | Burrow Dig | organic / bodily | missing |
| OB055 | Climb Cling | organic / bodily | missing |
| OB056 | Spin Silk Thread | organic / bodily | missing |
| OB057 | Secrete Slime Trail | organic / bodily | missing |
| OB058 | Drip Fall | organic / bodily | missing |
| OB059 | Weep Bleed | organic / bodily | missing |
| OB060 | Scab Seal | organic / bodily | missing |
| OB061 | Sprout Tendril | organic / bodily | missing |
| OB062 | Wither Shrivel | organic / bodily | missing |
| OB063 | Bloom Unfurl | organic / bodily | missing |
| OB064 | Curl Up Ball | organic / bodily | missing |
| OB065 | Flinch Recoil | organic / bodily | missing |
| OB066 | Startle Freeze | organic / bodily | missing |
| OB067 | Shiver Tremble | organic / bodily | missing |
| OB068 | Convulse Spasm | organic / bodily | missing |
| OB069 | Twitch | organic / bodily | missing |
| OB070 | Stretch Yawn | organic / bodily | missing |
| OB071 | Breathe Cycle | organic / bodily | missing |
| OB072 | Cough Burst | organic / bodily | missing |
| OB073 | Shove Push | organic / bodily | missing |
| OB074 | Drag Pull | organic / bodily | missing |
| OB075 | Carry Hoist | organic / bodily | missing |
| OB076 | Drop Release | organic / bodily | missing |
| OB077 | Throw Fling | organic / bodily | missing |
| OB078 | Catch Grab | organic / bodily | missing |
| OB079 | Squeeze Compress | organic / bodily | missing |
| OB080 | Stir Churn | organic / bodily | missing |
| OB081 | Knead Fold-Press | organic / bodily | missing |
| OB082 | Rub Chafe | organic / bodily | missing |
| OB083 | Peel Strip | organic / bodily | missing |
| OB084 | Zip Seam Close | organic / bodily | missing |
| OB085 | Unzip Open | organic / bodily | missing |
| OB086 | Tangle Snarl | organic / bodily | missing |
| OB087 | Weave Braid | organic / bodily | missing |
| OB088 | Graft Stitch | organic / bodily | missing |
| OB089 | Autotomy Drop Limb | organic / bodily | missing |
| OB090 | Digest Metabolise | organic / bodily | missing |
| OB091 | Excrete Waste | organic / bodily | missing |
| OB092 | Brood Gestate | organic / bodily | missing |
| OB093 | Birth Expel | organic / bodily | missing |
| OB094 | Nurse Feed | organic / bodily | missing |
| OB095 | Huddle Pack | organic / bodily | missing |
| OB096 | Disperse Scatter | organic / bodily | missing |
| OB097 | Mill Vortex Ring | organic / bodily | missing |
| OB098 | Trail Following | organic / bodily | missing |
| OB099 | Stampede Panic | organic / bodily | missing |
| OB100 | Aggregate Clump | organic / bodily | missing |
| OB101 | Peristaltic Squeeze | organic / bodily | missing |
| OB102 | Ciliate Row Beat | organic / bodily | missing |
| OB103 | Magnetise Align | organic / bodily | missing |
| OB104 | Chemotaxis Climb | organic / bodily | missing |
| OB105 | Phototaxis Turn | organic / bodily | missing |
| OB106 | Thigmotaxis Hug Wall | organic / bodily | missing |
| OB107 | Run and Tumble | organic / bodily | missing |
| OB108 | Metachronal Ripple | organic / bodily | missing |
| NE001 | Integrate and Fire Spike | neuroscience | missing |
| NE002 | Refractory Silence | neuroscience | missing |
| NE003 | STDP Timing Rule | neuroscience | missing |
| NE004 | Winner Take All | neuroscience | missing |
| NE005 | Population Vector Steer | neuroscience | missing |
| NE006 | Sensory Adaptation Habituate | neuroscience | missing |
| NE007 | Sensitisation Boost | neuroscience | missing |
| NE008 | Central Pattern Generator Gait | neuroscience | missing |
| NE009 | Reflex Arc Loop | neuroscience | missing |
| NE010 | Place Cell Anchor | neuroscience | missing |
| NE011 | Grid Cell Tiling | neuroscience | missing |
| NE012 | Lateral Geniculate Edge | neuroscience | missing |
| NE013 | Neuromodulator Mood | neuroscience | missing |
| NE014 | Dopamine Reward Surge | neuroscience | missing |
| NE015 | Sleep Replay Consolidate | neuroscience | missing |
| ST001 | Gaussian Jitter | probability & statistics | missing |
| ST002 | Heavy Tail Lévy Flight | probability & statistics | missing |
| ST003 | Poisson Spike Train | probability & statistics | missing |
| ST004 | Markov Hop | probability & statistics | missing |
| ST005 | Hidden Markov Mask | probability & statistics | missing |
| ST006 | Bayesian Update | probability & statistics | missing |
| ST007 | Thompson Sampling Pick | probability & statistics | missing |
| ST008 | Bootstrap Resample | probability & statistics | missing |
| ST009 | Regression to Mean | probability & statistics | missing |
| ST010 | Outlier Reject | probability & statistics | missing |
| ST011 | Moving Average Window | probability & statistics | missing |
| ST012 | Exponential Smoothing | probability & statistics | missing |
| ST013 | Central Limit Blur | probability & statistics | missing |
| ST014 | Copula Dependence Tie | probability & statistics | missing |
| ST015 | Monte Carlo Probe | probability & statistics | missing |
| AS001 | Orbital Resonance Lock | astronomy & cosmology | missing |
| AS002 | Tidal Lock | astronomy & cosmology | missing |
| AS003 | Tidal Stretch Spaghettify | astronomy & cosmology | missing |
| AS004 | Roche Limit Break-up | astronomy & cosmology | missing |
| AS005 | Accretion Disc Spiral | astronomy & cosmology | missing |
| AS006 | Event Horizon Trap | astronomy & cosmology | missing |
| AS007 | Hawking Evaporate | astronomy & cosmology | missing |
| AS008 | Gravitational Slingshot | astronomy & cosmology | missing |
| AS009 | Hubble Expansion Stretch | astronomy & cosmology | missing |
| AS010 | Supernova Core Bounce | astronomy & cosmology | missing |
| AS011 | Pulsar Beacon Sweep | astronomy & cosmology | missing |
| AS012 | Redshift Fade | astronomy & cosmology | missing |
| GE001 | Tectonic Subduct | geology & earth science | missing |
| GE002 | Fault Slip Quake | geology & earth science | missing |
| GE003 | Erosion Carve | geology & earth science | missing |
| GE004 | Sediment Deposit | geology & earth science | missing |
| GE005 | Stratified Bands | geology & earth science | missing |
| GE006 | Volcanic Vent Eruption | geology & earth science | missing |
| GE007 | Stalactite Drip Growth | geology & earth science | missing |
| GE008 | Avalanche Slump | geology & earth science | missing |
| GE009 | Dune Migration | geology & earth science | missing |
| GE010 | Geode Hollow Crystal | geology & earth science | missing |
| GE011 | Magma Convection Swirl | geology & earth science | missing |
| GE012 | Permafrost Heave | geology & earth science | missing |
| CG001 | Skeletal Rig Bend | computer graphics & animation | missing |
| CG002 | Skinning Blend Weights | computer graphics & animation | missing |
| CG003 | Inverse Kinematics Reach | computer graphics & animation | missing |
| CG004 | Morph Target Blend | computer graphics & animation | missing |
| CG005 | Subdivision Smooth Surface | computer graphics & animation | missing |
| CG006 | Displacement Noise Map | computer graphics & animation | missing |
| CG007 | Normal Map Bump | computer graphics & animation | missing |
| CG008 | Perlin Flow Field | computer graphics & animation | missing |
| CG009 | Voxel Block Quantise | computer graphics & animation | missing |
| CG010 | Metaball Merge | computer graphics & animation | missing |
| CG011 | Particle Emitter Plume | computer graphics & animation | missing |
| CG012 | Motion Blur Smear | computer graphics & animation | missing |
| CG013 | Squash and Stretch | computer graphics & animation | missing |
| CG014 | Anticipation Wind-Up | computer graphics & animation | missing |
| CG015 | Follow Through Overshoot | computer graphics & animation | missing |
| CG016 | Easing Curve Smoothstep | computer graphics & animation | missing |
| CR001 | Hash Avalanche Scramble | cryptography | missing |
| CR002 | Feistel Round Swap | cryptography | missing |
| CR003 | S-Box Substitute | cryptography | missing |
| CR004 | Diffie-Hellman Shared Secret | cryptography | missing |
| CR005 | Merkle Tree Seal | cryptography | missing |
| CR006 | Commit Reveal Lock | cryptography | missing |
| CR007 | Proof of Work Grind | cryptography | missing |
| CR008 | Zero-Knowledge Handshake | cryptography | missing |
| CR009 | Linear Feedback Shift Rotor | cryptography | missing |
| CR010 | Salt Diversify | cryptography | missing |

## Executable checks (825)

The spec marks every one `Not Yet`. ftl-lang does not implement them. Two overlap the L0 tests enough to be partial: the ledger residual test is not HW02, and it is not listed as a check id. No check id is done-verified.

| Id | Suite | Title | Status |
| --- | --- | --- | --- |
| RPT-1 | L1_BUTLIN14 | Recurrent processing | missing |
| RPT-2 | L1_BUTLIN14 | Organised, integrated perception | missing |
| GWT-1 | L1_BUTLIN14 | Specialist modules | missing |
| GWT-2 | L1_BUTLIN14 | Limited-capacity workspace | missing |
| GWT-3 | L1_BUTLIN14 | Global broadcast | missing |
| GWT-4 | L1_BUTLIN14 | State-dependent attention | missing |
| HOT-1 | L1_BUTLIN14 | Generative perception & reality monitoring | missing |
| HOT-2 | L1_BUTLIN14 | Higher-order meta-representations | missing |
| HOT-3 | L1_BUTLIN14 | Belief- & confidence-guided agency | missing |
| HOT-4 | L1_BUTLIN14 | Sparse & smooth quality space | missing |
| AST-1 | L1_BUTLIN14 | Attention schema | missing |
| PP-1 | L1_BUTLIN14 | Predictive processing | missing |
| AE-1 | L1_BUTLIN14 | Instrumental agency | missing |
| AE-2 | L1_BUTLIN14 | Embodied forward self-model | missing |
| F1 | L2_FRAMEWORKS10 | Creativity machine (Thaler) | missing |
| F2 | L2_FRAMEWORKS10 | Integrated Information Motivation / Forked-Snapshot PCI* | missing |
| F3 | L2_FRAMEWORKS10 | Active inference (Friston) | missing |
| F4 | L2_FRAMEWORKS10 | Attention Schema Theory (Graziano) | missing |
| F5 | L2_FRAMEWORKS10 | Oscillatory phase / traveling-wave routing | missing |
| F6 | L2_FRAMEWORKS10 | Unlimited Associative Learning (UAL, Ginsburg & Jablonka) | missing |
| F7 | L2_FRAMEWORKS10 | Sensorimotor contingency mastery (O'Regan & Noë) | missing |
| F8 | L2_FRAMEWORKS10 | Projective egocentric perspective (Rudrauf) | missing |
| F9 | L2_FRAMEWORKS10 | Conscious Turing Machine (Blum & Blum) | missing |
| F10 | L2_FRAMEWORKS10 | Butlin-14 Indicator Profile Scorecard | missing |
| CQM01 | L3_CQM25 | Heredity | missing |
| CQM02 | L3_CQM25 | Open-endedness | missing |
| CQM03 | L3_CQM25 | Ecological coupling | missing |
| CQM04 | L3_CQM25 | Adaptive morphology | missing |
| CQM05 | L3_CQM25 | Embodied thermodynamic consistency | missing |
| CQM06 | L3_CQM25 | Perceptual integration | missing |
| CQM07 | L3_CQM25 | Within-lifetime learning | missing |
| CQM08 | L3_CQM25 | Continual retention | missing |
| CQM09 | L3_CQM25 | Causal interoceptive model | missing |
| CQM10 | L3_CQM25 | Autonomous goal regulation | missing |
| CQM11 | L3_CQM25 | Multi-step planning | missing |
| CQM12 | L3_CQM25 | Compositional transfer | missing |
| CQM13 | L3_CQM25 | Metacognition | missing |
| CQM14 | L3_CQM25 | Costly signalling game | missing |
| CQM15 | L3_CQM25 | Autopoietic boundary | missing |
| CQM16 | L3_CQM25 | Proactive self-maintenance | missing |
| CQM17 | L3_CQM25 | Closed-loop homeostasis | missing |
| CQM18 | L3_CQM25 | Structural resilience | missing |
| CQM19 | L3_CQM25 | Recurrent persistence | missing |
| CQM20 | L3_CQM25 | Workspace broadcast | missing |
| CQM21 | L3_CQM25 | Non-circular integration | missing |
| CQM22 | L3_CQM25 | Common-currency valence | missing |
| CQM23 | L3_CQM25 | Substrate pluralism | missing |
| CQM24 | L3_CQM25 | Deterministic reproducibility | missing |
| CQM25 | L3_CQM25 | Competence-validated scale | missing |
| F-001 | L4_FREAK100 | Sparse expansion layer (granule-like) | missing |
| F-002 | L4_FREAK100 | Vector-symbolic binding (MAP) | missing |
| F-003 | L4_FREAK100 | Holographic reduced representations | missing |
| F-004 | L4_FREAK100 | Gamma-phase coincidence binding | missing |
| F-005 | L4_FREAK100 | Theta-gamma phase multiplexing | missing |
| F-006 | L4_FREAK100 | Shunting-inhibition XOR | missing |
| F-007 | L4_FREAK100 | Single-neuron dCaAP XOR | missing |
| F-008 | L4_FREAK100 | Gain-field coordinate transform | missing |
| F-009 | L4_FREAK100 | Sigma-pi dendritic branch clusters | missing |
| F-010 | L4_FREAK100 | Mixed-selectivity random reservoir | missing |
| F-011 | L4_FREAK100 | Low-rank tensor-product binding | missing |
| F-012 | L4_FREAK100 | Conjunctive CA3 place-cue cells | missing |
| F-013 | L4_FREAK100 | L5 burst-event multiplexing | missing |
| F-014 | L4_FREAK100 | Time-to-first-spike (TTFS) coding | missing |
| F-015 | L4_FREAK100 | Spiking LTC (sLTC) adaptive units | missing |
| F-016 | L4_FREAK100 | Bounded local multirate substepping | missing |
| F-017 | L4_FREAK100 | Population dither quantization smoothing | missing |
| F-018 | L4_FREAK100 | Hybrid graded + spike transmission | missing |
| F-019 | L4_FREAK100 | Liquid state machine (LSM) spiking pool | missing |
| F-020 | L4_FREAK100 | FORCE-stabilized echo-state readout | missing |
| F-021 | L4_FREAK100 | Polychronous axonal-delay groups | missing |
| F-022 | L4_FREAK100 | Resonate-and-fire damped oscillators | missing |
| F-023 | L4_FREAK100 | Precision-weighted predictive hierarchy | missing |
| F-024 | L4_FREAK100 | Precision-driven metacognitive opt-out | missing |
| F-025 | L4_FREAK100 | Interoceptive active inference | missing |
| F-026 | L4_FREAK100 | Urgency-gated expected free energy | missing |
| F-027 | L4_FREAK100 | Apical-minus-basal local error | missing |
| F-028 | L4_FREAK100 | Glucose time-to-collision (TTC) drive | missing |
| F-029 | L4_FREAK100 | Adaptive interoceptive precision gate | missing |
| F-030 | L4_FREAK100 | Integral-feedback glycemic clamp | missing |
| F-031 | L4_FREAK100 | Antithetic biomolecular integral motif | missing |
| F-032 | L4_FREAK100 | Three-timescale satiation cascade | missing |
| F-033 | L4_FREAK100 | Circadian & seasonal rheostasis | missing |
| F-034 | L4_FREAK100 | Workload organ hypertrophy/atrophy | missing |
| F-035 | L4_FREAK100 | Sub-lethal hormetic conditioning | missing |
| F-036 | L4_FREAK100 | Allostatic wear-and-tear integrator | missing |
| F-037 | L4_FREAK100 | Uncoupled thermogenic heat valve | missing |
| F-038 | L4_FREAK100 | Astrocyte glycogen-lactate buffer | missing |
| F-039 | L4_FREAK100 | Tripartite astrocyte Ca2+ LTP gate | missing |
| F-040 | L4_FREAK100 | Gap-junction glial working memory | missing |
| F-041 | L4_FREAK100 | Neuromodulator-gated specialist router | missing |
| F-042 | L4_FREAK100 | Locus-coeruleus (NE) gain reset | missing |
| F-043 | L4_FREAK100 | ACh expected vs NE unexpected uncertainty | missing |
| F-044 | L4_FREAK100 | Serotonergic temporal horizon scaling | missing |
| F-045 | L4_FREAK100 | Diffusive neuropeptide mood field | missing |
| F-046 | L4_FREAK100 | Size-scaled microglial NREM pruning | missing |
| F-047 | L4_FREAK100 | Size-scaled NREM SHY renormalization | missing |
| F-048 | L4_FREAK100 | Evolvable ABCD local Hebbian rule | missing |
| F-049 | L4_FREAK100 | Behavioral time-scale plasticity (BTSP) | missing |
| F-050 | L4_FREAK100 | Bounded sparse 3-factor eligibility | missing |
| F-051 | L4_FREAK100 | Symmetric e-prop spiking gradients | missing |
| F-052 | L4_FREAK100 | Sliding-threshold BCM homeostasis | missing |
| F-053 | L4_FREAK100 | Fan-in normalized UAL updates | missing |
| F-054 | L4_FREAK100 | Fusi multi-state cascade synapses | missing |
| F-055 | L4_FREAK100 | Keyed node-perturbation credit | missing |
| F-056 | L4_FREAK100 | Broadcast feedback alignment | missing |
| F-057 | L4_FREAK100 | Földiák Hebbian/anti-Hebbian whitening | missing |
| F-058 | L4_FREAK100 | Coordinate CPPN bauplan generator | missing |
| F-059 | L4_FREAK100 | Gene-regulatory-network (GRN) cleavage | missing |
| F-060 | L4_FREAK100 | Co-evolved regional plasticity rates | missing |
| F-061 | L4_FREAK100 | Store- & crowding-gated fecundity | missing |
| F-062 | L4_FREAK100 | Compensated First-Law maternal provisioning | missing |
| F-063 | L4_FREAK100 | Degenerate repertoire group selection | missing |
| F-064 | L4_FREAK100 | Genomic bottleneck innate motifs | missing |
| F-065 | L4_FREAK100 | Turing reaction-diffusion patterning | missing |
| F-066 | L4_FREAK100 | Gap-junction bioelectric shape memory | missing |
| F-067 | L4_FREAK100 | Decay-bounded famine epigenetics | missing |
| F-068 | L4_FREAK100 | Recorded QRNG / Philox entropy stream | missing |
| F-069 | L4_FREAK100 | State-dependent parametric weight noise | missing |
| F-070 | L4_FREAK100 | Heavy-tailed Lévy-walk search | missing |
| F-071 | L4_FREAK100 | Langevin membrane posterior sampling | missing |
| F-072 | L4_FREAK100 | Capped superposition option register | missing |
| F-073 | L4_FREAK100 | Chaotic itinerancy attractor hopping | missing |
| F-074 | L4_FREAK100 | Ising/Hopfield instinct relaxation | missing |
| F-075 | L4_FREAK100 | Subthreshold stochastic resonance | missing |
| F-076 | L4_FREAK100 | 12-Organ closed-loop sensorimotor brain | missing |
| F-077 | L4_FREAK100 | Predictor-residual metacognitive critic | missing |
| F-078 | L4_FREAK100 | Cerebellar forward-cancellation sidecar | missing |
| F-079 | L4_FREAK100 | Striatal D1/D2/STN action race gate | missing |
| F-080 | L4_FREAK100 | Parallel column reference-frame voting | missing |
| F-081 | L4_FREAK100 | Fast Workspace + slow reservoir shadow | missing |
| F-082 | L4_FREAK100 | Dual-hemisphere callosal consensus | missing |
| F-083 | L4_FREAK100 | Mushroom-body Kenyon valence sidecar | missing |
| F-084 | L4_FREAK100 | Octopus-inspired brachial arm autonomy | missing |
| F-085 | L4_FREAK100 | Algebraic VSA episodic hippocampus | missing |
| F-086 | L4_FREAK100 | Visceral-to-cortical gain hypernetwork | missing |
| F-087 | L4_FREAK100 | Decaying outer-product fast weights | missing |
| F-088 | L4_FREAK100 | Phase-coincidence spike routing | missing |
| F-089 | L4_FREAK100 | Modern continuous Hopfield settling | missing |
| F-090 | L4_FREAK100 | Tolman-Eichenbaum factorized map | missing |
| F-091 | L4_FREAK100 | Ephaptic local extracellular coupling | missing |
| F-092 | L4_FREAK100 | Capped dipole beat-frequency clock | missing |
| F-093 | L4_FREAK100 | Spine-neck electrical compartmentalization | missing |
| F-094 | L4_FREAK100 | Adaptive axonal conduction-delay tuning | missing |
| F-095 | L4_FREAK100 | PV+ gap-junction inhibitory syncytium | missing |
| F-096 | L4_FREAK100 | Homeostatic branching-ratio criticality | missing |
| F-097 | L4_FREAK100 | Synaptic tag-and-capture consolidation | missing |
| F-098 | L4_FREAK100 | Microbiome-vagal precursor coupling | missing |
| F-099 | L4_FREAK100 | Circadian-gated anabolic/catabolic plasticity | missing |
| F-100 | L4_FREAK100 | Morphology-as-inference soft remodeling | missing |
| LIFE-L001-A1 | L5_LIFE500 | Metabolism — Attr 1 | missing |
| LIFE-L001-A2 | L5_LIFE500 | Metabolism — Attr 2 | missing |
| LIFE-L001-A3 | L5_LIFE500 | Metabolism — Attr 3 | missing |
| LIFE-L001-A4 | L5_LIFE500 | Metabolism — Attr 4 | missing |
| LIFE-L001-A5 | L5_LIFE500 | Metabolism — Attr 5 | missing |
| LIFE-L002-A1 | L5_LIFE500 | Feeding / appetite — Attr 1 | missing |
| LIFE-L002-A2 | L5_LIFE500 | Feeding / appetite — Attr 2 | missing |
| LIFE-L002-A3 | L5_LIFE500 | Feeding / appetite — Attr 3 | missing |
| LIFE-L002-A4 | L5_LIFE500 | Feeding / appetite — Attr 4 | missing |
| LIFE-L002-A5 | L5_LIFE500 | Feeding / appetite — Attr 5 | missing |
| LIFE-L003-A1 | L5_LIFE500 | Digestion — Attr 1 | missing |
| LIFE-L003-A2 | L5_LIFE500 | Digestion — Attr 2 | missing |
| LIFE-L003-A3 | L5_LIFE500 | Digestion — Attr 3 | missing |
| LIFE-L003-A4 | L5_LIFE500 | Digestion — Attr 4 | missing |
| LIFE-L003-A5 | L5_LIFE500 | Digestion — Attr 5 | missing |
| LIFE-L004-A1 | L5_LIFE500 | Excretion / waste — Attr 1 | missing |
| LIFE-L004-A2 | L5_LIFE500 | Excretion / waste — Attr 2 | missing |
| LIFE-L004-A3 | L5_LIFE500 | Excretion / waste — Attr 3 | missing |
| LIFE-L004-A4 | L5_LIFE500 | Excretion / waste — Attr 4 | missing |
| LIFE-L004-A5 | L5_LIFE500 | Excretion / waste — Attr 5 | missing |
| LIFE-L005-A1 | L5_LIFE500 | Thermoregulation — Attr 1 | missing |
| LIFE-L005-A2 | L5_LIFE500 | Thermoregulation — Attr 2 | missing |
| LIFE-L005-A3 | L5_LIFE500 | Thermoregulation — Attr 3 | missing |
| LIFE-L005-A4 | L5_LIFE500 | Thermoregulation — Attr 4 | missing |
| LIFE-L005-A5 | L5_LIFE500 | Thermoregulation — Attr 5 | missing |
| LIFE-L006-A1 | L5_LIFE500 | Circulation — Attr 1 | missing |
| LIFE-L006-A2 | L5_LIFE500 | Circulation — Attr 2 | missing |
| LIFE-L006-A3 | L5_LIFE500 | Circulation — Attr 3 | missing |
| LIFE-L006-A4 | L5_LIFE500 | Circulation — Attr 4 | missing |
| LIFE-L006-A5 | L5_LIFE500 | Circulation — Attr 5 | missing |
| LIFE-L007-A1 | L5_LIFE500 | Respiration / gas exchange — Attr 1 | missing |
| LIFE-L007-A2 | L5_LIFE500 | Respiration / gas exchange — Attr 2 | missing |
| LIFE-L007-A3 | L5_LIFE500 | Respiration / gas exchange — Attr 3 | missing |
| LIFE-L007-A4 | L5_LIFE500 | Respiration / gas exchange — Attr 4 | missing |
| LIFE-L007-A5 | L5_LIFE500 | Respiration / gas exchange — Attr 5 | missing |
| LIFE-L008-A1 | L5_LIFE500 | Homeostasis — Attr 1 | missing |
| LIFE-L008-A2 | L5_LIFE500 | Homeostasis — Attr 2 | missing |
| LIFE-L008-A3 | L5_LIFE500 | Homeostasis — Attr 3 | missing |
| LIFE-L008-A4 | L5_LIFE500 | Homeostasis — Attr 4 | missing |
| LIFE-L008-A5 | L5_LIFE500 | Homeostasis — Attr 5 | missing |
| LIFE-L009-A1 | L5_LIFE500 | Allostasis / stress load — Attr 1 | missing |
| LIFE-L009-A2 | L5_LIFE500 | Allostasis / stress load — Attr 2 | missing |
| LIFE-L009-A3 | L5_LIFE500 | Allostasis / stress load — Attr 3 | missing |
| LIFE-L009-A4 | L5_LIFE500 | Allostasis / stress load — Attr 4 | missing |
| LIFE-L009-A5 | L5_LIFE500 | Allostasis / stress load — Attr 5 | missing |
| LIFE-L010-A1 | L5_LIFE500 | Injury / damage — Attr 1 | missing |
| LIFE-L010-A2 | L5_LIFE500 | Injury / damage — Attr 2 | missing |
| LIFE-L010-A3 | L5_LIFE500 | Injury / damage — Attr 3 | missing |
| LIFE-L010-A4 | L5_LIFE500 | Injury / damage — Attr 4 | missing |
| LIFE-L010-A5 | L5_LIFE500 | Injury / damage — Attr 5 | missing |
| LIFE-L011-A1 | L5_LIFE500 | Repair / healing — Attr 1 | missing |
| LIFE-L011-A2 | L5_LIFE500 | Repair / healing — Attr 2 | missing |
| LIFE-L011-A3 | L5_LIFE500 | Repair / healing — Attr 3 | missing |
| LIFE-L011-A4 | L5_LIFE500 | Repair / healing — Attr 4 | missing |
| LIFE-L011-A5 | L5_LIFE500 | Repair / healing — Attr 5 | missing |
| LIFE-L012-A1 | L5_LIFE500 | Immunity — Attr 1 | missing |
| LIFE-L012-A2 | L5_LIFE500 | Immunity — Attr 2 | missing |
| LIFE-L012-A3 | L5_LIFE500 | Immunity — Attr 3 | missing |
| LIFE-L012-A4 | L5_LIFE500 | Immunity — Attr 4 | missing |
| LIFE-L012-A5 | L5_LIFE500 | Immunity — Attr 5 | missing |
| LIFE-L013-A1 | L5_LIFE500 | Pain / nociception — Attr 1 | missing |
| LIFE-L013-A2 | L5_LIFE500 | Pain / nociception — Attr 2 | missing |
| LIFE-L013-A3 | L5_LIFE500 | Pain / nociception — Attr 3 | missing |
| LIFE-L013-A4 | L5_LIFE500 | Pain / nociception — Attr 4 | missing |
| LIFE-L013-A5 | L5_LIFE500 | Pain / nociception — Attr 5 | missing |
| LIFE-L014-A1 | L5_LIFE500 | Disease / dysregulation — Attr 1 | missing |
| LIFE-L014-A2 | L5_LIFE500 | Disease / dysregulation — Attr 2 | missing |
| LIFE-L014-A3 | L5_LIFE500 | Disease / dysregulation — Attr 3 | missing |
| LIFE-L014-A4 | L5_LIFE500 | Disease / dysregulation — Attr 4 | missing |
| LIFE-L014-A5 | L5_LIFE500 | Disease / dysregulation — Attr 5 | missing |
| LIFE-L015-A1 | L5_LIFE500 | Ageing / senescence — Attr 1 | missing |
| LIFE-L015-A2 | L5_LIFE500 | Ageing / senescence — Attr 2 | missing |
| LIFE-L015-A3 | L5_LIFE500 | Ageing / senescence — Attr 3 | missing |
| LIFE-L015-A4 | L5_LIFE500 | Ageing / senescence — Attr 4 | missing |
| LIFE-L015-A5 | L5_LIFE500 | Ageing / senescence — Attr 5 | missing |
| LIFE-L016-A1 | L5_LIFE500 | Death — Attr 1 | missing |
| LIFE-L016-A2 | L5_LIFE500 | Death — Attr 2 | missing |
| LIFE-L016-A3 | L5_LIFE500 | Death — Attr 3 | missing |
| LIFE-L016-A4 | L5_LIFE500 | Death — Attr 4 | missing |
| LIFE-L016-A5 | L5_LIFE500 | Death — Attr 5 | missing |
| LIFE-L017-A1 | L5_LIFE500 | Decay / decomposition — Attr 1 | missing |
| LIFE-L017-A2 | L5_LIFE500 | Decay / decomposition — Attr 2 | missing |
| LIFE-L017-A3 | L5_LIFE500 | Decay / decomposition — Attr 3 | missing |
| LIFE-L017-A4 | L5_LIFE500 | Decay / decomposition — Attr 4 | missing |
| LIFE-L017-A5 | L5_LIFE500 | Decay / decomposition — Attr 5 | missing |
| LIFE-L018-A1 | L5_LIFE500 | Toxicity — Attr 1 | missing |
| LIFE-L018-A2 | L5_LIFE500 | Toxicity — Attr 2 | missing |
| LIFE-L018-A3 | L5_LIFE500 | Toxicity — Attr 3 | missing |
| LIFE-L018-A4 | L5_LIFE500 | Toxicity — Attr 4 | missing |
| LIFE-L018-A5 | L5_LIFE500 | Toxicity — Attr 5 | missing |
| LIFE-L019-A1 | L5_LIFE500 | Viability monitoring — Attr 1 | missing |
| LIFE-L019-A2 | L5_LIFE500 | Viability monitoring — Attr 2 | missing |
| LIFE-L019-A3 | L5_LIFE500 | Viability monitoring — Attr 3 | missing |
| LIFE-L019-A4 | L5_LIFE500 | Viability monitoring — Attr 4 | missing |
| LIFE-L019-A5 | L5_LIFE500 | Viability monitoring — Attr 5 | missing |
| LIFE-L020-A1 | L5_LIFE500 | Circadian clock — Attr 1 | missing |
| LIFE-L020-A2 | L5_LIFE500 | Circadian clock — Attr 2 | missing |
| LIFE-L020-A3 | L5_LIFE500 | Circadian clock — Attr 3 | missing |
| LIFE-L020-A4 | L5_LIFE500 | Circadian clock — Attr 4 | missing |
| LIFE-L020-A5 | L5_LIFE500 | Circadian clock — Attr 5 | missing |
| LIFE-L021-A1 | L5_LIFE500 | Sleep — Attr 1 | missing |
| LIFE-L021-A2 | L5_LIFE500 | Sleep — Attr 2 | missing |
| LIFE-L021-A3 | L5_LIFE500 | Sleep — Attr 3 | missing |
| LIFE-L021-A4 | L5_LIFE500 | Sleep — Attr 4 | missing |
| LIFE-L021-A5 | L5_LIFE500 | Sleep — Attr 5 | missing |
| LIFE-L022-A1 | L5_LIFE500 | Dreaming — Attr 1 | missing |
| LIFE-L022-A2 | L5_LIFE500 | Dreaming — Attr 2 | missing |
| LIFE-L022-A3 | L5_LIFE500 | Dreaming — Attr 3 | missing |
| LIFE-L022-A4 | L5_LIFE500 | Dreaming — Attr 4 | missing |
| LIFE-L022-A5 | L5_LIFE500 | Dreaming — Attr 5 | missing |
| LIFE-L023-A1 | L5_LIFE500 | Synaptic downscaling — Attr 1 | missing |
| LIFE-L023-A2 | L5_LIFE500 | Synaptic downscaling — Attr 2 | missing |
| LIFE-L023-A3 | L5_LIFE500 | Synaptic downscaling — Attr 3 | missing |
| LIFE-L023-A4 | L5_LIFE500 | Synaptic downscaling — Attr 4 | missing |
| LIFE-L023-A5 | L5_LIFE500 | Synaptic downscaling — Attr 5 | missing |
| LIFE-L024-A1 | L5_LIFE500 | Ultradian / interval timing — Attr 1 | missing |
| LIFE-L024-A2 | L5_LIFE500 | Ultradian / interval timing — Attr 2 | missing |
| LIFE-L024-A3 | L5_LIFE500 | Ultradian / interval timing — Attr 3 | missing |
| LIFE-L024-A4 | L5_LIFE500 | Ultradian / interval timing — Attr 4 | missing |
| LIFE-L024-A5 | L5_LIFE500 | Ultradian / interval timing — Attr 5 | missing |
| LIFE-L025-A1 | L5_LIFE500 | Body schema — Attr 1 | missing |
| LIFE-L025-A2 | L5_LIFE500 | Body schema — Attr 2 | missing |
| LIFE-L025-A3 | L5_LIFE500 | Body schema — Attr 3 | missing |
| LIFE-L025-A4 | L5_LIFE500 | Body schema — Attr 4 | missing |
| LIFE-L025-A5 | L5_LIFE500 | Body schema — Attr 5 | missing |
| LIFE-L026-A1 | L5_LIFE500 | Locomotion — Attr 1 | missing |
| LIFE-L026-A2 | L5_LIFE500 | Locomotion — Attr 2 | missing |
| LIFE-L026-A3 | L5_LIFE500 | Locomotion — Attr 3 | missing |
| LIFE-L026-A4 | L5_LIFE500 | Locomotion — Attr 4 | missing |
| LIFE-L026-A5 | L5_LIFE500 | Locomotion — Attr 5 | missing |
| LIFE-L027-A1 | L5_LIFE500 | Peripheral limb ganglia — Attr 1 | missing |
| LIFE-L027-A2 | L5_LIFE500 | Peripheral limb ganglia — Attr 2 | missing |
| LIFE-L027-A3 | L5_LIFE500 | Peripheral limb ganglia — Attr 3 | missing |
| LIFE-L027-A4 | L5_LIFE500 | Peripheral limb ganglia — Attr 4 | missing |
| LIFE-L027-A5 | L5_LIFE500 | Peripheral limb ganglia — Attr 5 | missing |
| LIFE-L028-A1 | L5_LIFE500 | Manipulation / appendages — Attr 1 | missing |
| LIFE-L028-A2 | L5_LIFE500 | Manipulation / appendages — Attr 2 | missing |
| LIFE-L028-A3 | L5_LIFE500 | Manipulation / appendages — Attr 3 | missing |
| LIFE-L028-A4 | L5_LIFE500 | Manipulation / appendages — Attr 4 | missing |
| LIFE-L028-A5 | L5_LIFE500 | Manipulation / appendages — Attr 5 | missing |
| LIFE-L029-A1 | L5_LIFE500 | Eyes / active vision — Attr 1 | missing |
| LIFE-L029-A2 | L5_LIFE500 | Eyes / active vision — Attr 2 | missing |
| LIFE-L029-A3 | L5_LIFE500 | Eyes / active vision — Attr 3 | missing |
| LIFE-L029-A4 | L5_LIFE500 | Eyes / active vision — Attr 4 | missing |
| LIFE-L029-A5 | L5_LIFE500 | Eyes / active vision — Attr 5 | missing |
| LIFE-L030-A1 | L5_LIFE500 | Morphing / variable geometry — Attr 1 | missing |
| LIFE-L030-A2 | L5_LIFE500 | Morphing / variable geometry — Attr 2 | missing |
| LIFE-L030-A3 | L5_LIFE500 | Morphing / variable geometry — Attr 3 | missing |
| LIFE-L030-A4 | L5_LIFE500 | Morphing / variable geometry — Attr 4 | missing |
| LIFE-L030-A5 | L5_LIFE500 | Morphing / variable geometry — Attr 5 | missing |
| LIFE-L031-A1 | L5_LIFE500 | Camouflage & signaling skin — Attr 1 | missing |
| LIFE-L031-A2 | L5_LIFE500 | Camouflage & signaling skin — Attr 2 | missing |
| LIFE-L031-A3 | L5_LIFE500 | Camouflage & signaling skin — Attr 3 | missing |
| LIFE-L031-A4 | L5_LIFE500 | Camouflage & signaling skin — Attr 4 | missing |
| LIFE-L031-A5 | L5_LIFE500 | Camouflage & signaling skin — Attr 5 | missing |
| LIFE-L032-A1 | L5_LIFE500 | Ontogenetic growth — Attr 1 | missing |
| LIFE-L032-A2 | L5_LIFE500 | Ontogenetic growth — Attr 2 | missing |
| LIFE-L032-A3 | L5_LIFE500 | Ontogenetic growth — Attr 3 | missing |
| LIFE-L032-A4 | L5_LIFE500 | Ontogenetic growth — Attr 4 | missing |
| LIFE-L032-A5 | L5_LIFE500 | Ontogenetic growth — Attr 5 | missing |
| LIFE-L033-A1 | L5_LIFE500 | Continuum skin / boundary — Attr 1 | missing |
| LIFE-L033-A2 | L5_LIFE500 | Continuum skin / boundary — Attr 2 | missing |
| LIFE-L033-A3 | L5_LIFE500 | Continuum skin / boundary — Attr 3 | missing |
| LIFE-L033-A4 | L5_LIFE500 | Continuum skin / boundary — Attr 4 | missing |
| LIFE-L033-A5 | L5_LIFE500 | Continuum skin / boundary — Attr 5 | missing |
| LIFE-L034-A1 | L5_LIFE500 | Unified sensory bus — Attr 1 | missing |
| LIFE-L034-A2 | L5_LIFE500 | Unified sensory bus — Attr 2 | missing |
| LIFE-L034-A3 | L5_LIFE500 | Unified sensory bus — Attr 3 | missing |
| LIFE-L034-A4 | L5_LIFE500 | Unified sensory bus — Attr 4 | missing |
| LIFE-L034-A5 | L5_LIFE500 | Unified sensory bus — Attr 5 | missing |
| LIFE-L035-A1 | L5_LIFE500 | Interoception — Attr 1 | missing |
| LIFE-L035-A2 | L5_LIFE500 | Interoception — Attr 2 | missing |
| LIFE-L035-A3 | L5_LIFE500 | Interoception — Attr 3 | missing |
| LIFE-L035-A4 | L5_LIFE500 | Interoception — Attr 4 | missing |
| LIFE-L035-A5 | L5_LIFE500 | Interoception — Attr 5 | missing |
| LIFE-L036-A1 | L5_LIFE500 | Chemosense / olfaction — Attr 1 | missing |
| LIFE-L036-A2 | L5_LIFE500 | Chemosense / olfaction — Attr 2 | missing |
| LIFE-L036-A3 | L5_LIFE500 | Chemosense / olfaction — Attr 3 | missing |
| LIFE-L036-A4 | L5_LIFE500 | Chemosense / olfaction — Attr 4 | missing |
| LIFE-L036-A5 | L5_LIFE500 | Chemosense / olfaction — Attr 5 | missing |
| LIFE-L037-A1 | L5_LIFE500 | Audition & vibrations — Attr 1 | missing |
| LIFE-L037-A2 | L5_LIFE500 | Audition & vibrations — Attr 2 | missing |
| LIFE-L037-A3 | L5_LIFE500 | Audition & vibrations — Attr 3 | missing |
| LIFE-L037-A4 | L5_LIFE500 | Audition & vibrations — Attr 4 | missing |
| LIFE-L037-A5 | L5_LIFE500 | Audition & vibrations — Attr 5 | missing |
| LIFE-L038-A1 | L5_LIFE500 | Touch & proprioception — Attr 1 | missing |
| LIFE-L038-A2 | L5_LIFE500 | Touch & proprioception — Attr 2 | missing |
| LIFE-L038-A3 | L5_LIFE500 | Touch & proprioception — Attr 3 | missing |
| LIFE-L038-A4 | L5_LIFE500 | Touch & proprioception — Attr 4 | missing |
| LIFE-L038-A5 | L5_LIFE500 | Touch & proprioception — Attr 5 | missing |
| LIFE-L039-A1 | L5_LIFE500 | Electro- & magnetoreception — Attr 1 | missing |
| LIFE-L039-A2 | L5_LIFE500 | Electro- & magnetoreception — Attr 2 | missing |
| LIFE-L039-A3 | L5_LIFE500 | Electro- & magnetoreception — Attr 3 | missing |
| LIFE-L039-A4 | L5_LIFE500 | Electro- & magnetoreception — Attr 4 | missing |
| LIFE-L039-A5 | L5_LIFE500 | Electro- & magnetoreception — Attr 5 | missing |
| LIFE-L040-A1 | L5_LIFE500 | Quantum-inspired internal sense — Attr 1 | missing |
| LIFE-L040-A2 | L5_LIFE500 | Quantum-inspired internal sense — Attr 2 | missing |
| LIFE-L040-A3 | L5_LIFE500 | Quantum-inspired internal sense — Attr 3 | missing |
| LIFE-L040-A4 | L5_LIFE500 | Quantum-inspired internal sense — Attr 4 | missing |
| LIFE-L040-A5 | L5_LIFE500 | Quantum-inspired internal sense — Attr 5 | missing |
| LIFE-L041-A1 | L5_LIFE500 | Replayable substrate transducers — Attr 1 | missing |
| LIFE-L041-A2 | L5_LIFE500 | Replayable substrate transducers — Attr 2 | missing |
| LIFE-L041-A3 | L5_LIFE500 | Replayable substrate transducers — Attr 3 | missing |
| LIFE-L041-A4 | L5_LIFE500 | Replayable substrate transducers — Attr 4 | missing |
| LIFE-L041-A5 | L5_LIFE500 | Replayable substrate transducers — Attr 5 | missing |
| LIFE-L042-A1 | L5_LIFE500 | Long-range attenuated field sense — Attr 1 | missing |
| LIFE-L042-A2 | L5_LIFE500 | Long-range attenuated field sense — Attr 2 | missing |
| LIFE-L042-A3 | L5_LIFE500 | Long-range attenuated field sense — Attr 3 | missing |
| LIFE-L042-A4 | L5_LIFE500 | Long-range attenuated field sense — Attr 4 | missing |
| LIFE-L042-A5 | L5_LIFE500 | Long-range attenuated field sense — Attr 5 | missing |
| LIFE-L043-A1 | L5_LIFE500 | Bioelectric / acoustic social link — Attr 1 | missing |
| LIFE-L043-A2 | L5_LIFE500 | Bioelectric / acoustic social link — Attr 2 | missing |
| LIFE-L043-A3 | L5_LIFE500 | Bioelectric / acoustic social link — Attr 3 | missing |
| LIFE-L043-A4 | L5_LIFE500 | Bioelectric / acoustic social link — Attr 4 | missing |
| LIFE-L043-A5 | L5_LIFE500 | Bioelectric / acoustic social link — Attr 5 | missing |
| LIFE-L044-A1 | L5_LIFE500 | Spiking cortical sheet — Attr 1 | missing |
| LIFE-L044-A2 | L5_LIFE500 | Spiking cortical sheet — Attr 2 | missing |
| LIFE-L044-A3 | L5_LIFE500 | Spiking cortical sheet — Attr 3 | missing |
| LIFE-L044-A4 | L5_LIFE500 | Spiking cortical sheet — Attr 4 | missing |
| LIFE-L044-A5 | L5_LIFE500 | Spiking cortical sheet — Attr 5 | missing |
| LIFE-L045-A1 | L5_LIFE500 | Thalamic gating hub — Attr 1 | missing |
| LIFE-L045-A2 | L5_LIFE500 | Thalamic gating hub — Attr 2 | missing |
| LIFE-L045-A3 | L5_LIFE500 | Thalamic gating hub — Attr 3 | missing |
| LIFE-L045-A4 | L5_LIFE500 | Thalamic gating hub — Attr 4 | missing |
| LIFE-L045-A5 | L5_LIFE500 | Thalamic gating hub — Attr 5 | missing |
| LIFE-L046-A1 | L5_LIFE500 | Basal-ganglia action gate — Attr 1 | missing |
| LIFE-L046-A2 | L5_LIFE500 | Basal-ganglia action gate — Attr 2 | missing |
| LIFE-L046-A3 | L5_LIFE500 | Basal-ganglia action gate — Attr 3 | missing |
| LIFE-L046-A4 | L5_LIFE500 | Basal-ganglia action gate — Attr 4 | missing |
| LIFE-L046-A5 | L5_LIFE500 | Basal-ganglia action gate — Attr 5 | missing |
| LIFE-L047-A1 | L5_LIFE500 | Hippocampal episodic system — Attr 1 | missing |
| LIFE-L047-A2 | L5_LIFE500 | Hippocampal episodic system — Attr 2 | missing |
| LIFE-L047-A3 | L5_LIFE500 | Hippocampal episodic system — Attr 3 | missing |
| LIFE-L047-A4 | L5_LIFE500 | Hippocampal episodic system — Attr 4 | missing |
| LIFE-L047-A5 | L5_LIFE500 | Hippocampal episodic system — Attr 5 | missing |
| LIFE-L048-A1 | L5_LIFE500 | 7-Channel neuromodulation — Attr 1 | missing |
| LIFE-L048-A2 | L5_LIFE500 | 7-Channel neuromodulation — Attr 2 | missing |
| LIFE-L048-A3 | L5_LIFE500 | 7-Channel neuromodulation — Attr 3 | missing |
| LIFE-L048-A4 | L5_LIFE500 | 7-Channel neuromodulation — Attr 4 | missing |
| LIFE-L048-A5 | L5_LIFE500 | 7-Channel neuromodulation — Attr 5 | missing |
| LIFE-L049-A1 | L5_LIFE500 | Biophysical cell diversity — Attr 1 | missing |
| LIFE-L049-A2 | L5_LIFE500 | Biophysical cell diversity — Attr 2 | missing |
| LIFE-L049-A3 | L5_LIFE500 | Biophysical cell diversity — Attr 3 | missing |
| LIFE-L049-A4 | L5_LIFE500 | Biophysical cell diversity — Attr 4 | missing |
| LIFE-L049-A5 | L5_LIFE500 | Biophysical cell diversity — Attr 5 | missing |
| LIFE-L050-A1 | L5_LIFE500 | Glial-vascular support — Attr 1 | missing |
| LIFE-L050-A2 | L5_LIFE500 | Glial-vascular support — Attr 2 | missing |
| LIFE-L050-A3 | L5_LIFE500 | Glial-vascular support — Attr 3 | missing |
| LIFE-L050-A4 | L5_LIFE500 | Glial-vascular support — Attr 4 | missing |
| LIFE-L050-A5 | L5_LIFE500 | Glial-vascular support — Attr 5 | missing |
| LIFE-L051-A1 | L5_LIFE500 | Multi-timescale plasticity — Attr 1 | missing |
| LIFE-L051-A2 | L5_LIFE500 | Multi-timescale plasticity — Attr 2 | missing |
| LIFE-L051-A3 | L5_LIFE500 | Multi-timescale plasticity — Attr 3 | missing |
| LIFE-L051-A4 | L5_LIFE500 | Multi-timescale plasticity — Attr 4 | missing |
| LIFE-L051-A5 | L5_LIFE500 | Multi-timescale plasticity — Attr 5 | missing |
| LIFE-L052-A1 | L5_LIFE500 | Multi-tier brain scaling — Attr 1 | missing |
| LIFE-L052-A2 | L5_LIFE500 | Multi-tier brain scaling — Attr 2 | missing |
| LIFE-L052-A3 | L5_LIFE500 | Multi-tier brain scaling — Attr 3 | missing |
| LIFE-L052-A4 | L5_LIFE500 | Multi-tier brain scaling — Attr 4 | missing |
| LIFE-L052-A5 | L5_LIFE500 | Multi-tier brain scaling — Attr 5 | missing |
| LIFE-L053-A1 | L5_LIFE500 | Decentralized ganglia — Attr 1 | missing |
| LIFE-L053-A2 | L5_LIFE500 | Decentralized ganglia — Attr 2 | missing |
| LIFE-L053-A3 | L5_LIFE500 | Decentralized ganglia — Attr 3 | missing |
| LIFE-L053-A4 | L5_LIFE500 | Decentralized ganglia — Attr 4 | missing |
| LIFE-L053-A5 | L5_LIFE500 | Decentralized ganglia — Attr 5 | missing |
| LIFE-L054-A1 | L5_LIFE500 | Generative world model — Attr 1 | missing |
| LIFE-L054-A2 | L5_LIFE500 | Generative world model — Attr 2 | missing |
| LIFE-L054-A3 | L5_LIFE500 | Generative world model — Attr 3 | missing |
| LIFE-L054-A4 | L5_LIFE500 | Generative world model — Attr 4 | missing |
| LIFE-L054-A5 | L5_LIFE500 | Generative world model — Attr 5 | missing |
| LIFE-L055-A1 | L5_LIFE500 | Global workspace — Attr 1 | missing |
| LIFE-L055-A2 | L5_LIFE500 | Global workspace — Attr 2 | missing |
| LIFE-L055-A3 | L5_LIFE500 | Global workspace — Attr 3 | missing |
| LIFE-L055-A4 | L5_LIFE500 | Global workspace — Attr 4 | missing |
| LIFE-L055-A5 | L5_LIFE500 | Global workspace — Attr 5 | missing |
| LIFE-L056-A1 | L5_LIFE500 | Selective attention — Attr 1 | missing |
| LIFE-L056-A2 | L5_LIFE500 | Selective attention — Attr 2 | missing |
| LIFE-L056-A3 | L5_LIFE500 | Selective attention — Attr 3 | missing |
| LIFE-L056-A4 | L5_LIFE500 | Selective attention — Attr 4 | missing |
| LIFE-L056-A5 | L5_LIFE500 | Selective attention — Attr 5 | missing |
| LIFE-L057-A1 | L5_LIFE500 | Metacognition — Attr 1 | missing |
| LIFE-L057-A2 | L5_LIFE500 | Metacognition — Attr 2 | missing |
| LIFE-L057-A3 | L5_LIFE500 | Metacognition — Attr 3 | missing |
| LIFE-L057-A4 | L5_LIFE500 | Metacognition — Attr 4 | missing |
| LIFE-L057-A5 | L5_LIFE500 | Metacognition — Attr 5 | missing |
| LIFE-L058-A1 | L5_LIFE500 | Decision & policy search — Attr 1 | missing |
| LIFE-L058-A2 | L5_LIFE500 | Decision & policy search — Attr 2 | missing |
| LIFE-L058-A3 | L5_LIFE500 | Decision & policy search — Attr 3 | missing |
| LIFE-L058-A4 | L5_LIFE500 | Decision & policy search — Attr 4 | missing |
| LIFE-L058-A5 | L5_LIFE500 | Decision & policy search — Attr 5 | missing |
| LIFE-L059-A1 | L5_LIFE500 | Curiosity & exploration — Attr 1 | missing |
| LIFE-L059-A2 | L5_LIFE500 | Curiosity & exploration — Attr 2 | missing |
| LIFE-L059-A3 | L5_LIFE500 | Curiosity & exploration — Attr 3 | missing |
| LIFE-L059-A4 | L5_LIFE500 | Curiosity & exploration — Attr 4 | missing |
| LIFE-L059-A5 | L5_LIFE500 | Curiosity & exploration — Attr 5 | missing |
| LIFE-L060-A1 | L5_LIFE500 | Embodied self-model — Attr 1 | missing |
| LIFE-L060-A2 | L5_LIFE500 | Embodied self-model — Attr 2 | missing |
| LIFE-L060-A3 | L5_LIFE500 | Embodied self-model — Attr 3 | missing |
| LIFE-L060-A4 | L5_LIFE500 | Embodied self-model — Attr 4 | missing |
| LIFE-L060-A5 | L5_LIFE500 | Embodied self-model — Attr 5 | missing |
| LIFE-L061-A1 | L5_LIFE500 | In-world regime inference — Attr 1 | missing |
| LIFE-L061-A2 | L5_LIFE500 | In-world regime inference — Attr 2 | missing |
| LIFE-L061-A3 | L5_LIFE500 | In-world regime inference — Attr 3 | missing |
| LIFE-L061-A4 | L5_LIFE500 | In-world regime inference — Attr 4 | missing |
| LIFE-L061-A5 | L5_LIFE500 | In-world regime inference — Attr 5 | missing |
| LIFE-L062-A1 | L5_LIFE500 | Latent state geometry — Attr 1 | missing |
| LIFE-L062-A2 | L5_LIFE500 | Latent state geometry — Attr 2 | missing |
| LIFE-L062-A3 | L5_LIFE500 | Latent state geometry — Attr 3 | missing |
| LIFE-L062-A4 | L5_LIFE500 | Latent state geometry — Attr 4 | missing |
| LIFE-L062-A5 | L5_LIFE500 | Latent state geometry — Attr 5 | missing |
| LIFE-L063-A1 | L5_LIFE500 | Imagination & recombination — Attr 1 | missing |
| LIFE-L063-A2 | L5_LIFE500 | Imagination & recombination — Attr 2 | missing |
| LIFE-L063-A3 | L5_LIFE500 | Imagination & recombination — Attr 3 | missing |
| LIFE-L063-A4 | L5_LIFE500 | Imagination & recombination — Attr 4 | missing |
| LIFE-L063-A5 | L5_LIFE500 | Imagination & recombination — Attr 5 | missing |
| LIFE-L064-A1 | L5_LIFE500 | Associative learning — Attr 1 | missing |
| LIFE-L064-A2 | L5_LIFE500 | Associative learning — Attr 2 | missing |
| LIFE-L064-A3 | L5_LIFE500 | Associative learning — Attr 3 | missing |
| LIFE-L064-A4 | L5_LIFE500 | Associative learning — Attr 4 | missing |
| LIFE-L064-A5 | L5_LIFE500 | Associative learning — Attr 5 | missing |
| LIFE-L065-A1 | L5_LIFE500 | Working memory — Attr 1 | missing |
| LIFE-L065-A2 | L5_LIFE500 | Working memory — Attr 2 | missing |
| LIFE-L065-A3 | L5_LIFE500 | Working memory — Attr 3 | missing |
| LIFE-L065-A4 | L5_LIFE500 | Working memory — Attr 4 | missing |
| LIFE-L065-A5 | L5_LIFE500 | Working memory — Attr 5 | missing |
| LIFE-L066-A1 | L5_LIFE500 | Causal agency — Attr 1 | missing |
| LIFE-L066-A2 | L5_LIFE500 | Causal agency — Attr 2 | missing |
| LIFE-L066-A3 | L5_LIFE500 | Causal agency — Attr 3 | missing |
| LIFE-L066-A4 | L5_LIFE500 | Causal agency — Attr 4 | missing |
| LIFE-L066-A5 | L5_LIFE500 | Causal agency — Attr 5 | missing |
| LIFE-L067-A1 | L5_LIFE500 | Non-linguistic communication — Attr 1 | missing |
| LIFE-L067-A2 | L5_LIFE500 | Non-linguistic communication — Attr 2 | missing |
| LIFE-L067-A3 | L5_LIFE500 | Non-linguistic communication — Attr 3 | missing |
| LIFE-L067-A4 | L5_LIFE500 | Non-linguistic communication — Attr 4 | missing |
| LIFE-L067-A5 | L5_LIFE500 | Non-linguistic communication — Attr 5 | missing |
| LIFE-L068-A1 | L5_LIFE500 | Spatial cognition — Attr 1 | missing |
| LIFE-L068-A2 | L5_LIFE500 | Spatial cognition — Attr 2 | missing |
| LIFE-L068-A3 | L5_LIFE500 | Spatial cognition — Attr 3 | missing |
| LIFE-L068-A4 | L5_LIFE500 | Spatial cognition — Attr 4 | missing |
| LIFE-L068-A5 | L5_LIFE500 | Spatial cognition — Attr 5 | missing |
| LIFE-L069-A1 | L5_LIFE500 | Discrete affective modes — Attr 1 | missing |
| LIFE-L069-A2 | L5_LIFE500 | Discrete affective modes — Attr 2 | missing |
| LIFE-L069-A3 | L5_LIFE500 | Discrete affective modes — Attr 3 | missing |
| LIFE-L069-A4 | L5_LIFE500 | Discrete affective modes — Attr 4 | missing |
| LIFE-L069-A5 | L5_LIFE500 | Discrete affective modes — Attr 5 | missing |
| LIFE-L070-A1 | L5_LIFE500 | Slow mood baselines — Attr 1 | missing |
| LIFE-L070-A2 | L5_LIFE500 | Slow mood baselines — Attr 2 | missing |
| LIFE-L070-A3 | L5_LIFE500 | Slow mood baselines — Attr 3 | missing |
| LIFE-L070-A4 | L5_LIFE500 | Slow mood baselines — Attr 4 | missing |
| LIFE-L070-A5 | L5_LIFE500 | Slow mood baselines — Attr 5 | missing |
| LIFE-L071-A1 | L5_LIFE500 | Visceral feeling readouts — Attr 1 | missing |
| LIFE-L071-A2 | L5_LIFE500 | Visceral feeling readouts — Attr 2 | missing |
| LIFE-L071-A3 | L5_LIFE500 | Visceral feeling readouts — Attr 3 | missing |
| LIFE-L071-A4 | L5_LIFE500 | Visceral feeling readouts — Attr 4 | missing |
| LIFE-L071-A5 | L5_LIFE500 | Visceral feeling readouts — Attr 5 | missing |
| LIFE-L072-A1 | L5_LIFE500 | Incentive motivation — Attr 1 | missing |
| LIFE-L072-A2 | L5_LIFE500 | Incentive motivation — Attr 2 | missing |
| LIFE-L072-A3 | L5_LIFE500 | Incentive motivation — Attr 3 | missing |
| LIFE-L072-A4 | L5_LIFE500 | Incentive motivation — Attr 4 | missing |
| LIFE-L072-A5 | L5_LIFE500 | Incentive motivation — Attr 5 | missing |
| LIFE-L073-A1 | L5_LIFE500 | Individual temperament — Attr 1 | missing |
| LIFE-L073-A2 | L5_LIFE500 | Individual temperament — Attr 2 | missing |
| LIFE-L073-A3 | L5_LIFE500 | Individual temperament — Attr 3 | missing |
| LIFE-L073-A4 | L5_LIFE500 | Individual temperament — Attr 4 | missing |
| LIFE-L073-A5 | L5_LIFE500 | Individual temperament — Attr 5 | missing |
| LIFE-L074-A1 | L5_LIFE500 | Acute stress response — Attr 1 | missing |
| LIFE-L074-A2 | L5_LIFE500 | Acute stress response — Attr 2 | missing |
| LIFE-L074-A3 | L5_LIFE500 | Acute stress response — Attr 3 | missing |
| LIFE-L074-A4 | L5_LIFE500 | Acute stress response — Attr 4 | missing |
| LIFE-L074-A5 | L5_LIFE500 | Acute stress response — Attr 5 | missing |
| LIFE-L075-A1 | L5_LIFE500 | Learned social attitudes — Attr 1 | missing |
| LIFE-L075-A2 | L5_LIFE500 | Learned social attitudes — Attr 2 | missing |
| LIFE-L075-A3 | L5_LIFE500 | Learned social attitudes — Attr 3 | missing |
| LIFE-L075-A4 | L5_LIFE500 | Learned social attitudes — Attr 4 | missing |
| LIFE-L075-A5 | L5_LIFE500 | Learned social attitudes — Attr 5 | missing |
| LIFE-L076-A1 | L5_LIFE500 | Reinforcement architecture — Attr 1 | missing |
| LIFE-L076-A2 | L5_LIFE500 | Reinforcement architecture — Attr 2 | missing |
| LIFE-L076-A3 | L5_LIFE500 | Reinforcement architecture — Attr 3 | missing |
| LIFE-L076-A4 | L5_LIFE500 | Reinforcement architecture — Attr 4 | missing |
| LIFE-L076-A5 | L5_LIFE500 | Reinforcement architecture — Attr 5 | missing |
| LIFE-L077-A1 | L5_LIFE500 | Autonomous reproduction — Attr 1 | missing |
| LIFE-L077-A2 | L5_LIFE500 | Autonomous reproduction — Attr 2 | missing |
| LIFE-L077-A3 | L5_LIFE500 | Autonomous reproduction — Attr 3 | missing |
| LIFE-L077-A4 | L5_LIFE500 | Autonomous reproduction — Attr 4 | missing |
| LIFE-L077-A5 | L5_LIFE500 | Autonomous reproduction — Attr 5 | missing |
| LIFE-L078-A1 | L5_LIFE500 | Developmental genome — Attr 1 | missing |
| LIFE-L078-A2 | L5_LIFE500 | Developmental genome — Attr 2 | missing |
| LIFE-L078-A3 | L5_LIFE500 | Developmental genome — Attr 3 | missing |
| LIFE-L078-A4 | L5_LIFE500 | Developmental genome — Attr 4 | missing |
| LIFE-L078-A5 | L5_LIFE500 | Developmental genome — Attr 5 | missing |
| LIFE-L079-A1 | L5_LIFE500 | Mutational operators — Attr 1 | missing |
| LIFE-L079-A2 | L5_LIFE500 | Mutational operators — Attr 2 | missing |
| LIFE-L079-A3 | L5_LIFE500 | Mutational operators — Attr 3 | missing |
| LIFE-L079-A4 | L5_LIFE500 | Mutational operators — Attr 4 | missing |
| LIFE-L079-A5 | L5_LIFE500 | Mutational operators — Attr 5 | missing |
| LIFE-L080-A1 | L5_LIFE500 | Multicellular ontogeny — Attr 1 | missing |
| LIFE-L080-A2 | L5_LIFE500 | Multicellular ontogeny — Attr 2 | missing |
| LIFE-L080-A3 | L5_LIFE500 | Multicellular ontogeny — Attr 3 | missing |
| LIFE-L080-A4 | L5_LIFE500 | Multicellular ontogeny — Attr 4 | missing |
| LIFE-L080-A5 | L5_LIFE500 | Multicellular ontogeny — Attr 5 | missing |
| LIFE-L081-A1 | L5_LIFE500 | Natural selection & lineages — Attr 1 | missing |
| LIFE-L081-A2 | L5_LIFE500 | Natural selection & lineages — Attr 2 | missing |
| LIFE-L081-A3 | L5_LIFE500 | Natural selection & lineages — Attr 3 | missing |
| LIFE-L081-A4 | L5_LIFE500 | Natural selection & lineages — Attr 4 | missing |
| LIFE-L081-A5 | L5_LIFE500 | Natural selection & lineages — Attr 5 | missing |
| LIFE-L082-A1 | L5_LIFE500 | Transgenerational epigenetics — Attr 1 | missing |
| LIFE-L082-A2 | L5_LIFE500 | Transgenerational epigenetics — Attr 2 | missing |
| LIFE-L082-A3 | L5_LIFE500 | Transgenerational epigenetics — Attr 3 | missing |
| LIFE-L082-A4 | L5_LIFE500 | Transgenerational epigenetics — Attr 4 | missing |
| LIFE-L082-A5 | L5_LIFE500 | Transgenerational epigenetics — Attr 5 | missing |
| LIFE-L083-A1 | L5_LIFE500 | Parental care — Attr 1 | missing |
| LIFE-L083-A2 | L5_LIFE500 | Parental care — Attr 2 | missing |
| LIFE-L083-A3 | L5_LIFE500 | Parental care — Attr 3 | missing |
| LIFE-L083-A4 | L5_LIFE500 | Parental care — Attr 4 | missing |
| LIFE-L083-A5 | L5_LIFE500 | Parental care — Attr 5 | missing |
| LIFE-L084-A1 | L5_LIFE500 | Juvenile life stage — Attr 1 | missing |
| LIFE-L084-A2 | L5_LIFE500 | Juvenile life stage — Attr 2 | missing |
| LIFE-L084-A3 | L5_LIFE500 | Juvenile life stage — Attr 3 | missing |
| LIFE-L084-A4 | L5_LIFE500 | Juvenile life stage — Attr 4 | missing |
| LIFE-L084-A5 | L5_LIFE500 | Juvenile life stage — Attr 5 | missing |
| LIFE-L085-A1 | L5_LIFE500 | Ecological resource use — Attr 1 | missing |
| LIFE-L085-A2 | L5_LIFE500 | Ecological resource use — Attr 2 | missing |
| LIFE-L085-A3 | L5_LIFE500 | Ecological resource use — Attr 3 | missing |
| LIFE-L085-A4 | L5_LIFE500 | Ecological resource use — Attr 4 | missing |
| LIFE-L085-A5 | L5_LIFE500 | Ecological resource use — Attr 5 | missing |
| LIFE-L086-A1 | L5_LIFE500 | Social organization — Attr 1 | missing |
| LIFE-L086-A2 | L5_LIFE500 | Social organization — Attr 2 | missing |
| LIFE-L086-A3 | L5_LIFE500 | Social organization — Attr 3 | missing |
| LIFE-L086-A4 | L5_LIFE500 | Social organization — Attr 4 | missing |
| LIFE-L086-A5 | L5_LIFE500 | Social organization — Attr 5 | missing |
| LIFE-L087-A1 | L5_LIFE500 | Multimodal signaling — Attr 1 | missing |
| LIFE-L087-A2 | L5_LIFE500 | Multimodal signaling — Attr 2 | missing |
| LIFE-L087-A3 | L5_LIFE500 | Multimodal signaling — Attr 3 | missing |
| LIFE-L087-A4 | L5_LIFE500 | Multimodal signaling — Attr 4 | missing |
| LIFE-L087-A5 | L5_LIFE500 | Multimodal signaling — Attr 5 | missing |
| LIFE-L088-A1 | L5_LIFE500 | Resource competition — Attr 1 | missing |
| LIFE-L088-A2 | L5_LIFE500 | Resource competition — Attr 2 | missing |
| LIFE-L088-A3 | L5_LIFE500 | Resource competition — Attr 3 | missing |
| LIFE-L088-A4 | L5_LIFE500 | Resource competition — Attr 4 | missing |
| LIFE-L088-A5 | L5_LIFE500 | Resource competition — Attr 5 | missing |
| LIFE-L089-A1 | L5_LIFE500 | Predator-prey dynamics — Attr 1 | missing |
| LIFE-L089-A2 | L5_LIFE500 | Predator-prey dynamics — Attr 2 | missing |
| LIFE-L089-A3 | L5_LIFE500 | Predator-prey dynamics — Attr 3 | missing |
| LIFE-L089-A4 | L5_LIFE500 | Predator-prey dynamics — Attr 4 | missing |
| LIFE-L089-A5 | L5_LIFE500 | Predator-prey dynamics — Attr 5 | missing |
| LIFE-L090-A1 | L5_LIFE500 | Biosphere physics — Attr 1 | missing |
| LIFE-L090-A2 | L5_LIFE500 | Biosphere physics — Attr 2 | missing |
| LIFE-L090-A3 | L5_LIFE500 | Biosphere physics — Attr 3 | missing |
| LIFE-L090-A4 | L5_LIFE500 | Biosphere physics — Attr 4 | missing |
| LIFE-L090-A5 | L5_LIFE500 | Biosphere physics — Attr 5 | missing |
| LIFE-L091-A1 | L5_LIFE500 | Cultural transmission — Attr 1 | missing |
| LIFE-L091-A2 | L5_LIFE500 | Cultural transmission — Attr 2 | missing |
| LIFE-L091-A3 | L5_LIFE500 | Cultural transmission — Attr 3 | missing |
| LIFE-L091-A4 | L5_LIFE500 | Cultural transmission — Attr 4 | missing |
| LIFE-L091-A5 | L5_LIFE500 | Cultural transmission — Attr 5 | missing |
| LIFE-L092-A1 | L5_LIFE500 | Affective contagion & aid — Attr 1 | missing |
| LIFE-L092-A2 | L5_LIFE500 | Affective contagion & aid — Attr 2 | missing |
| LIFE-L092-A3 | L5_LIFE500 | Affective contagion & aid — Attr 3 | missing |
| LIFE-L092-A4 | L5_LIFE500 | Affective contagion & aid — Attr 4 | missing |
| LIFE-L092-A5 | L5_LIFE500 | Affective contagion & aid — Attr 5 | missing |
| LIFE-L093-A1 | L5_LIFE500 | Mate choice — Attr 1 | missing |
| LIFE-L093-A2 | L5_LIFE500 | Mate choice — Attr 2 | missing |
| LIFE-L093-A3 | L5_LIFE500 | Mate choice — Attr 3 | missing |
| LIFE-L093-A4 | L5_LIFE500 | Mate choice — Attr 4 | missing |
| LIFE-L093-A5 | L5_LIFE500 | Mate choice — Attr 5 | missing |
| LIFE-L094-A1 | L5_LIFE500 | Collective swarm behavior — Attr 1 | missing |
| LIFE-L094-A2 | L5_LIFE500 | Collective swarm behavior — Attr 2 | missing |
| LIFE-L094-A3 | L5_LIFE500 | Collective swarm behavior — Attr 3 | missing |
| LIFE-L094-A4 | L5_LIFE500 | Collective swarm behavior — Attr 4 | missing |
| LIFE-L094-A5 | L5_LIFE500 | Collective swarm behavior — Attr 5 | missing |
| LIFE-L095-A1 | L5_LIFE500 | Causal wiring integrity — Attr 1 | missing |
| LIFE-L095-A2 | L5_LIFE500 | Causal wiring integrity — Attr 2 | missing |
| LIFE-L095-A3 | L5_LIFE500 | Causal wiring integrity — Attr 3 | missing |
| LIFE-L095-A4 | L5_LIFE500 | Causal wiring integrity — Attr 4 | missing |
| LIFE-L095-A5 | L5_LIFE500 | Causal wiring integrity — Attr 5 | missing |
| LIFE-L096-A1 | L5_LIFE500 | Controlled stochasticity — Attr 1 | missing |
| LIFE-L096-A2 | L5_LIFE500 | Controlled stochasticity — Attr 2 | missing |
| LIFE-L096-A3 | L5_LIFE500 | Controlled stochasticity — Attr 3 | missing |
| LIFE-L096-A4 | L5_LIFE500 | Controlled stochasticity — Attr 4 | missing |
| LIFE-L096-A5 | L5_LIFE500 | Controlled stochasticity — Attr 5 | missing |
| LIFE-L097-A1 | L5_LIFE500 | Non-copied xenobiology — Attr 1 | missing |
| LIFE-L097-A2 | L5_LIFE500 | Non-copied xenobiology — Attr 2 | missing |
| LIFE-L097-A3 | L5_LIFE500 | Non-copied xenobiology — Attr 3 | missing |
| LIFE-L097-A4 | L5_LIFE500 | Non-copied xenobiology — Attr 4 | missing |
| LIFE-L097-A5 | L5_LIFE500 | Non-copied xenobiology — Attr 5 | missing |
| LIFE-L098-A1 | L5_LIFE500 | Volumetric soft mechanics — Attr 1 | missing |
| LIFE-L098-A2 | L5_LIFE500 | Volumetric soft mechanics — Attr 2 | missing |
| LIFE-L098-A3 | L5_LIFE500 | Volumetric soft mechanics — Attr 3 | missing |
| LIFE-L098-A4 | L5_LIFE500 | Volumetric soft mechanics — Attr 4 | missing |
| LIFE-L098-A5 | L5_LIFE500 | Volumetric soft mechanics — Attr 5 | missing |
| LIFE-L099-A1 | L5_LIFE500 | Sandboxed in-world levers — Attr 1 | missing |
| LIFE-L099-A2 | L5_LIFE500 | Sandboxed in-world levers — Attr 2 | missing |
| LIFE-L099-A3 | L5_LIFE500 | Sandboxed in-world levers — Attr 3 | missing |
| LIFE-L099-A4 | L5_LIFE500 | Sandboxed in-world levers — Attr 4 | missing |
| LIFE-L099-A5 | L5_LIFE500 | Sandboxed in-world levers — Attr 5 | missing |
| LIFE-L100-A1 | L5_LIFE500 | Preregistered lab rigor — Attr 1 | missing |
| LIFE-L100-A2 | L5_LIFE500 | Preregistered lab rigor — Attr 2 | missing |
| LIFE-L100-A3 | L5_LIFE500 | Preregistered lab rigor — Attr 3 | missing |
| LIFE-L100-A4 | L5_LIFE500 | Preregistered lab rigor — Attr 4 | missing |
| LIFE-L100-A5 | L5_LIFE500 | Preregistered lab rigor — Attr 5 | missing |
| N01 | L6_NOVEL100 | Berry-phase circadian clock | missing |
| N02 | L6_NOVEL100 | Fubini–Study state-change surprise | missing |
| N03 | L6_NOVEL100 | Topological winding-number mood lock | missing |
| N04 | L6_NOVEL100 | Metric-preconditioned natural plasticity | missing |
| N05 | L6_NOVEL100 | Statistical chance literacy | missing |
| N06 | L6_NOVEL100 | Endogenous measurement-basis control | missing |
| N07 | L6_NOVEL100 | Non-commuting context order effects | missing |
| N08 | L6_NOVEL100 | State-trajectory path-length sleep drive | missing |
| N09 | L6_NOVEL100 | Trajectory-curvature metacognitive brake | missing |
| N10 | L6_NOVEL100 | Riemannian danger-geodesic planning | missing |
| N11 | L6_NOVEL100 | Ring-guarded endogenous gain surgery | missing |
| N12 | L6_NOVEL100 | Pre-task neuromodulatory self-priming | missing |
| N13 | L6_NOVEL100 | Visceral pre-motor 'Free Won't' veto | missing |
| N14 | L6_NOVEL100 | Sleep sensitivity-probe tagging | missing |
| N15 | L6_NOVEL100 | ATP-paid cortical checkpoint & rollback | missing |
| N16 | L6_NOVEL100 | Longitudinal weight-drift self-audit | missing |
| N17 | L6_NOVEL100 | Endogenous pre-action calibration commit | missing |
| N18 | L6_NOVEL100 | Metabolic ATP plasticity auction | missing |
| N19 | L6_NOVEL100 | Active extinction of stale superstitions | missing |
| N20 | L6_NOVEL100 | Dynamic visceral perfusion arbitration | missing |
| N21 | L6_NOVEL100 | Replayable `.sensorlog` step-budget sense | missing |
| N22 | L6_NOVEL100 | Online latent physics-dial estimation | missing |
| N23 | L6_NOVEL100 | Visceral enthalpy-anomaly avoidance | missing |
| N24 | L6_NOVEL100 | Snapshot-branch state-recurrence sense | missing |
| N25 | L6_NOVEL100 | Compute-scarcity horizon throttling | missing |
| N26 | L6_NOVEL100 | Logged dome-intervention contingency | missing |
| N27 | L6_NOVEL100 | Post-switch boundary exploration surge | missing |
| N28 | L6_NOVEL100 | Multi-dome regime self-localization | missing |
| N29 | L6_NOVEL100 | Blank-episodic / mature-soma adaptation | missing |
| N30 | L6_NOVEL100 | Self-inspection ATP budgeting | missing |
| N31 | L6_NOVEL100 | Coarse cortical-activity interoception | missing |
| N32 | L6_NOVEL100 | Contact-range bioelectric peer reading | missing |
| N33 | L6_NOVEL100 | Secreted fatigue-metabolite chemosense | missing |
| N34 | L6_NOVEL100 | Spatial metabolic-rate zone navigation | missing |
| N35 | L6_NOVEL100 | Somatic damage-rate radiation avoidance | missing |
| N36 | L6_NOVEL100 | Behavioral photoperiod self-entrainment | missing |
| N37 | L6_NOVEL100 | Topographic slope & substrate-stiffness map | missing |
| N38 | L6_NOVEL100 | Contact MHC / surface-peptide kin assay | missing |
| N39 | L6_NOVEL100 | Context-illusion discount learning | missing |
| N40 | L6_NOVEL100 | Goal-steered bistable percept switching | missing |
| N41 | L6_NOVEL100 | Bounded maternal developmental priming | missing |
| N42 | L6_NOVEL100 | Acoustic/tactile huddle replay cueing | missing |
| N43 | L6_NOVEL100 | Trauma-proportional threat replay | missing |
| N44 | L6_NOVEL100 | Reality-monitored REM rollout steering | missing |
| N45 | L6_NOVEL100 | REM epistemic-uncertainty tagging | missing |
| N46 | L6_NOVEL100 | REM-synthesized display motif spread | missing |
| N47 | L6_NOVEL100 | Stress-modulated germline variance | missing |
| N48 | L6_NOVEL100 | Reversible F1 toxin-caution mark | missing |
| N49 | L6_NOVEL100 | Ultra-slow torpor maintenance ticks | missing |
| N50 | L6_NOVEL100 | Quantum vs PRNG REM diversity audit | missing |
| N51 | L6_NOVEL100 | ATP-settled horizontal skill-packet trade | missing |
| N52 | L6_NOVEL100 | MHC-gated plasmid validation sandbox | missing |
| N53 | L6_NOVEL100 | Cryptographic/MHC kin-signature check | missing |
| N54 | L6_NOVEL100 | Emergent staggered sentinel sleep | missing |
| N55 | L6_NOVEL100 | Targeted waking-to-juvenile cueing | missing |
| N56 | L6_NOVEL100 | Predator-triggered collective blanket | missing |
| N57 | L6_NOVEL100 | Distributed swarm gradient pooling | missing |
| N58 | L6_NOVEL100 | Allopatric chromatophore/call dialects | missing |
| N59 | L6_NOVEL100 | Zahavi ATP-proportional signal honesty | missing |
| N60 | L6_NOVEL100 | Pairwise reciprocity & defector boycott | missing |
| N61 | L6_NOVEL100 | Inducible mucosal/cuticle toxin shield | missing |
| N62 | L6_NOVEL100 | Hydrostatic cavity acoustic resonance | missing |
| N63 | L6_NOVEL100 | Context-switched crypsis vs display | missing |
| N64 | L6_NOVEL100 | Facultative colonial zooid coupling | missing |
| N65 | L6_NOVEL100 | Bioelectric appendage-primordia count | missing |
| N66 | L6_NOVEL100 | Viscoelastic passive posture memory | missing |
| N67 | L6_NOVEL100 | Booked famine/trap lobe autotomy | missing |
| N68 | L6_NOVEL100 | Mechanotransductive strut thickening | missing |
| N69 | L6_NOVEL100 | Myoclonic REM forward-model calibration | missing |
| N70 | L6_NOVEL100 | Active peering motion-parallax rangefinding | missing |
| N71 | L6_NOVEL100 | Local albedo & shade microclimate modification | missing |
| N72 | L6_NOVEL100 | Curriculum-hardened lineage resilience | missing |
| N73 | L6_NOVEL100 | Relaxed-selection trait regression | missing |
| N74 | L6_NOVEL100 | Host-parasite manipulation & bitter meds | missing |
| N75 | L6_NOVEL100 | Diurnal vs nocturnal temporal partitioning | missing |
| N76 | L6_NOVEL100 | Elapsed-time spoilage cache management | missing |
| N77 | L6_NOVEL100 | Hazard-rate storm preparation learner | missing |
| N78 | L6_NOVEL100 | Three-guild non-exploding persistence | missing |
| N79 | L6_NOVEL100 | Enthalpy-conserving archipelago migration | missing |
| N80 | L6_NOVEL100 | Nitrogenous detritus grazing gardens | missing |
| N81 | L6_NOVEL100 | Confidence-gated `WSE` execution | missing |
| N82 | L6_NOVEL100 | Motor-tremor vs external-current separation | missing |
| N83 | L6_NOVEL100 | Nested first- & second-order state readout | missing |
| N84 | L6_NOVEL100 | Post-sleep duration & architecture readout | missing |
| N85 | L6_NOVEL100 | Prodromal organ-decline resting | missing |
| N86 | L6_NOVEL100 | Uncertainty-modulated alarm intensity | missing |
| N87 | L6_NOVEL100 | Zero-effort disengagement from pure noise | missing |
| N88 | L6_NOVEL100 | Quantified self-symbol causal loop gain | missing |
| N89 | L6_NOVEL100 | Cross-metamorphosis aversion & self remap | missing |
| N90 | L6_NOVEL100 | Unified anomaly caution index | missing |
| N91 | L6_NOVEL100 | Photoperiodic pre-winter fattening | missing |
| N92 | L6_NOVEL100 | Ketotic wide-area search transition | missing |
| N93 | L6_NOVEL100 | Thermally scheduled NREM remodeling | missing |
| N94 | L6_NOVEL100 | Reversible famine cortical down-clocking | missing |
| N95 | L6_NOVEL100 | Hormonal half-life affective bridge | missing |
| N96 | L6_NOVEL100 | Cytokine-potentiated one-trial aversion | missing |
| N97 | L6_NOVEL100 | Deficit-selective NREM replay prioritization | missing |
| N98 | L6_NOVEL100 | Diurnal risk-entropy modulation | missing |
| N99 | L6_NOVEL100 | Post-absorptive caloric honesty check | missing |
| N100 | L6_NOVEL100 | Salience-ordered terminal memory shedding | missing |
| WSE01 | L7_WSE12 | Typed 10-operator algebra | missing |
| WSE02 | L7_WSE12 | Tokenless tensor/graph native | missing |
| WSE03 | L7_WSE12 | Forward-model delta prediction | missing |
| WSE04 | L7_WSE12 | Norm-matched weight scaling | missing |
| WSE05 | L7_WSE12 | Continuous excitability bias field | missing |
| WSE06 | L7_WSE12 | 3D coordinate & CSR-overlay sculpting | missing |
| WSE07 | L7_WSE12 | Algebraic VSA / Hopfield relation edit | missing |
| WSE08 | L7_WSE12 | Compact `< 16 KB` single-edit diff | missing |
| WSE09 | L7_WSE12 | Domain-scoped bit-exact rollback | missing |
| WSE10 | L7_WSE12 | 3-Tier contractive verification gate | missing |
| WSE11 | L7_WSE12 | Hardware-enforced `Ring-0` immutability | missing |
| WSE12 | L7_WSE12 | Lossless audit log & Tab-17/18 export | missing |
| SOFT01 | L8_SOFT40 | Incompressible hydrostatic coelom | missing |
| SOFT02 | L8_SOFT40 | Compliance-scaled XPBD membrane | missing |
| SOFT03 | L8_SOFT40 | Pre-stressed biotensegrity web | missing |
| SOFT04 | L8_SOFT40 | Mutable catch-state stiffness | missing |
| SOFT05 | L8_SOFT40 | Narrow-aperture compression traversal | missing |
| SOFT06 | L8_SOFT40 | First-Law elastic recoil & `E_diss_num` | missing |
| SOFT07 | L8_SOFT40 | Valved multi-chamber pressure routing | missing |
| SOFT08 | L8_SOFT40 | Equal-competence neural spike offload | missing |
| SOFT09 | L8_SOFT40 | Conformable soft-pad friction grasp | missing |
| SOFT10 | L8_SOFT40 | Active buoyancy / density regulation | missing |
| SOFT11 | L8_SOFT40 | Peristaltic retrograde/direct waves | missing |
| SOFT12 | L8_SOFT40 | Low- vs high-Reynolds aquatic modes | missing |
| SOFT13 | L8_SOFT40 | Sol-gel amoeboid cytoplasmic crawl | missing |
| SOFT14 | L8_SOFT40 | ATP-gated wet adhesion & suction | missing |
| SOFT15 | L8_SOFT40 | Viscoelastic stigmergic slime trails | missing |
| SOFT16 | L8_SOFT40 | Continuum surface strain & slip sheet | missing |
| SOFT17 | L8_SOFT40 | Membrane puncture leak & coagulation | missing |
| SOFT18 | L8_SOFT40 | Emergency fibrous scar vs blastema | missing |
| SOFT19 | L8_SOFT40 | Deformable-substrate burrow excavation | missing |
| SOFT20 | L8_SOFT40 | Hydrodynamic lateral-line wake array | missing |
| SOFT21 | L8_SOFT40 | Gánti Chemoton 3-cycle polymer closure | missing |
| SOFT22 | L8_SOFT40 | Michaelis-Menten saturating kinetics | missing |
| SOFT23 | L8_SOFT40 | Allosteric end-product feedback | missing |
| SOFT24 | L8_SOFT40 | Active osmotic pump & lysis boundary | missing |
| SOFT25 | L8_SOFT40 | Anaerobic lactate & pH buffering | missing |
| SOFT26 | L8_SOFT40 | Arrhenius `Q10` & thermal denaturation | missing |
| SOFT27 | L8_SOFT40 | Dietary precursor neurotransmitter caps | missing |
| SOFT28 | L8_SOFT40 | Aerobic ROS wear vs antioxidant cost | missing |
| SOFT29 | L8_SOFT40 | Cryptobiotic trehalose vitrification | missing |
| SOFT30 | L8_SOFT40 | Ordered autophagic famine bridge | missing |
| SOFT31 | L8_SOFT40 | Yolk-conserved zygote mitotic cleavage | missing |
| SOFT32 | L8_SOFT40 | Steinberg differential cadherin sorting | missing |
| SOFT33 | L8_SOFT40 | Apoptotic lumen & digit sculpting | missing |
| SOFT34 | L8_SOFT40 | Mechanotransductive `YAP/TAZ` remodeling | missing |
| SOFT35 | L8_SOFT40 | Blackiston-assay holometabolous remap | missing |
| SOFT36 | L8_SOFT40 | Ecdysis / molting growth vulnerability | missing |
| SOFT37 | L8_SOFT40 | Bioelectric `V_mem` regeneration polarity | missing |
| SOFT38 | L8_SOFT40 | Stoichiometric facultative endosymbiosis | missing |
| SOFT39 | L8_SOFT40 | Vascularly linked colonial zooid castes | missing |
| SOFT40 | L8_SOFT40 | Closed carcass biogeochemical lysis | missing |
| HW01 | L9_HW24 | Flat Structure-of-Arrays (SoA) arenas | missing |
| HW02 | L9_HW24 | 10,000-tick zero-allocation & fixed WASM | missing |
| HW03 | L9_HW24 | Tiled sparse CSR (`5.25 B/syn` FP16) | missing |
| HW04 | L9_HW24 | 32-synapse packed `int4`/`b1.58` + inventory | missing |
| HW05 | L9_HW24 | Fixed-capacity circular buffers | missing |
| HW06 | L9_HW24 | Bounded `< 64 KB` creature XOR checkpoints | missing |
| HW07 | L9_HW24 | `O(N_pop + C_pairs)` broad-phase physics | missing |
| HW08 | L9_HW24 | Integer-guarded `0 ≤ Q ≤ 10` quantum cap | missing |
| HW09 | L9_HW24 | Event-driven sparse spike rows (`k ≈ 1–4%`) | missing |
| HW10 | L9_HW24 | 5-Gear Deterministic Multirate Scheduler | missing |
| HW11 | L9_HW24 | Exponential-Euler & implicit stiff solvers | missing |
| HW12 | L9_HW24 | Tier-2-only multi-fidelity crowd surrogates | missing |
| HW13 | L9_HW24 | Off-main-thread simulation & export workers | missing |
| HW14 | L9_HW24 | Verified `crossOriginIsolated` + 3-retry SeqLock | missing |
| HW15 | L9_HW24 | Two-Tier determinism + core `exp_det` | missing |
| HW16 | L9_HW24 | `Philox4x32-10` domain-isolated PRNG | missing |
| HW17 | L9_HW24 | Capability-probed WebGPU / SIMD kernels | missing |
| HW18 | L9_HW24 | 11-Pool compensated `FP64` ledger worker | missing |
| HW19 | L9_HW24 | Bounded `≤ 32 KB/fr` sketch + pull telemetry | missing |
| HW20 | L9_HW24 | 10,000-tick zero-observer-effect hash gate | missing |
| HW21 | L9_HW24 | Contiguous hysteresis Frame-Time Governor | missing |
| HW22 | L9_HW24 | Decoupled lossless export + `<500K` XLS shard | missing |
| HW23 | L9_HW24 | Automated Tier-E/L/D/W/C budget smoke gate | missing |
| HW24 | L9_HW24 | Non-finite & `85%`-arena watchdog breaker | missing |

## Errata register (160)

The CSV status column says each row is closed inside a spec version (v3.0 through v3.5-Omega). That closure is editorial. ftl-lang has no test named for any of these ids.

| Id | Title | Spec status | In ftl-lang |
| --- | --- | --- | --- |
| ALF-001 | Correct the memory chart's arithmetic and units | Closed in v3.0 | missing |
| ALF-002 | Define a fair dense-versus-sparse memory comparison | Closed in v3.0 | missing |
| ALF-003 | Reconcile packed int4/ternary estimates with the actual block layout | Closed in v3.0 | missing |
| ALF-004 | Budget learning and runtime state separately from compressed weights | Closed in v3.0 | missing |
| ALF-005 | Specify index widths for large connectomes | Closed in v3.0 | missing |
| ALF-006 | Correct TF32's storage claim | Closed in v3.0 | missing |
| ALF-007 | Split incompatible precision formats and distinguish weight/state precision | Closed in v3.0 | missing |
| ALF-008 | Replace unconditional range and energy guarantees in the precision table | Closed in v3.0 | missing |
| ALF-009 | Add backend capability checks for nonstandard and optional numeric formats | Closed in v3.0 | missing |
| ALF-010 | Downgrade the cube's categorical stability badges to conditional hypotheses | Closed in v3.0 | missing |
| ALF-011 | Remove the scheduler's unproved fixed speedup and FLOP-saving numbers | Closed in v3.0 | missing |
| ALF-012 | Do not equate integer-divided scheduling with a symplectic integrator | Closed in v3.0 | missing |
| ALF-013 | Qualify CfC and exponential-update stability claims | Closed in v3.0 | missing |
| ALF-014 | Specify canonical arithmetic and serialization beyond choosing Q16.16/FP64 | Closed in v3.0 | missing |
| ALF-015 | Define GPU equivalence in units and over meaningful horizons | Closed in v3.0 | missing |
| ALF-016 | Complete the random-addressing contract | Closed in v3.0 | missing |
| ALF-017 | Resolve observer-independent state versus viewport/load-dependent simulation | Closed in v3.0 | missing |
| ALF-018 | Separate zero state influence from zero cost and define telemetry consistency | Closed in v3.0 | missing |
| ALF-019 | Scope zero-copy transport to the actual shared-memory boundary | Closed in v3.0 | missing |
| ALF-020 | Correct the claim of automatic SharedArrayBuffer fallback | Closed in v3.0 | missing |
| ALF-021 | Measure allocations separately from net heap growth and GC pauses | Closed in v3.0 | missing |
| ALF-022 | Replace worst-case O(N) collision guarantees with a bounded-candidate contract | Closed in v3.0 | missing |
| ALF-023 | Define cost variables and stop labeling whole operations O(1) | Closed in v3.0 | missing |
| ALF-024 | Correct the JavaScript qubit-allocation example | Closed in v3.0 | missing |
| ALF-025 | Bound the entire quantum subsystem and define the MPS approximation | Closed in v3.0 | missing |
| ALF-026 | Replace the general O(1) spectral edit check with an explicit bounded guard | Closed in v3.0 | missing |
| ALF-027 | Do not treat spectral radius as a universal nonlinear stability guarantee | Closed in v3.0 | missing |
| ALF-028 | Replace unconditional tiny-diff bounds with size-dependent limits | Closed in v3.0 | missing |
| ALF-029 | Define the thermal/frame governor as a measurable control policy | Closed in v3.0 | missing |
| ALF-030 | Label hardware tiers and roofline numbers as targets until measured | Closed in v3.0 | missing |
| ALF-031 | Make out-of-memory recovery a bounded preflight/restart contract | Closed in v3.0 | missing |
| ALF-032 | Specify bounded telemetry/export backpressure and crash consistency | Closed in v3.0 | missing |
| ALF-033 | Validate aliasing and event ordering across coarse clocks | Closed in v3.0 | missing |
| ALF-034 | Correct Holm/FDR terminology throughout both PDFs | Closed in v3.0 | missing |
| ALF-035 | Replace a universal seed count with an assay-specific power or precision plan | Closed in v3.0 | missing |
| ALF-036 | Specify a paired effect estimator instead of treating Cliff's delta as the paired analysis | Closed in v3.0 | missing |
| ALF-037 | Declare multiplicity across contrasts, suites and repeated promotions | Closed in v3.0 | missing |
| ALF-038 | Separate non-regression from two-sided equivalence and define margins | Closed in v3.0 | missing |
| ALF-039 | Restore the distinction among HOT-1, HOT-2 and HOT-3 | Closed in v3.0 | missing |
| ALF-040 | Restore omitted GWT-4 and HOT-4 requirements | Closed in v3.0 | missing |
| ALF-041 | Label project-specific indicator assays as operationalizations, not verbatim definitions | Closed in v3.0 | missing |
| ALF-042 | Clarify the relationship between the PCI-inspired gate and IIT | Closed in v3.0 | missing |
| ALF-043 | Specify a reproducible PCI-inspired estimator and defeat noise/rate confounds | Closed in v3.0 | missing |
| ALF-044 | Clarify heterogeneous framework categories and dependent rollups | Closed in v3.0 | missing |
| ALF-045 | Specify the paradigm behind the lag-1 attentional-blink target | Closed in v3.0 | missing |
| ALF-046 | Declare the scope of Michaelis–Menten kinetics as a chosen approximation | Closed in v3.0 | missing |
| ALF-047 | Qualify antithetic perfect-adaptation guarantees | Closed in v3.0 | missing |
| ALF-048 | Separate energy-ledger accuracy from physically consistent XPBD coupling | Closed in v3.0 | missing |
| ALF-049 | Distinguish Q10 scaling from an Arrhenius rate law | Closed in v3.0 | missing |
| ALF-050 | Separate lactate, proton balance and fatigue instead of one causal bucket | Closed in v3.0 | missing |
| ALF-051 | Correct the Baldwin-effect label on within-life organ remodeling | Closed in v3.0 | missing |
| ALF-052 | Make the 3/4 allometric exponent an explicit model hypothesis | Closed in v3.0 | missing |
| ALF-053 | Mark biological mechanism hypotheses and species-specific abstractions as such | Closed in v3.0 | missing |
| ALF-054 | Define the state manifold and parameter map before claiming a quantum natural gradient | Closed in v3.0 | missing |
| ALF-055 | Give topological moods and geometric surprise actual mathematical contracts | Closed in v3.0 | missing |
| ALF-056 | Replace claims to recognize pure or quantum randomness with bounded predictability tests | Closed in v3.0 | missing |
| ALF-057 | Do not infer signal honesty solely from paying ATP | Closed in v3.0 | missing |
| ALF-058 | Test the claimed Markov-blanket partition instead of equating it with a membrane or swarm boundary | Closed in v3.0 | missing |
| ALF-059 | Separate invented alien-biology features from empirical claims and give each a transfer protocol | Closed in v3.0 | missing |
| ALF-060 | Remove guaranteed noise shrinkage from the NoisyNet row | Closed in v3.0 | missing |
| ALF-061 | Scope the claimed optimality of Lévy foraging | Closed in v3.0 | missing |
| ALF-062 | Define the target distribution and numerical conditions for Langevin sampling | Closed in v3.0 | missing |
| ALF-063 | Distinguish neural branching criticality from ecological coexistence and qualify optimality | Closed in v3.0 | missing |
| ALF-064 | Do not equate reconstruction error or precision with calibrated metacognition | Closed in v3.0 | missing |
| ALF-065 | Resolve forward dependencies in the strict bottom-up gate order | Closed in v3.0 | missing |
| ALF-066 | Unify stage, phase, layer and milestone mappings | Closed in v3.0 | missing |
| ALF-067 | Treat the Day-1/Week-4 schedule as an unvalidated illustration | Closed in v3.0 | missing |
| ALF-068 | Replace '820 unique mechanisms' with an auditable overlap graph | Closed in v3.0 | missing |
| ALF-069 | Give every catalog attribute an executable acceptance contract | Closed in v3.0 | missing |
| ALF-070 | Separate universal invariants from optional organism profiles | Closed in v3.0 | missing |
| ALF-071 | Make the final sign-off prove its declared scope | Closed in v3.0 | missing |
| ALF-072 | Reconcile no-cosmetic-parts testing with redundancy | Closed in v3.0 | missing |
| ALF-073 | Add active simple baselines and intervention-matched controls | Closed in v3.0 | missing |
| ALF-074 | Identify morphological benefit with a matched body comparison | Closed in v3.0 | missing |
| ALF-075 | Define what remembers the future after a replay | Closed in v3.0 | missing |
| ALF-076 | Separate parameter rollback from world-state rewind | Closed in v3.0 | missing |
| ALF-077 | Specify ring protection as authority over all edit paths | Closed in v3.0 | missing |
| ALF-078 | Define reversible edit records and concurrent-update semantics | Closed in v3.0 | missing |
| ALF-079 | Add an explicit learned forward-model acceptance milestone | Closed in v3.0 | missing |
| ALF-080 | Replace static-scanner proof claims with layered isolation tests | Closed in v3.0 | missing |
| ALF-081 | Define originality scope and provenance without claiming automatic proof | Closed in v3.0 | missing |
| ALF-082 | Separate protected final evaluation from reusable regression seeds | Closed in v3.0 | missing |
| ALF-083 | Make pass status conditional on revision and retain failures | Closed in v3.0 | missing |
| ALF-084 | Use gate-specific evidence instead of four-arm behavioral tests for every requirement | Closed in v3.0 | missing |
| ALF-085 | Repair stale layer and guard cross-references | Closed in v3.0 | missing |
| ALF-086 | Distinguish valid Git worktrees from broken copied pointers | Closed in v3.0 | missing |
| ALF-087 | Operationalize open-endedness as bounded evidence | Closed in v3.0 | missing |
| ALF-088 | Distinguish within-life learning, inheritance and population selection | Closed in v3.0 | missing |
| ALF-089 | Separate editorial audit history from verified implementation results | Closed in v3.0 | missing |
| ALF-090 | Add a traceable source and assumption register for scientific and performance claims | Closed in v3.0 | missing |
| ALF-091 | Correct the claimed cube pagination to match the rendered PDF | Closed in v3.0 | missing |
| ALF-092 | Give cube compatibility statuses a non-color encoding | Closed in v3.0 | missing |
| MD-A01 | Strict Tier-1 Render-Only Governor & Fixed-Mesh Rule | Closed in v3.0 | missing |
| MD-C01 | Replace 'Holm-Bonferroni FDR / q-value' with Exact Wilcoxon + Holm FWER + Power Plan | Closed in v3.0 | missing |
| MD-F01 | Disjoint Global ID Prefixes & Verified Internal References | Closed in v3.0 | missing |
| OMG-096 | Wire all 38 previously unwired Macro FM alerts in YAML | Closed in v3.1-Omega | missing |
| OMG-097 | Build executable unbiased multi-island ALife & Castration simulator | Closed in v3.1-Omega | missing |
| OMG-098 | Remove stealth_evasion mutational drift bias in simulator | Closed in v3.1-Omega | missing |
| OMG-099 | Model non-linear 13x13 pairwise castration compounding | Closed in v3.1-Omega | missing |
| OMG-100 | Author 6-Branch x 5-Epoch Feral Cosmic Fate Chronicles & governing math | Closed in v3.1-Omega | missing |
| OMG-101 | Generate SHA-256 checksum manifests covering entire package | Closed in v3.1-Omega | missing |
| OMG-102 | Bake all 17 Clean-Slate v3.0 files from I: Drive into Z: Omega Package without consolidation | Closed in v3.1-Omega | missing |
| OMG-103 | Embed Kahan-Neumaier 11-Pool FP64 Conservation inside live Python simulator | Closed in v3.1-Omega | missing |
| OMG-104 | Upgrade live empirical cohorts to N=24 locked paired seeds + exact paired Wilcoxon + Holm FWER | Closed in v3.1-Omega | missing |
| OMG-105 | Wire and execute all 5 v3.0 Anti-LARP Negative Mutants in simulator & YAML | Closed in v3.1-Omega | missing |
| OMG-106 | Wire all 36 Clean-Slate v3.0 Forensic Triage Guards into ALifeOps YAML alongside 42 Macro FMs | Closed in v3.1-Omega | missing |
| OMG-107 | Add SIM07 (Ring-0 WSE-12) & SIM08 (Starter Cube sLTC+XPBD) empirical cohorts | Closed in v3.1-Omega | missing |
| OMG-108 | Extend benchmark-suite-schema.json with v3_clean_slate_verification block | Closed in v3.1-Omega | missing |
| OMG-109 | Enrich all 14 Omega CSVs + 3 v3.0 CSVs (938 checks, 1000 cube cells, 115 errata) with mutual IDs | Closed in v3.1-Omega | missing |
| OMG-110 | Fuse complete Omega v3.1 payload into Master-Spec.{json,yaml,xml,txt} | Closed in v3.1-Omega | missing |
| OMG-111 | Preserve Models 1-14 SVGs and synthesize 6 new Omega SVG Models 15-20 | Closed in v3.1-Omega | missing |
| OMG-112 | Upgrade Omega HTML5 Observatory from 11 -> 17 tabs with Cube, Substrates, 938 Checks & 20 SVGs | Closed in v3.1-Omega | missing |
| OMG-113 | Upgrade Omega XLSX/XLS (18 sheets) + v3.0 Master XLSX/XLS (11 sheets) + Cube XLSX (13 sheets) | Closed in v3.1-Omega | missing |
| OMG-114 | Re-render upgraded Framework & Blueprint PDFs + new Omega Master Dossier PDF | Closed in v3.1-Omega | missing |
| OMG-115 | Preserve strict 0/825 U+2611 policy, expand CIT-01..30 & link 150 Lean 4 native engine proofs | Closed in v3.1-Omega | missing |
| OMG-116 | Fix zero-firing Ring-0 guard counter in SIM07/SIM08 simulator | Closed in v3.2-Omega | missing |
| OMG-117 | Eliminate discrete-cohort blindspot via 11-point continuous Restraint Gradient Sweep | Closed in v3.2-Omega | missing |
| OMG-118 | Fix 6 right-edge text overflows detected in MODEL-17 SVG | Closed in v3.2-Omega | missing |
| OMG-119 | Close 7 missing XML fusion child blocks vs JSON/YAML Master Spec | Closed in v3.2-Omega | missing |
| OMG-120 | Eliminate all stale v2.1, 110-item, 359-record, 6-cohort & unqualified 42/42 strings | Closed in v3.2-Omega | missing |
| OMG-121 | Render V3_Governance_Mapping in Checklist, v3 OOM cols, Ring-0 preset & SIM08/4-Engine Radar | Closed in v3.2-Omega | missing |
| OMG-122 | Author 24-row Quantitative Gradients, Safety Margins & Phase Spectrums Matrix | Closed in v3.2-Omega | missing |
| OMG-123 | Author 36-row Multi-Layer (L0-L10), Taxonomy & Paradigm Comparative Contrast Matrix | Closed in v3.2-Omega | missing |
| OMG-124 | Author 30-row Adjacent-Possible, Cross-Substrate Corridor & Adjacent-Discipline Matrix | Closed in v3.2-Omega | missing |
| OMG-125 | Add MODEL-21 (Live 11-Pt Gradient Sweep) & MODEL-22 (Substrate Adjacency & Layer Contrast) | Closed in v3.2-Omega | missing |
| OMG-126 | Expand Observatory from 17 -> 19 Tabs adding Gradients/Margins (Tab 18) & Contrasts/Adjacents (Tab 19) | Closed in v3.2-Omega | missing |
| OMG-127 | Author Report 07 synthesizing Comparative Contrasts, Gradients, Margins, Adjacents & Audit | Closed in v3.2-Omega | missing |
| OMG-128 | Upgrade Omega XLSX/XLS to 21 sheets (8 charts) & v3 Master XLSX/XLS to 14 sheets | Closed in v3.2-Omega | missing |
| OMG-129 | Expand Auditor from 12 -> 15 Gates adding Stale-Drift, SVG Bounds, Link Check & Chrome Runtime | Closed in v3.2-Omega | missing |
| OMG-130 | Expand bibliography to CIT-01..35, expand closures to 130/130 & mirror verified v3.2 to I: | Closed in v3.2-Omega | missing |
| OMG-131 | Synchronize zero-hardcode ALifeOps live receipts (OVBS-52=92.05, 244 Pure Lean 4, Omega v5.1.0, Noetic v2.0.0 13/13 CS-v3 Gates, Asmodensius 77/77 ctest 24C+RTX GPU) across entire stack | Closed in v3.3-Omega | missing |
| OMG-132 | Eliminate all 32 SHA-256 mismatches detected by Probe 9 between Z: and I: Master Folder Build | Closed in v3.3-Omega | missing |
| OMG-133 | Scrub old Pass-3 numbers (83.96, 85.50, 53.74, 84.42, 2.219e-16) from Reports 01/05, CSV 14 & Master Specs | Closed in v3.3-Omega | missing |
| OMG-134 | Strengthen razor-thin SIM08 p_Holm=0.0451 margin to Clean-Slate P6 medium-suite N=48 power | Closed in v3.3-Omega | missing |
| OMG-135 | Run paired Ring-0 Hardware ACL continuous gradient sweep (132 runs) contrasting against Behavioral sweep | Closed in v3.3-Omega | missing |
| OMG-136 | Execute 100 live conserved runs mapping 2D multiplicative Siloing x Minimizing collapse surface | Closed in v3.3-Omega | missing |
| OMG-137 | Formalize directed propagation & decoupling buffers across every pair (L0..L10 x L0..L10) | Closed in v3.3-Omega | missing |
| OMG-138 | Score all 15 physical/synthetic substrate families across 14 quantitative spectrum axes | Closed in v3.3-Omega | missing |
| OMG-139 | Unify all DIL/CNF/FM-DIL/FM-CNF trade-offs into explicit Pareto-optimal engineering frontiers | Closed in v3.3-Omega | missing |
| OMG-140 | Add MODEL-23 (11x11 Layer Impedance & Pareto) & MODEL-24 (15-Substrate Spectrum & 2D Phase Surface) | Closed in v3.3-Omega | missing |
| OMG-141 | Add Tab 20 (11x11 Layer Heatmap + 20 Pareto) & Tab 21 (15-Substrate Scorecard + 5x5 2D Surface) | Closed in v3.3-Omega | missing |
| OMG-142 | Sync all 3 new Pass-5 matrices + dual sweeps + 2D surface across all 5 Excel workbooks & 4 Master Specs | Closed in v3.3-Omega | missing |
| OMG-143 | Write Report 08 synthesizing 11x11 couplings, 15 substrates, 20 Pareto frontiers, 748 runs & CIT-36..40 | Closed in v3.3-Omega | missing |
| OMG-144 | Add CSV Telemetry FK Audit (Gate 15), PDF pypdf Hygiene (Gate 16), Chrome Interactive Stress (Gate 17) & Z==I (Gate 18) | Closed in v3.3-Omega | missing |
| OMG-145 | Update simulator substrate_id to unified_v3_3_omega_fp64_11pool_sim and verify 0 U+2611 across all 3 PDFs | Closed in v3.3-Omega | missing |
| OMG-146 | Replace all unformed corporate LLC label references with factual 'Alexander Stephen Donahue (Independent Researcher, Spokane, WA, USA)' matching ORCID 0009-0006-8168-9648 | Closed in v3.5-Omega | missing |
| OMG-147 | Fix broken sum '42+62+72+48 = 240' (actually 224) by including Asmodensius-Native's 20 theorems (5-engine = 244) + 50 local package = 280 Pure Lean 4 | Closed in v3.5-Omega | missing |
| OMG-148 | Synchronize all 105 stale '4-Engine' and 'WRITER.lock RO' strings to LIVE 5-Engine / 7-Repo ecosystem receipts | Closed in v3.5-Omega | missing |
| OMG-149 | Add explicit 7th P8 submetric tuple in submetric_pools so BM-FRL-07 maps to Asmodensius refusal/book gate instead of wrapping onto BM-FRL-01 | Closed in v3.5-Omega | missing |
| OMG-150 | Prevent Windows CP1252 decode crashes when capturing non-ASCII stdout/stderr in scripts | Closed in v3.5-Omega | missing |
| OMG-151 | Compress Chrome vector PDFs losslessly via pypdf (5.54 -> 2.33 MB, 100% text parity) and gitignore 8.76 MB local ZIP bundle | Closed in v3.5-Omega | missing |
| OMG-152 | Screen all 1,900 Mega-Atlas v2.8.0 problems against the 7-Repo ALife ecosystem and publish 25-row non-retirement crosswalk | Closed in v3.5-Omega | missing |
| OMG-153 | Formalize OVBS-52 weights/bounds/annihilation, Cube/825/244/280 partitions, Ring-0 ACL non-interference, Pareto order & NonVacuity in Lean 4.35.0 | Closed in v3.5-Omega | missing |
| OMG-154 | Add complete GitHub governance, VERSION, CC-BY-4.0 + Apache-2.0 dual licenses, CITATION.cff, repo.yaml, justfile, CLAIMS/LIMITATIONS/REPLICATION, CI & docs/ | Closed in v3.5-Omega | missing |
| OMG-155 | Write Tectonic amsart white paper with 4 vector PDF figures, Claims Ledger, Statement-Fidelity Matrix, Mega-Atlas audit & AI/CRediT disclosures | Closed in v3.5-Omega | missing |
| OMG-156 | Implement reference/ovbs52_oracle.py, tests/ pytest + 2,000-case differential suite & scripts/run_mutation_audit.py | Closed in v3.5-Omega | missing |
| OMG-157 | Add .zenodo.json, croissant.json, ro-crate-metadata.json, INDEX.md, llms.txt, llms-full.txt, CHECKSUMS.sha256, data/MANIFEST.sha256 & social-preview.png | Closed in v3.5-Omega | missing |
| OMG-158 | Fix CLAUDE.md missing @AGENTS.md import, add GEMINI.md (@./AGENTS.md) & .cursor/rules/build-standard.mdc | Closed in v3.5-Omega | missing |
| OMG-159 | Wire csv/21 (Mega-Atlas 25-row crosswalk), 160/160 closed audits, 45 citations, and dynamic file counts across all formats | Closed in v3.5-Omega | missing |
| OMG-160 | Run full 22-gate auditor, clean-room arXiv compile, Chrome 22-tab stress, pytest, Lean 4.35, Audit-Repo.ps1 100%, and mirror atomically to I: | Closed in v3.5-Omega | missing |

## Hybrid cube (1,000 cells)

10 models × 10 precisions × 10 geometries. Badges in the CSV: 661 OK, 274 adapt, 45 excluded, 20 over-provisioned. None of these cells are a compiler target. A cell is missing even when the CSV says Direct-Valid. That badge is the spec's compatibility guess, not a measurement in this repo.

| Cell | Model | Precision | Geometry | Spec badge | In ftl-lang |
| --- | --- | --- | --- | --- | --- |
| X0Y0Z0 | LIF/AdEx SNN | Binary 1-bit | Metric Vector Sheet | [OK] | missing |
| X1Y0Z0 | Closed-Form CfC | Binary 1-bit | Metric Vector Sheet | [OK] | missing |
| X2Y0Z0 | Spiking sLTC | Binary 1-bit | Metric Vector Sheet | [OK] | missing |
| X3Y0Z0 | Mamba / S4 SSM | Binary 1-bit | Metric Vector Sheet | [ADAPT] | missing |
| X4Y0Z0 | Modern Hopfield | Binary 1-bit | Metric Vector Sheet | [ADAPT] | missing |
| X5Y0Z0 | KAN Spline-LUT | Binary 1-bit | Metric Vector Sheet | [EXCL] | missing |
| X6Y0Z0 | dCaAP 2-Comp | Binary 1-bit | Metric Vector Sheet | [OK] | missing |
| X7Y0Z0 | Active Inf PC | Binary 1-bit | Metric Vector Sheet | [ADAPT] | missing |
| X8Y0Z0 | VSA / HDC Bind | Binary 1-bit | Metric Vector Sheet | [OK] | missing |
| X9Y0Z0 | NCA / Chemoton | Binary 1-bit | Metric Vector Sheet | [ADAPT] | missing |
| X0Y1Z0 | LIF/AdEx SNN | Ternary b1.58 | Metric Vector Sheet | [OK] | missing |
| X1Y1Z0 | Closed-Form CfC | Ternary b1.58 | Metric Vector Sheet | [OK] | missing |
| X2Y1Z0 | Spiking sLTC | Ternary b1.58 | Metric Vector Sheet | [OK] | missing |
| X3Y1Z0 | Mamba / S4 SSM | Ternary b1.58 | Metric Vector Sheet | [ADAPT] | missing |
| X4Y1Z0 | Modern Hopfield | Ternary b1.58 | Metric Vector Sheet | [ADAPT] | missing |
| X5Y1Z0 | KAN Spline-LUT | Ternary b1.58 | Metric Vector Sheet | [ADAPT] | missing |
| X6Y1Z0 | dCaAP 2-Comp | Ternary b1.58 | Metric Vector Sheet | [OK] | missing |
| X7Y1Z0 | Active Inf PC | Ternary b1.58 | Metric Vector Sheet | [ADAPT] | missing |
| X8Y1Z0 | VSA / HDC Bind | Ternary b1.58 | Metric Vector Sheet | [OK] | missing |
| X9Y1Z0 | NCA / Chemoton | Ternary b1.58 | Metric Vector Sheet | [ADAPT] | missing |
| X0Y2Z0 | LIF/AdEx SNN | int4 Group | Metric Vector Sheet | [OK] | missing |
| X1Y2Z0 | Closed-Form CfC | int4 Group | Metric Vector Sheet | [OK] | missing |
| X2Y2Z0 | Spiking sLTC | int4 Group | Metric Vector Sheet | [OK] | missing |
| X3Y2Z0 | Mamba / S4 SSM | int4 Group | Metric Vector Sheet | [OK] | missing |
| X4Y2Z0 | Modern Hopfield | int4 Group | Metric Vector Sheet | [OK] | missing |
| X5Y2Z0 | KAN Spline-LUT | int4 Group | Metric Vector Sheet | [ADAPT] | missing |
| X6Y2Z0 | dCaAP 2-Comp | int4 Group | Metric Vector Sheet | [OK] | missing |
| X7Y2Z0 | Active Inf PC | int4 Group | Metric Vector Sheet | [OK] | missing |
| X8Y2Z0 | VSA / HDC Bind | int4 Group | Metric Vector Sheet | [OK] | missing |
| X9Y2Z0 | NCA / Chemoton | int4 Group | Metric Vector Sheet | [OK] | missing |
| X0Y3Z0 | LIF/AdEx SNN | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X1Y3Z0 | Closed-Form CfC | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X2Y3Z0 | Spiking sLTC | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X3Y3Z0 | Mamba / S4 SSM | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X4Y3Z0 | Modern Hopfield | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X5Y3Z0 | KAN Spline-LUT | NF4 Quantile | Metric Vector Sheet | [ADAPT] | missing |
| X6Y3Z0 | dCaAP 2-Comp | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X7Y3Z0 | Active Inf PC | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X8Y3Z0 | VSA / HDC Bind | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X9Y3Z0 | NCA / Chemoton | NF4 Quantile | Metric Vector Sheet | [OK] | missing |
| X0Y4Z0 | LIF/AdEx SNN | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X1Y4Z0 | Closed-Form CfC | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X2Y4Z0 | Spiking sLTC | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X3Y4Z0 | Mamba / S4 SSM | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X4Y4Z0 | Modern Hopfield | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X5Y4Z0 | KAN Spline-LUT | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X6Y4Z0 | dCaAP 2-Comp | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X7Y4Z0 | Active Inf PC | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X8Y4Z0 | VSA / HDC Bind | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X9Y4Z0 | NCA / Chemoton | MXFP4 Shared | Metric Vector Sheet | [OK] | missing |
| X0Y5Z0 | LIF/AdEx SNN | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X1Y5Z0 | Closed-Form CfC | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X2Y5Z0 | Spiking sLTC | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X3Y5Z0 | Mamba / S4 SSM | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X4Y5Z0 | Modern Hopfield | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X5Y5Z0 | KAN Spline-LUT | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X6Y5Z0 | dCaAP 2-Comp | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X7Y5Z0 | Active Inf PC | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X8Y5Z0 | VSA / HDC Bind | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X9Y5Z0 | NCA / Chemoton | int8 Symmetric | Metric Vector Sheet | [OK] | missing |
| X0Y6Z0 | LIF/AdEx SNN | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X1Y6Z0 | Closed-Form CfC | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X2Y6Z0 | Spiking sLTC | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X3Y6Z0 | Mamba / S4 SSM | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X4Y6Z0 | Modern Hopfield | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X5Y6Z0 | KAN Spline-LUT | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X6Y6Z0 | dCaAP 2-Comp | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X7Y6Z0 | Active Inf PC | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X8Y6Z0 | VSA / HDC Bind | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X9Y6Z0 | NCA / Chemoton | FP8 / MXFP8 | Metric Vector Sheet | [OK] | missing |
| X0Y7Z0 | LIF/AdEx SNN | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X1Y7Z0 | Closed-Form CfC | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X2Y7Z0 | Spiking sLTC | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X3Y7Z0 | Mamba / S4 SSM | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X4Y7Z0 | Modern Hopfield | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X5Y7Z0 | KAN Spline-LUT | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X6Y7Z0 | dCaAP 2-Comp | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X7Y7Z0 | Active Inf PC | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X8Y7Z0 | VSA / HDC Bind | FP16 / BF16 | Metric Vector Sheet | [OVER] | missing |
| X9Y7Z0 | NCA / Chemoton | FP16 / BF16 | Metric Vector Sheet | [OK] | missing |
| X0Y8Z0 | LIF/AdEx SNN | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X1Y8Z0 | Closed-Form CfC | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X2Y8Z0 | Spiking sLTC | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X3Y8Z0 | Mamba / S4 SSM | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X4Y8Z0 | Modern Hopfield | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X5Y8Z0 | KAN Spline-LUT | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X6Y8Z0 | dCaAP 2-Comp | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X7Y8Z0 | Active Inf PC | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X8Y8Z0 | VSA / HDC Bind | FP32 / Q16.16 | Metric Vector Sheet | [OVER] | missing |
| X9Y8Z0 | NCA / Chemoton | FP32 / Q16.16 | Metric Vector Sheet | [OK] | missing |
| X0Y9Z0 | LIF/AdEx SNN | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X1Y9Z0 | Closed-Form CfC | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X2Y9Z0 | Spiking sLTC | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X3Y9Z0 | Mamba / S4 SSM | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X4Y9Z0 | Modern Hopfield | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X5Y9Z0 | KAN Spline-LUT | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X6Y9Z0 | dCaAP 2-Comp | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X7Y9Z0 | Active Inf PC | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X8Y9Z0 | VSA / HDC Bind | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X9Y9Z0 | NCA / Chemoton | Hetero + StochR | Metric Vector Sheet | [OK] | missing |
| X0Y0Z1 | LIF/AdEx SNN | Binary 1-bit | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y0Z1 | Closed-Form CfC | Binary 1-bit | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y0Z1 | Spiking sLTC | Binary 1-bit | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y0Z1 | Mamba / S4 SSM | Binary 1-bit | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X4Y0Z1 | Modern Hopfield | Binary 1-bit | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X5Y0Z1 | KAN Spline-LUT | Binary 1-bit | 3D Distance-Delay Wiring | [EXCL] | missing |
| X6Y0Z1 | dCaAP 2-Comp | Binary 1-bit | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y0Z1 | Active Inf PC | Binary 1-bit | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X8Y0Z1 | VSA / HDC Bind | Binary 1-bit | 3D Distance-Delay Wiring | [OK] | missing |
| X9Y0Z1 | NCA / Chemoton | Binary 1-bit | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X0Y1Z1 | LIF/AdEx SNN | Ternary b1.58 | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y1Z1 | Closed-Form CfC | Ternary b1.58 | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y1Z1 | Spiking sLTC | Ternary b1.58 | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y1Z1 | Mamba / S4 SSM | Ternary b1.58 | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X4Y1Z1 | Modern Hopfield | Ternary b1.58 | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X5Y1Z1 | KAN Spline-LUT | Ternary b1.58 | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X6Y1Z1 | dCaAP 2-Comp | Ternary b1.58 | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y1Z1 | Active Inf PC | Ternary b1.58 | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X8Y1Z1 | VSA / HDC Bind | Ternary b1.58 | 3D Distance-Delay Wiring | [OK] | missing |
| X9Y1Z1 | NCA / Chemoton | Ternary b1.58 | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X0Y2Z1 | LIF/AdEx SNN | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y2Z1 | Closed-Form CfC | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y2Z1 | Spiking sLTC | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y2Z1 | Mamba / S4 SSM | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X4Y2Z1 | Modern Hopfield | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X5Y2Z1 | KAN Spline-LUT | int4 Group | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X6Y2Z1 | dCaAP 2-Comp | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y2Z1 | Active Inf PC | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X8Y2Z1 | VSA / HDC Bind | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X9Y2Z1 | NCA / Chemoton | int4 Group | 3D Distance-Delay Wiring | [OK] | missing |
| X0Y3Z1 | LIF/AdEx SNN | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y3Z1 | Closed-Form CfC | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y3Z1 | Spiking sLTC | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y3Z1 | Mamba / S4 SSM | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X4Y3Z1 | Modern Hopfield | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X5Y3Z1 | KAN Spline-LUT | NF4 Quantile | 3D Distance-Delay Wiring | [ADAPT] | missing |
| X6Y3Z1 | dCaAP 2-Comp | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y3Z1 | Active Inf PC | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X8Y3Z1 | VSA / HDC Bind | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X9Y3Z1 | NCA / Chemoton | NF4 Quantile | 3D Distance-Delay Wiring | [OK] | missing |
| X0Y4Z1 | LIF/AdEx SNN | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y4Z1 | Closed-Form CfC | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y4Z1 | Spiking sLTC | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y4Z1 | Mamba / S4 SSM | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X4Y4Z1 | Modern Hopfield | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X5Y4Z1 | KAN Spline-LUT | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X6Y4Z1 | dCaAP 2-Comp | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y4Z1 | Active Inf PC | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X8Y4Z1 | VSA / HDC Bind | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X9Y4Z1 | NCA / Chemoton | MXFP4 Shared | 3D Distance-Delay Wiring | [OK] | missing |
| X0Y5Z1 | LIF/AdEx SNN | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y5Z1 | Closed-Form CfC | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y5Z1 | Spiking sLTC | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y5Z1 | Mamba / S4 SSM | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X4Y5Z1 | Modern Hopfield | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X5Y5Z1 | KAN Spline-LUT | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X6Y5Z1 | dCaAP 2-Comp | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y5Z1 | Active Inf PC | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X8Y5Z1 | VSA / HDC Bind | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X9Y5Z1 | NCA / Chemoton | int8 Symmetric | 3D Distance-Delay Wiring | [OK] | missing |
| X0Y6Z1 | LIF/AdEx SNN | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y6Z1 | Closed-Form CfC | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y6Z1 | Spiking sLTC | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y6Z1 | Mamba / S4 SSM | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X4Y6Z1 | Modern Hopfield | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X5Y6Z1 | KAN Spline-LUT | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X6Y6Z1 | dCaAP 2-Comp | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y6Z1 | Active Inf PC | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X8Y6Z1 | VSA / HDC Bind | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X9Y6Z1 | NCA / Chemoton | FP8 / MXFP8 | 3D Distance-Delay Wiring | [OK] | missing |
| X0Y7Z1 | LIF/AdEx SNN | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y7Z1 | Closed-Form CfC | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y7Z1 | Spiking sLTC | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y7Z1 | Mamba / S4 SSM | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X4Y7Z1 | Modern Hopfield | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X5Y7Z1 | KAN Spline-LUT | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X6Y7Z1 | dCaAP 2-Comp | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y7Z1 | Active Inf PC | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X8Y7Z1 | VSA / HDC Bind | FP16 / BF16 | 3D Distance-Delay Wiring | [OVER] | missing |
| X9Y7Z1 | NCA / Chemoton | FP16 / BF16 | 3D Distance-Delay Wiring | [OK] | missing |
| X0Y8Z1 | LIF/AdEx SNN | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y8Z1 | Closed-Form CfC | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y8Z1 | Spiking sLTC | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y8Z1 | Mamba / S4 SSM | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X4Y8Z1 | Modern Hopfield | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X5Y8Z1 | KAN Spline-LUT | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X6Y8Z1 | dCaAP 2-Comp | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y8Z1 | Active Inf PC | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X8Y8Z1 | VSA / HDC Bind | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OVER] | missing |
| X9Y8Z1 | NCA / Chemoton | FP32 / Q16.16 | 3D Distance-Delay Wiring | [OK] | missing |
| X0Y9Z1 | LIF/AdEx SNN | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X1Y9Z1 | Closed-Form CfC | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X2Y9Z1 | Spiking sLTC | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X3Y9Z1 | Mamba / S4 SSM | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X4Y9Z1 | Modern Hopfield | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X5Y9Z1 | KAN Spline-LUT | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X6Y9Z1 | dCaAP 2-Comp | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X7Y9Z1 | Active Inf PC | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X8Y9Z1 | VSA / HDC Bind | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X9Y9Z1 | NCA / Chemoton | Hetero + StochR | 3D Distance-Delay Wiring | [OK] | missing |
| X0Y0Z2 | LIF/AdEx SNN | Binary 1-bit | Watts-Strogatz Small-World | [OK] | missing |
| X1Y0Z2 | Closed-Form CfC | Binary 1-bit | Watts-Strogatz Small-World | [OK] | missing |
| X2Y0Z2 | Spiking sLTC | Binary 1-bit | Watts-Strogatz Small-World | [OK] | missing |
| X3Y0Z2 | Mamba / S4 SSM | Binary 1-bit | Watts-Strogatz Small-World | [ADAPT] | missing |
| X4Y0Z2 | Modern Hopfield | Binary 1-bit | Watts-Strogatz Small-World | [ADAPT] | missing |
| X5Y0Z2 | KAN Spline-LUT | Binary 1-bit | Watts-Strogatz Small-World | [EXCL] | missing |
| X6Y0Z2 | dCaAP 2-Comp | Binary 1-bit | Watts-Strogatz Small-World | [OK] | missing |
| X7Y0Z2 | Active Inf PC | Binary 1-bit | Watts-Strogatz Small-World | [ADAPT] | missing |
| X8Y0Z2 | VSA / HDC Bind | Binary 1-bit | Watts-Strogatz Small-World | [OK] | missing |
| X9Y0Z2 | NCA / Chemoton | Binary 1-bit | Watts-Strogatz Small-World | [ADAPT] | missing |
| X0Y1Z2 | LIF/AdEx SNN | Ternary b1.58 | Watts-Strogatz Small-World | [OK] | missing |
| X1Y1Z2 | Closed-Form CfC | Ternary b1.58 | Watts-Strogatz Small-World | [OK] | missing |
| X2Y1Z2 | Spiking sLTC | Ternary b1.58 | Watts-Strogatz Small-World | [OK] | missing |
| X3Y1Z2 | Mamba / S4 SSM | Ternary b1.58 | Watts-Strogatz Small-World | [ADAPT] | missing |
| X4Y1Z2 | Modern Hopfield | Ternary b1.58 | Watts-Strogatz Small-World | [ADAPT] | missing |
| X5Y1Z2 | KAN Spline-LUT | Ternary b1.58 | Watts-Strogatz Small-World | [ADAPT] | missing |
| X6Y1Z2 | dCaAP 2-Comp | Ternary b1.58 | Watts-Strogatz Small-World | [OK] | missing |
| X7Y1Z2 | Active Inf PC | Ternary b1.58 | Watts-Strogatz Small-World | [ADAPT] | missing |
| X8Y1Z2 | VSA / HDC Bind | Ternary b1.58 | Watts-Strogatz Small-World | [OK] | missing |
| X9Y1Z2 | NCA / Chemoton | Ternary b1.58 | Watts-Strogatz Small-World | [ADAPT] | missing |
| X0Y2Z2 | LIF/AdEx SNN | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X1Y2Z2 | Closed-Form CfC | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X2Y2Z2 | Spiking sLTC | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X3Y2Z2 | Mamba / S4 SSM | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X4Y2Z2 | Modern Hopfield | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X5Y2Z2 | KAN Spline-LUT | int4 Group | Watts-Strogatz Small-World | [ADAPT] | missing |
| X6Y2Z2 | dCaAP 2-Comp | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X7Y2Z2 | Active Inf PC | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X8Y2Z2 | VSA / HDC Bind | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X9Y2Z2 | NCA / Chemoton | int4 Group | Watts-Strogatz Small-World | [OK] | missing |
| X0Y3Z2 | LIF/AdEx SNN | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X1Y3Z2 | Closed-Form CfC | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X2Y3Z2 | Spiking sLTC | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X3Y3Z2 | Mamba / S4 SSM | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X4Y3Z2 | Modern Hopfield | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X5Y3Z2 | KAN Spline-LUT | NF4 Quantile | Watts-Strogatz Small-World | [ADAPT] | missing |
| X6Y3Z2 | dCaAP 2-Comp | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X7Y3Z2 | Active Inf PC | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X8Y3Z2 | VSA / HDC Bind | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X9Y3Z2 | NCA / Chemoton | NF4 Quantile | Watts-Strogatz Small-World | [OK] | missing |
| X0Y4Z2 | LIF/AdEx SNN | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X1Y4Z2 | Closed-Form CfC | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X2Y4Z2 | Spiking sLTC | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X3Y4Z2 | Mamba / S4 SSM | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X4Y4Z2 | Modern Hopfield | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X5Y4Z2 | KAN Spline-LUT | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X6Y4Z2 | dCaAP 2-Comp | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X7Y4Z2 | Active Inf PC | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X8Y4Z2 | VSA / HDC Bind | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X9Y4Z2 | NCA / Chemoton | MXFP4 Shared | Watts-Strogatz Small-World | [OK] | missing |
| X0Y5Z2 | LIF/AdEx SNN | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X1Y5Z2 | Closed-Form CfC | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X2Y5Z2 | Spiking sLTC | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X3Y5Z2 | Mamba / S4 SSM | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X4Y5Z2 | Modern Hopfield | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X5Y5Z2 | KAN Spline-LUT | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X6Y5Z2 | dCaAP 2-Comp | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X7Y5Z2 | Active Inf PC | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X8Y5Z2 | VSA / HDC Bind | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X9Y5Z2 | NCA / Chemoton | int8 Symmetric | Watts-Strogatz Small-World | [OK] | missing |
| X0Y6Z2 | LIF/AdEx SNN | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X1Y6Z2 | Closed-Form CfC | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X2Y6Z2 | Spiking sLTC | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X3Y6Z2 | Mamba / S4 SSM | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X4Y6Z2 | Modern Hopfield | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X5Y6Z2 | KAN Spline-LUT | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X6Y6Z2 | dCaAP 2-Comp | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X7Y6Z2 | Active Inf PC | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X8Y6Z2 | VSA / HDC Bind | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X9Y6Z2 | NCA / Chemoton | FP8 / MXFP8 | Watts-Strogatz Small-World | [OK] | missing |
| X0Y7Z2 | LIF/AdEx SNN | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X1Y7Z2 | Closed-Form CfC | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X2Y7Z2 | Spiking sLTC | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X3Y7Z2 | Mamba / S4 SSM | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X4Y7Z2 | Modern Hopfield | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X5Y7Z2 | KAN Spline-LUT | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X6Y7Z2 | dCaAP 2-Comp | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X7Y7Z2 | Active Inf PC | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X8Y7Z2 | VSA / HDC Bind | FP16 / BF16 | Watts-Strogatz Small-World | [OVER] | missing |
| X9Y7Z2 | NCA / Chemoton | FP16 / BF16 | Watts-Strogatz Small-World | [OK] | missing |
| X0Y8Z2 | LIF/AdEx SNN | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X1Y8Z2 | Closed-Form CfC | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X2Y8Z2 | Spiking sLTC | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X3Y8Z2 | Mamba / S4 SSM | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X4Y8Z2 | Modern Hopfield | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X5Y8Z2 | KAN Spline-LUT | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X6Y8Z2 | dCaAP 2-Comp | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X7Y8Z2 | Active Inf PC | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X8Y8Z2 | VSA / HDC Bind | FP32 / Q16.16 | Watts-Strogatz Small-World | [OVER] | missing |
| X9Y8Z2 | NCA / Chemoton | FP32 / Q16.16 | Watts-Strogatz Small-World | [OK] | missing |
| X0Y9Z2 | LIF/AdEx SNN | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X1Y9Z2 | Closed-Form CfC | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X2Y9Z2 | Spiking sLTC | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X3Y9Z2 | Mamba / S4 SSM | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X4Y9Z2 | Modern Hopfield | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X5Y9Z2 | KAN Spline-LUT | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X6Y9Z2 | dCaAP 2-Comp | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X7Y9Z2 | Active Inf PC | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X8Y9Z2 | VSA / HDC Bind | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X9Y9Z2 | NCA / Chemoton | Hetero + StochR | Watts-Strogatz Small-World | [OK] | missing |
| X0Y0Z3 | LIF/AdEx SNN | Binary 1-bit | Hub-and-Sphere Modular | [OK] | missing |
| X1Y0Z3 | Closed-Form CfC | Binary 1-bit | Hub-and-Sphere Modular | [OK] | missing |
| X2Y0Z3 | Spiking sLTC | Binary 1-bit | Hub-and-Sphere Modular | [OK] | missing |
| X3Y0Z3 | Mamba / S4 SSM | Binary 1-bit | Hub-and-Sphere Modular | [ADAPT] | missing |
| X4Y0Z3 | Modern Hopfield | Binary 1-bit | Hub-and-Sphere Modular | [ADAPT] | missing |
| X5Y0Z3 | KAN Spline-LUT | Binary 1-bit | Hub-and-Sphere Modular | [EXCL] | missing |
| X6Y0Z3 | dCaAP 2-Comp | Binary 1-bit | Hub-and-Sphere Modular | [OK] | missing |
| X7Y0Z3 | Active Inf PC | Binary 1-bit | Hub-and-Sphere Modular | [ADAPT] | missing |
| X8Y0Z3 | VSA / HDC Bind | Binary 1-bit | Hub-and-Sphere Modular | [OK] | missing |
| X9Y0Z3 | NCA / Chemoton | Binary 1-bit | Hub-and-Sphere Modular | [ADAPT] | missing |
| X0Y1Z3 | LIF/AdEx SNN | Ternary b1.58 | Hub-and-Sphere Modular | [OK] | missing |
| X1Y1Z3 | Closed-Form CfC | Ternary b1.58 | Hub-and-Sphere Modular | [OK] | missing |
| X2Y1Z3 | Spiking sLTC | Ternary b1.58 | Hub-and-Sphere Modular | [OK] | missing |
| X3Y1Z3 | Mamba / S4 SSM | Ternary b1.58 | Hub-and-Sphere Modular | [ADAPT] | missing |
| X4Y1Z3 | Modern Hopfield | Ternary b1.58 | Hub-and-Sphere Modular | [ADAPT] | missing |
| X5Y1Z3 | KAN Spline-LUT | Ternary b1.58 | Hub-and-Sphere Modular | [ADAPT] | missing |
| X6Y1Z3 | dCaAP 2-Comp | Ternary b1.58 | Hub-and-Sphere Modular | [OK] | missing |
| X7Y1Z3 | Active Inf PC | Ternary b1.58 | Hub-and-Sphere Modular | [ADAPT] | missing |
| X8Y1Z3 | VSA / HDC Bind | Ternary b1.58 | Hub-and-Sphere Modular | [OK] | missing |
| X9Y1Z3 | NCA / Chemoton | Ternary b1.58 | Hub-and-Sphere Modular | [ADAPT] | missing |
| X0Y2Z3 | LIF/AdEx SNN | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X1Y2Z3 | Closed-Form CfC | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X2Y2Z3 | Spiking sLTC | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X3Y2Z3 | Mamba / S4 SSM | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X4Y2Z3 | Modern Hopfield | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X5Y2Z3 | KAN Spline-LUT | int4 Group | Hub-and-Sphere Modular | [ADAPT] | missing |
| X6Y2Z3 | dCaAP 2-Comp | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X7Y2Z3 | Active Inf PC | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X8Y2Z3 | VSA / HDC Bind | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X9Y2Z3 | NCA / Chemoton | int4 Group | Hub-and-Sphere Modular | [OK] | missing |
| X0Y3Z3 | LIF/AdEx SNN | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X1Y3Z3 | Closed-Form CfC | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X2Y3Z3 | Spiking sLTC | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X3Y3Z3 | Mamba / S4 SSM | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X4Y3Z3 | Modern Hopfield | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X5Y3Z3 | KAN Spline-LUT | NF4 Quantile | Hub-and-Sphere Modular | [ADAPT] | missing |
| X6Y3Z3 | dCaAP 2-Comp | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X7Y3Z3 | Active Inf PC | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X8Y3Z3 | VSA / HDC Bind | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X9Y3Z3 | NCA / Chemoton | NF4 Quantile | Hub-and-Sphere Modular | [OK] | missing |
| X0Y4Z3 | LIF/AdEx SNN | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X1Y4Z3 | Closed-Form CfC | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X2Y4Z3 | Spiking sLTC | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X3Y4Z3 | Mamba / S4 SSM | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X4Y4Z3 | Modern Hopfield | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X5Y4Z3 | KAN Spline-LUT | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X6Y4Z3 | dCaAP 2-Comp | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X7Y4Z3 | Active Inf PC | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X8Y4Z3 | VSA / HDC Bind | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X9Y4Z3 | NCA / Chemoton | MXFP4 Shared | Hub-and-Sphere Modular | [OK] | missing |
| X0Y5Z3 | LIF/AdEx SNN | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X1Y5Z3 | Closed-Form CfC | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X2Y5Z3 | Spiking sLTC | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X3Y5Z3 | Mamba / S4 SSM | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X4Y5Z3 | Modern Hopfield | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X5Y5Z3 | KAN Spline-LUT | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X6Y5Z3 | dCaAP 2-Comp | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X7Y5Z3 | Active Inf PC | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X8Y5Z3 | VSA / HDC Bind | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X9Y5Z3 | NCA / Chemoton | int8 Symmetric | Hub-and-Sphere Modular | [OK] | missing |
| X0Y6Z3 | LIF/AdEx SNN | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X1Y6Z3 | Closed-Form CfC | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X2Y6Z3 | Spiking sLTC | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X3Y6Z3 | Mamba / S4 SSM | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X4Y6Z3 | Modern Hopfield | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X5Y6Z3 | KAN Spline-LUT | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X6Y6Z3 | dCaAP 2-Comp | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X7Y6Z3 | Active Inf PC | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X8Y6Z3 | VSA / HDC Bind | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X9Y6Z3 | NCA / Chemoton | FP8 / MXFP8 | Hub-and-Sphere Modular | [OK] | missing |
| X0Y7Z3 | LIF/AdEx SNN | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X1Y7Z3 | Closed-Form CfC | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X2Y7Z3 | Spiking sLTC | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X3Y7Z3 | Mamba / S4 SSM | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X4Y7Z3 | Modern Hopfield | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X5Y7Z3 | KAN Spline-LUT | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X6Y7Z3 | dCaAP 2-Comp | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X7Y7Z3 | Active Inf PC | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X8Y7Z3 | VSA / HDC Bind | FP16 / BF16 | Hub-and-Sphere Modular | [OVER] | missing |
| X9Y7Z3 | NCA / Chemoton | FP16 / BF16 | Hub-and-Sphere Modular | [OK] | missing |
| X0Y8Z3 | LIF/AdEx SNN | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X1Y8Z3 | Closed-Form CfC | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X2Y8Z3 | Spiking sLTC | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X3Y8Z3 | Mamba / S4 SSM | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X4Y8Z3 | Modern Hopfield | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X5Y8Z3 | KAN Spline-LUT | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X6Y8Z3 | dCaAP 2-Comp | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X7Y8Z3 | Active Inf PC | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X8Y8Z3 | VSA / HDC Bind | FP32 / Q16.16 | Hub-and-Sphere Modular | [OVER] | missing |
| X9Y8Z3 | NCA / Chemoton | FP32 / Q16.16 | Hub-and-Sphere Modular | [OK] | missing |
| X0Y9Z3 | LIF/AdEx SNN | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X1Y9Z3 | Closed-Form CfC | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X2Y9Z3 | Spiking sLTC | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X3Y9Z3 | Mamba / S4 SSM | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X4Y9Z3 | Modern Hopfield | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X5Y9Z3 | KAN Spline-LUT | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X6Y9Z3 | dCaAP 2-Comp | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X7Y9Z3 | Active Inf PC | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X8Y9Z3 | VSA / HDC Bind | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X9Y9Z3 | NCA / Chemoton | Hetero + StochR | Hub-and-Sphere Modular | [OK] | missing |
| X0Y0Z4 | LIF/AdEx SNN | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X1Y0Z4 | Closed-Form CfC | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X2Y0Z4 | Spiking sLTC | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X3Y0Z4 | Mamba / S4 SSM | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X4Y0Z4 | Modern Hopfield | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X5Y0Z4 | KAN Spline-LUT | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X6Y0Z4 | dCaAP 2-Comp | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X7Y0Z4 | Active Inf PC | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X8Y0Z4 | VSA / HDC Bind | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X9Y0Z4 | NCA / Chemoton | Binary 1-bit | Hyperbolic Tree Manifold | [EXCL] | missing |
| X0Y1Z4 | LIF/AdEx SNN | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X1Y1Z4 | Closed-Form CfC | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X2Y1Z4 | Spiking sLTC | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X3Y1Z4 | Mamba / S4 SSM | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X4Y1Z4 | Modern Hopfield | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X5Y1Z4 | KAN Spline-LUT | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X6Y1Z4 | dCaAP 2-Comp | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X7Y1Z4 | Active Inf PC | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X8Y1Z4 | VSA / HDC Bind | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X9Y1Z4 | NCA / Chemoton | Ternary b1.58 | Hyperbolic Tree Manifold | [EXCL] | missing |
| X0Y2Z4 | LIF/AdEx SNN | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X1Y2Z4 | Closed-Form CfC | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X2Y2Z4 | Spiking sLTC | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X3Y2Z4 | Mamba / S4 SSM | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X4Y2Z4 | Modern Hopfield | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X5Y2Z4 | KAN Spline-LUT | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X6Y2Z4 | dCaAP 2-Comp | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X7Y2Z4 | Active Inf PC | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X8Y2Z4 | VSA / HDC Bind | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X9Y2Z4 | NCA / Chemoton | int4 Group | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X0Y3Z4 | LIF/AdEx SNN | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X1Y3Z4 | Closed-Form CfC | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X2Y3Z4 | Spiking sLTC | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X3Y3Z4 | Mamba / S4 SSM | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X4Y3Z4 | Modern Hopfield | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X5Y3Z4 | KAN Spline-LUT | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X6Y3Z4 | dCaAP 2-Comp | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X7Y3Z4 | Active Inf PC | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X8Y3Z4 | VSA / HDC Bind | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X9Y3Z4 | NCA / Chemoton | NF4 Quantile | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X0Y4Z4 | LIF/AdEx SNN | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X1Y4Z4 | Closed-Form CfC | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X2Y4Z4 | Spiking sLTC | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X3Y4Z4 | Mamba / S4 SSM | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X4Y4Z4 | Modern Hopfield | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X5Y4Z4 | KAN Spline-LUT | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X6Y4Z4 | dCaAP 2-Comp | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X7Y4Z4 | Active Inf PC | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X8Y4Z4 | VSA / HDC Bind | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X9Y4Z4 | NCA / Chemoton | MXFP4 Shared | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X0Y5Z4 | LIF/AdEx SNN | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X1Y5Z4 | Closed-Form CfC | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X2Y5Z4 | Spiking sLTC | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X3Y5Z4 | Mamba / S4 SSM | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X4Y5Z4 | Modern Hopfield | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X5Y5Z4 | KAN Spline-LUT | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X6Y5Z4 | dCaAP 2-Comp | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X7Y5Z4 | Active Inf PC | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X8Y5Z4 | VSA / HDC Bind | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X9Y5Z4 | NCA / Chemoton | int8 Symmetric | Hyperbolic Tree Manifold | [ADAPT] | missing |
| X0Y6Z4 | LIF/AdEx SNN | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X1Y6Z4 | Closed-Form CfC | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X2Y6Z4 | Spiking sLTC | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X3Y6Z4 | Mamba / S4 SSM | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X4Y6Z4 | Modern Hopfield | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X5Y6Z4 | KAN Spline-LUT | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X6Y6Z4 | dCaAP 2-Comp | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X7Y6Z4 | Active Inf PC | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X8Y6Z4 | VSA / HDC Bind | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X9Y6Z4 | NCA / Chemoton | FP8 / MXFP8 | Hyperbolic Tree Manifold | [OK] | missing |
| X0Y7Z4 | LIF/AdEx SNN | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X1Y7Z4 | Closed-Form CfC | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X2Y7Z4 | Spiking sLTC | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X3Y7Z4 | Mamba / S4 SSM | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X4Y7Z4 | Modern Hopfield | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X5Y7Z4 | KAN Spline-LUT | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X6Y7Z4 | dCaAP 2-Comp | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X7Y7Z4 | Active Inf PC | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X8Y7Z4 | VSA / HDC Bind | FP16 / BF16 | Hyperbolic Tree Manifold | [OVER] | missing |
| X9Y7Z4 | NCA / Chemoton | FP16 / BF16 | Hyperbolic Tree Manifold | [OK] | missing |
| X0Y8Z4 | LIF/AdEx SNN | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X1Y8Z4 | Closed-Form CfC | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X2Y8Z4 | Spiking sLTC | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X3Y8Z4 | Mamba / S4 SSM | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X4Y8Z4 | Modern Hopfield | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X5Y8Z4 | KAN Spline-LUT | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X6Y8Z4 | dCaAP 2-Comp | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X7Y8Z4 | Active Inf PC | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X8Y8Z4 | VSA / HDC Bind | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OVER] | missing |
| X9Y8Z4 | NCA / Chemoton | FP32 / Q16.16 | Hyperbolic Tree Manifold | [OK] | missing |
| X0Y9Z4 | LIF/AdEx SNN | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X1Y9Z4 | Closed-Form CfC | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X2Y9Z4 | Spiking sLTC | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X3Y9Z4 | Mamba / S4 SSM | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X4Y9Z4 | Modern Hopfield | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X5Y9Z4 | KAN Spline-LUT | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X6Y9Z4 | dCaAP 2-Comp | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X7Y9Z4 | Active Inf PC | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X8Y9Z4 | VSA / HDC Bind | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X9Y9Z4 | NCA / Chemoton | Hetero + StochR | Hyperbolic Tree Manifold | [OK] | missing |
| X0Y0Z5 | LIF/AdEx SNN | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X1Y0Z5 | Closed-Form CfC | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X2Y0Z5 | Spiking sLTC | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X3Y0Z5 | Mamba / S4 SSM | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X4Y0Z5 | Modern Hopfield | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X5Y0Z5 | KAN Spline-LUT | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X6Y0Z5 | dCaAP 2-Comp | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X7Y0Z5 | Active Inf PC | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X8Y0Z5 | VSA / HDC Bind | Binary 1-bit | Toroidal / Ring Attractor | [OK] | missing |
| X9Y0Z5 | NCA / Chemoton | Binary 1-bit | Toroidal / Ring Attractor | [EXCL] | missing |
| X0Y1Z5 | LIF/AdEx SNN | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X1Y1Z5 | Closed-Form CfC | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X2Y1Z5 | Spiking sLTC | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X3Y1Z5 | Mamba / S4 SSM | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X4Y1Z5 | Modern Hopfield | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X5Y1Z5 | KAN Spline-LUT | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X6Y1Z5 | dCaAP 2-Comp | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X7Y1Z5 | Active Inf PC | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X8Y1Z5 | VSA / HDC Bind | Ternary b1.58 | Toroidal / Ring Attractor | [OK] | missing |
| X9Y1Z5 | NCA / Chemoton | Ternary b1.58 | Toroidal / Ring Attractor | [ADAPT] | missing |
| X0Y2Z5 | LIF/AdEx SNN | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X1Y2Z5 | Closed-Form CfC | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X2Y2Z5 | Spiking sLTC | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X3Y2Z5 | Mamba / S4 SSM | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X4Y2Z5 | Modern Hopfield | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X5Y2Z5 | KAN Spline-LUT | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X6Y2Z5 | dCaAP 2-Comp | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X7Y2Z5 | Active Inf PC | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X8Y2Z5 | VSA / HDC Bind | int4 Group | Toroidal / Ring Attractor | [OK] | missing |
| X9Y2Z5 | NCA / Chemoton | int4 Group | Toroidal / Ring Attractor | [ADAPT] | missing |
| X0Y3Z5 | LIF/AdEx SNN | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X1Y3Z5 | Closed-Form CfC | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X2Y3Z5 | Spiking sLTC | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X3Y3Z5 | Mamba / S4 SSM | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X4Y3Z5 | Modern Hopfield | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X5Y3Z5 | KAN Spline-LUT | NF4 Quantile | Toroidal / Ring Attractor | [ADAPT] | missing |
| X6Y3Z5 | dCaAP 2-Comp | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X7Y3Z5 | Active Inf PC | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X8Y3Z5 | VSA / HDC Bind | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X9Y3Z5 | NCA / Chemoton | NF4 Quantile | Toroidal / Ring Attractor | [OK] | missing |
| X0Y4Z5 | LIF/AdEx SNN | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X1Y4Z5 | Closed-Form CfC | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X2Y4Z5 | Spiking sLTC | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X3Y4Z5 | Mamba / S4 SSM | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X4Y4Z5 | Modern Hopfield | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X5Y4Z5 | KAN Spline-LUT | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X6Y4Z5 | dCaAP 2-Comp | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X7Y4Z5 | Active Inf PC | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X8Y4Z5 | VSA / HDC Bind | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X9Y4Z5 | NCA / Chemoton | MXFP4 Shared | Toroidal / Ring Attractor | [OK] | missing |
| X0Y5Z5 | LIF/AdEx SNN | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X1Y5Z5 | Closed-Form CfC | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X2Y5Z5 | Spiking sLTC | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X3Y5Z5 | Mamba / S4 SSM | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X4Y5Z5 | Modern Hopfield | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X5Y5Z5 | KAN Spline-LUT | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X6Y5Z5 | dCaAP 2-Comp | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X7Y5Z5 | Active Inf PC | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X8Y5Z5 | VSA / HDC Bind | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X9Y5Z5 | NCA / Chemoton | int8 Symmetric | Toroidal / Ring Attractor | [OK] | missing |
| X0Y6Z5 | LIF/AdEx SNN | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X1Y6Z5 | Closed-Form CfC | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X2Y6Z5 | Spiking sLTC | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X3Y6Z5 | Mamba / S4 SSM | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X4Y6Z5 | Modern Hopfield | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X5Y6Z5 | KAN Spline-LUT | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X6Y6Z5 | dCaAP 2-Comp | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X7Y6Z5 | Active Inf PC | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X8Y6Z5 | VSA / HDC Bind | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X9Y6Z5 | NCA / Chemoton | FP8 / MXFP8 | Toroidal / Ring Attractor | [OK] | missing |
| X0Y7Z5 | LIF/AdEx SNN | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X1Y7Z5 | Closed-Form CfC | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X2Y7Z5 | Spiking sLTC | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X3Y7Z5 | Mamba / S4 SSM | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X4Y7Z5 | Modern Hopfield | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X5Y7Z5 | KAN Spline-LUT | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X6Y7Z5 | dCaAP 2-Comp | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X7Y7Z5 | Active Inf PC | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X8Y7Z5 | VSA / HDC Bind | FP16 / BF16 | Toroidal / Ring Attractor | [OVER] | missing |
| X9Y7Z5 | NCA / Chemoton | FP16 / BF16 | Toroidal / Ring Attractor | [OK] | missing |
| X0Y8Z5 | LIF/AdEx SNN | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X1Y8Z5 | Closed-Form CfC | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X2Y8Z5 | Spiking sLTC | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X3Y8Z5 | Mamba / S4 SSM | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X4Y8Z5 | Modern Hopfield | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X5Y8Z5 | KAN Spline-LUT | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X6Y8Z5 | dCaAP 2-Comp | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X7Y8Z5 | Active Inf PC | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X8Y8Z5 | VSA / HDC Bind | FP32 / Q16.16 | Toroidal / Ring Attractor | [OVER] | missing |
| X9Y8Z5 | NCA / Chemoton | FP32 / Q16.16 | Toroidal / Ring Attractor | [OK] | missing |
| X0Y9Z5 | LIF/AdEx SNN | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X1Y9Z5 | Closed-Form CfC | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X2Y9Z5 | Spiking sLTC | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X3Y9Z5 | Mamba / S4 SSM | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X4Y9Z5 | Modern Hopfield | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X5Y9Z5 | KAN Spline-LUT | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X6Y9Z5 | dCaAP 2-Comp | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X7Y9Z5 | Active Inf PC | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X8Y9Z5 | VSA / HDC Bind | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X9Y9Z5 | NCA / Chemoton | Hetero + StochR | Toroidal / Ring Attractor | [OK] | missing |
| X0Y0Z6 | LIF/AdEx SNN | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X1Y0Z6 | Closed-Form CfC | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X2Y0Z6 | Spiking sLTC | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X3Y0Z6 | Mamba / S4 SSM | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X4Y0Z6 | Modern Hopfield | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X5Y0Z6 | KAN Spline-LUT | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X6Y0Z6 | dCaAP 2-Comp | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X7Y0Z6 | Active Inf PC | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X8Y0Z6 | VSA / HDC Bind | Binary 1-bit | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X9Y0Z6 | NCA / Chemoton | Binary 1-bit | SE(2)/SE(3) Steerable | [EXCL] | missing |
| X0Y1Z6 | LIF/AdEx SNN | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X1Y1Z6 | Closed-Form CfC | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X2Y1Z6 | Spiking sLTC | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X3Y1Z6 | Mamba / S4 SSM | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X4Y1Z6 | Modern Hopfield | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X5Y1Z6 | KAN Spline-LUT | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X6Y1Z6 | dCaAP 2-Comp | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X7Y1Z6 | Active Inf PC | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X8Y1Z6 | VSA / HDC Bind | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X9Y1Z6 | NCA / Chemoton | Ternary b1.58 | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X0Y2Z6 | LIF/AdEx SNN | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X1Y2Z6 | Closed-Form CfC | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X2Y2Z6 | Spiking sLTC | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X3Y2Z6 | Mamba / S4 SSM | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X4Y2Z6 | Modern Hopfield | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X5Y2Z6 | KAN Spline-LUT | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X6Y2Z6 | dCaAP 2-Comp | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X7Y2Z6 | Active Inf PC | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X8Y2Z6 | VSA / HDC Bind | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X9Y2Z6 | NCA / Chemoton | int4 Group | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X0Y3Z6 | LIF/AdEx SNN | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X1Y3Z6 | Closed-Form CfC | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X2Y3Z6 | Spiking sLTC | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X3Y3Z6 | Mamba / S4 SSM | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X4Y3Z6 | Modern Hopfield | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X5Y3Z6 | KAN Spline-LUT | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X6Y3Z6 | dCaAP 2-Comp | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X7Y3Z6 | Active Inf PC | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X8Y3Z6 | VSA / HDC Bind | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X9Y3Z6 | NCA / Chemoton | NF4 Quantile | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X0Y4Z6 | LIF/AdEx SNN | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X1Y4Z6 | Closed-Form CfC | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X2Y4Z6 | Spiking sLTC | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X3Y4Z6 | Mamba / S4 SSM | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X4Y4Z6 | Modern Hopfield | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X5Y4Z6 | KAN Spline-LUT | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X6Y4Z6 | dCaAP 2-Comp | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X7Y4Z6 | Active Inf PC | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X8Y4Z6 | VSA / HDC Bind | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X9Y4Z6 | NCA / Chemoton | MXFP4 Shared | SE(2)/SE(3) Steerable | [ADAPT] | missing |
| X0Y5Z6 | LIF/AdEx SNN | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X1Y5Z6 | Closed-Form CfC | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X2Y5Z6 | Spiking sLTC | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X3Y5Z6 | Mamba / S4 SSM | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X4Y5Z6 | Modern Hopfield | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X5Y5Z6 | KAN Spline-LUT | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X6Y5Z6 | dCaAP 2-Comp | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X7Y5Z6 | Active Inf PC | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X8Y5Z6 | VSA / HDC Bind | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X9Y5Z6 | NCA / Chemoton | int8 Symmetric | SE(2)/SE(3) Steerable | [OK] | missing |
| X0Y6Z6 | LIF/AdEx SNN | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X1Y6Z6 | Closed-Form CfC | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X2Y6Z6 | Spiking sLTC | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X3Y6Z6 | Mamba / S4 SSM | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X4Y6Z6 | Modern Hopfield | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X5Y6Z6 | KAN Spline-LUT | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X6Y6Z6 | dCaAP 2-Comp | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X7Y6Z6 | Active Inf PC | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X8Y6Z6 | VSA / HDC Bind | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X9Y6Z6 | NCA / Chemoton | FP8 / MXFP8 | SE(2)/SE(3) Steerable | [OK] | missing |
| X0Y7Z6 | LIF/AdEx SNN | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X1Y7Z6 | Closed-Form CfC | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X2Y7Z6 | Spiking sLTC | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X3Y7Z6 | Mamba / S4 SSM | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X4Y7Z6 | Modern Hopfield | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X5Y7Z6 | KAN Spline-LUT | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X6Y7Z6 | dCaAP 2-Comp | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X7Y7Z6 | Active Inf PC | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X8Y7Z6 | VSA / HDC Bind | FP16 / BF16 | SE(2)/SE(3) Steerable | [OVER] | missing |
| X9Y7Z6 | NCA / Chemoton | FP16 / BF16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X0Y8Z6 | LIF/AdEx SNN | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X1Y8Z6 | Closed-Form CfC | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X2Y8Z6 | Spiking sLTC | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X3Y8Z6 | Mamba / S4 SSM | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X4Y8Z6 | Modern Hopfield | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X5Y8Z6 | KAN Spline-LUT | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X6Y8Z6 | dCaAP 2-Comp | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X7Y8Z6 | Active Inf PC | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X8Y8Z6 | VSA / HDC Bind | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OVER] | missing |
| X9Y8Z6 | NCA / Chemoton | FP32 / Q16.16 | SE(2)/SE(3) Steerable | [OK] | missing |
| X0Y9Z6 | LIF/AdEx SNN | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X1Y9Z6 | Closed-Form CfC | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X2Y9Z6 | Spiking sLTC | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X3Y9Z6 | Mamba / S4 SSM | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X4Y9Z6 | Modern Hopfield | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X5Y9Z6 | KAN Spline-LUT | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X6Y9Z6 | dCaAP 2-Comp | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X7Y9Z6 | Active Inf PC | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X8Y9Z6 | VSA / HDC Bind | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X9Y9Z6 | NCA / Chemoton | Hetero + StochR | SE(2)/SE(3) Steerable | [OK] | missing |
| X0Y0Z7 | LIF/AdEx SNN | Binary 1-bit | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y0Z7 | Closed-Form CfC | Binary 1-bit | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y0Z7 | Spiking sLTC | Binary 1-bit | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y0Z7 | Mamba / S4 SSM | Binary 1-bit | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X4Y0Z7 | Modern Hopfield | Binary 1-bit | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X5Y0Z7 | KAN Spline-LUT | Binary 1-bit | k-WTA 2% Sparse SDR | [EXCL] | missing |
| X6Y0Z7 | dCaAP 2-Comp | Binary 1-bit | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y0Z7 | Active Inf PC | Binary 1-bit | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X8Y0Z7 | VSA / HDC Bind | Binary 1-bit | k-WTA 2% Sparse SDR | [OK] | missing |
| X9Y0Z7 | NCA / Chemoton | Binary 1-bit | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X0Y1Z7 | LIF/AdEx SNN | Ternary b1.58 | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y1Z7 | Closed-Form CfC | Ternary b1.58 | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y1Z7 | Spiking sLTC | Ternary b1.58 | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y1Z7 | Mamba / S4 SSM | Ternary b1.58 | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X4Y1Z7 | Modern Hopfield | Ternary b1.58 | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X5Y1Z7 | KAN Spline-LUT | Ternary b1.58 | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X6Y1Z7 | dCaAP 2-Comp | Ternary b1.58 | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y1Z7 | Active Inf PC | Ternary b1.58 | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X8Y1Z7 | VSA / HDC Bind | Ternary b1.58 | k-WTA 2% Sparse SDR | [OK] | missing |
| X9Y1Z7 | NCA / Chemoton | Ternary b1.58 | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X0Y2Z7 | LIF/AdEx SNN | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y2Z7 | Closed-Form CfC | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y2Z7 | Spiking sLTC | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y2Z7 | Mamba / S4 SSM | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X4Y2Z7 | Modern Hopfield | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X5Y2Z7 | KAN Spline-LUT | int4 Group | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X6Y2Z7 | dCaAP 2-Comp | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y2Z7 | Active Inf PC | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X8Y2Z7 | VSA / HDC Bind | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X9Y2Z7 | NCA / Chemoton | int4 Group | k-WTA 2% Sparse SDR | [OK] | missing |
| X0Y3Z7 | LIF/AdEx SNN | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y3Z7 | Closed-Form CfC | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y3Z7 | Spiking sLTC | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y3Z7 | Mamba / S4 SSM | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X4Y3Z7 | Modern Hopfield | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X5Y3Z7 | KAN Spline-LUT | NF4 Quantile | k-WTA 2% Sparse SDR | [ADAPT] | missing |
| X6Y3Z7 | dCaAP 2-Comp | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y3Z7 | Active Inf PC | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X8Y3Z7 | VSA / HDC Bind | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X9Y3Z7 | NCA / Chemoton | NF4 Quantile | k-WTA 2% Sparse SDR | [OK] | missing |
| X0Y4Z7 | LIF/AdEx SNN | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y4Z7 | Closed-Form CfC | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y4Z7 | Spiking sLTC | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y4Z7 | Mamba / S4 SSM | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X4Y4Z7 | Modern Hopfield | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X5Y4Z7 | KAN Spline-LUT | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X6Y4Z7 | dCaAP 2-Comp | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y4Z7 | Active Inf PC | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X8Y4Z7 | VSA / HDC Bind | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X9Y4Z7 | NCA / Chemoton | MXFP4 Shared | k-WTA 2% Sparse SDR | [OK] | missing |
| X0Y5Z7 | LIF/AdEx SNN | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y5Z7 | Closed-Form CfC | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y5Z7 | Spiking sLTC | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y5Z7 | Mamba / S4 SSM | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X4Y5Z7 | Modern Hopfield | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X5Y5Z7 | KAN Spline-LUT | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X6Y5Z7 | dCaAP 2-Comp | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y5Z7 | Active Inf PC | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X8Y5Z7 | VSA / HDC Bind | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X9Y5Z7 | NCA / Chemoton | int8 Symmetric | k-WTA 2% Sparse SDR | [OK] | missing |
| X0Y6Z7 | LIF/AdEx SNN | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y6Z7 | Closed-Form CfC | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y6Z7 | Spiking sLTC | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y6Z7 | Mamba / S4 SSM | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X4Y6Z7 | Modern Hopfield | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X5Y6Z7 | KAN Spline-LUT | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X6Y6Z7 | dCaAP 2-Comp | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y6Z7 | Active Inf PC | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X8Y6Z7 | VSA / HDC Bind | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X9Y6Z7 | NCA / Chemoton | FP8 / MXFP8 | k-WTA 2% Sparse SDR | [OK] | missing |
| X0Y7Z7 | LIF/AdEx SNN | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y7Z7 | Closed-Form CfC | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y7Z7 | Spiking sLTC | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y7Z7 | Mamba / S4 SSM | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X4Y7Z7 | Modern Hopfield | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X5Y7Z7 | KAN Spline-LUT | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X6Y7Z7 | dCaAP 2-Comp | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y7Z7 | Active Inf PC | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X8Y7Z7 | VSA / HDC Bind | FP16 / BF16 | k-WTA 2% Sparse SDR | [OVER] | missing |
| X9Y7Z7 | NCA / Chemoton | FP16 / BF16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X0Y8Z7 | LIF/AdEx SNN | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OVER] | missing |
| X1Y8Z7 | Closed-Form CfC | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y8Z7 | Spiking sLTC | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OVER] | missing |
| X3Y8Z7 | Mamba / S4 SSM | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X4Y8Z7 | Modern Hopfield | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X5Y8Z7 | KAN Spline-LUT | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X6Y8Z7 | dCaAP 2-Comp | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y8Z7 | Active Inf PC | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X8Y8Z7 | VSA / HDC Bind | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OVER] | missing |
| X9Y8Z7 | NCA / Chemoton | FP32 / Q16.16 | k-WTA 2% Sparse SDR | [OK] | missing |
| X0Y9Z7 | LIF/AdEx SNN | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X1Y9Z7 | Closed-Form CfC | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X2Y9Z7 | Spiking sLTC | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X3Y9Z7 | Mamba / S4 SSM | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X4Y9Z7 | Modern Hopfield | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X5Y9Z7 | KAN Spline-LUT | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X6Y9Z7 | dCaAP 2-Comp | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X7Y9Z7 | Active Inf PC | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X8Y9Z7 | VSA / HDC Bind | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X9Y9Z7 | NCA / Chemoton | Hetero + StochR | k-WTA 2% Sparse SDR | [OK] | missing |
| X0Y0Z8 | LIF/AdEx SNN | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X1Y0Z8 | Closed-Form CfC | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X2Y0Z8 | Spiking sLTC | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X3Y0Z8 | Mamba / S4 SSM | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X4Y0Z8 | Modern Hopfield | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X5Y0Z8 | KAN Spline-LUT | Binary 1-bit | Sleep-Pruned Dynamic Graph | [EXCL] | missing |
| X6Y0Z8 | dCaAP 2-Comp | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X7Y0Z8 | Active Inf PC | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X8Y0Z8 | VSA / HDC Bind | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X9Y0Z8 | NCA / Chemoton | Binary 1-bit | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X0Y1Z8 | LIF/AdEx SNN | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X1Y1Z8 | Closed-Form CfC | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X2Y1Z8 | Spiking sLTC | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X3Y1Z8 | Mamba / S4 SSM | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X4Y1Z8 | Modern Hopfield | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X5Y1Z8 | KAN Spline-LUT | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X6Y1Z8 | dCaAP 2-Comp | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X7Y1Z8 | Active Inf PC | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X8Y1Z8 | VSA / HDC Bind | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X9Y1Z8 | NCA / Chemoton | Ternary b1.58 | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X0Y2Z8 | LIF/AdEx SNN | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X1Y2Z8 | Closed-Form CfC | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X2Y2Z8 | Spiking sLTC | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X3Y2Z8 | Mamba / S4 SSM | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X4Y2Z8 | Modern Hopfield | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X5Y2Z8 | KAN Spline-LUT | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X6Y2Z8 | dCaAP 2-Comp | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X7Y2Z8 | Active Inf PC | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X8Y2Z8 | VSA / HDC Bind | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X9Y2Z8 | NCA / Chemoton | int4 Group | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X0Y3Z8 | LIF/AdEx SNN | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X1Y3Z8 | Closed-Form CfC | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X2Y3Z8 | Spiking sLTC | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X3Y3Z8 | Mamba / S4 SSM | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X4Y3Z8 | Modern Hopfield | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X5Y3Z8 | KAN Spline-LUT | NF4 Quantile | Sleep-Pruned Dynamic Graph | [ADAPT] | missing |
| X6Y3Z8 | dCaAP 2-Comp | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X7Y3Z8 | Active Inf PC | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X8Y3Z8 | VSA / HDC Bind | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X9Y3Z8 | NCA / Chemoton | NF4 Quantile | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X0Y4Z8 | LIF/AdEx SNN | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X1Y4Z8 | Closed-Form CfC | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X2Y4Z8 | Spiking sLTC | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X3Y4Z8 | Mamba / S4 SSM | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X4Y4Z8 | Modern Hopfield | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X5Y4Z8 | KAN Spline-LUT | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X6Y4Z8 | dCaAP 2-Comp | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X7Y4Z8 | Active Inf PC | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X8Y4Z8 | VSA / HDC Bind | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X9Y4Z8 | NCA / Chemoton | MXFP4 Shared | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X0Y5Z8 | LIF/AdEx SNN | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X1Y5Z8 | Closed-Form CfC | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X2Y5Z8 | Spiking sLTC | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X3Y5Z8 | Mamba / S4 SSM | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X4Y5Z8 | Modern Hopfield | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X5Y5Z8 | KAN Spline-LUT | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X6Y5Z8 | dCaAP 2-Comp | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X7Y5Z8 | Active Inf PC | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X8Y5Z8 | VSA / HDC Bind | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X9Y5Z8 | NCA / Chemoton | int8 Symmetric | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X0Y6Z8 | LIF/AdEx SNN | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X1Y6Z8 | Closed-Form CfC | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X2Y6Z8 | Spiking sLTC | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X3Y6Z8 | Mamba / S4 SSM | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X4Y6Z8 | Modern Hopfield | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X5Y6Z8 | KAN Spline-LUT | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X6Y6Z8 | dCaAP 2-Comp | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X7Y6Z8 | Active Inf PC | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X8Y6Z8 | VSA / HDC Bind | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X9Y6Z8 | NCA / Chemoton | FP8 / MXFP8 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X0Y7Z8 | LIF/AdEx SNN | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X1Y7Z8 | Closed-Form CfC | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X2Y7Z8 | Spiking sLTC | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X3Y7Z8 | Mamba / S4 SSM | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X4Y7Z8 | Modern Hopfield | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X5Y7Z8 | KAN Spline-LUT | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X6Y7Z8 | dCaAP 2-Comp | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X7Y7Z8 | Active Inf PC | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X8Y7Z8 | VSA / HDC Bind | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OVER] | missing |
| X9Y7Z8 | NCA / Chemoton | FP16 / BF16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X0Y8Z8 | LIF/AdEx SNN | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X1Y8Z8 | Closed-Form CfC | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X2Y8Z8 | Spiking sLTC | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X3Y8Z8 | Mamba / S4 SSM | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X4Y8Z8 | Modern Hopfield | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X5Y8Z8 | KAN Spline-LUT | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X6Y8Z8 | dCaAP 2-Comp | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X7Y8Z8 | Active Inf PC | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X8Y8Z8 | VSA / HDC Bind | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OVER] | missing |
| X9Y8Z8 | NCA / Chemoton | FP32 / Q16.16 | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X0Y9Z8 | LIF/AdEx SNN | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X1Y9Z8 | Closed-Form CfC | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X2Y9Z8 | Spiking sLTC | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X3Y9Z8 | Mamba / S4 SSM | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X4Y9Z8 | Modern Hopfield | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X5Y9Z8 | KAN Spline-LUT | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X6Y9Z8 | dCaAP 2-Comp | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X7Y9Z8 | Active Inf PC | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X8Y9Z8 | VSA / HDC Bind | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X9Y9Z8 | NCA / Chemoton | Hetero + StochR | Sleep-Pruned Dynamic Graph | [OK] | missing |
| X0Y0Z9 | LIF/AdEx SNN | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y0Z9 | Closed-Form CfC | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y0Z9 | Spiking sLTC | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y0Z9 | Mamba / S4 SSM | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y0Z9 | Modern Hopfield | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y0Z9 | KAN Spline-LUT | Binary 1-bit | Nested Brains-in-Brains | [EXCL] | missing |
| X6Y0Z9 | dCaAP 2-Comp | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y0Z9 | Active Inf PC | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y0Z9 | VSA / HDC Bind | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y0Z9 | NCA / Chemoton | Binary 1-bit | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y1Z9 | LIF/AdEx SNN | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y1Z9 | Closed-Form CfC | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y1Z9 | Spiking sLTC | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y1Z9 | Mamba / S4 SSM | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y1Z9 | Modern Hopfield | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y1Z9 | KAN Spline-LUT | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X6Y1Z9 | dCaAP 2-Comp | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y1Z9 | Active Inf PC | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y1Z9 | VSA / HDC Bind | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y1Z9 | NCA / Chemoton | Ternary b1.58 | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y2Z9 | LIF/AdEx SNN | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y2Z9 | Closed-Form CfC | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y2Z9 | Spiking sLTC | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y2Z9 | Mamba / S4 SSM | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y2Z9 | Modern Hopfield | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y2Z9 | KAN Spline-LUT | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X6Y2Z9 | dCaAP 2-Comp | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y2Z9 | Active Inf PC | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y2Z9 | VSA / HDC Bind | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y2Z9 | NCA / Chemoton | int4 Group | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y3Z9 | LIF/AdEx SNN | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y3Z9 | Closed-Form CfC | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y3Z9 | Spiking sLTC | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y3Z9 | Mamba / S4 SSM | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y3Z9 | Modern Hopfield | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y3Z9 | KAN Spline-LUT | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X6Y3Z9 | dCaAP 2-Comp | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y3Z9 | Active Inf PC | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y3Z9 | VSA / HDC Bind | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y3Z9 | NCA / Chemoton | NF4 Quantile | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y4Z9 | LIF/AdEx SNN | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y4Z9 | Closed-Form CfC | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y4Z9 | Spiking sLTC | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y4Z9 | Mamba / S4 SSM | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y4Z9 | Modern Hopfield | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y4Z9 | KAN Spline-LUT | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X6Y4Z9 | dCaAP 2-Comp | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y4Z9 | Active Inf PC | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y4Z9 | VSA / HDC Bind | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y4Z9 | NCA / Chemoton | MXFP4 Shared | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y5Z9 | LIF/AdEx SNN | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y5Z9 | Closed-Form CfC | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y5Z9 | Spiking sLTC | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y5Z9 | Mamba / S4 SSM | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y5Z9 | Modern Hopfield | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y5Z9 | KAN Spline-LUT | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X6Y5Z9 | dCaAP 2-Comp | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y5Z9 | Active Inf PC | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y5Z9 | VSA / HDC Bind | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y5Z9 | NCA / Chemoton | int8 Symmetric | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y6Z9 | LIF/AdEx SNN | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y6Z9 | Closed-Form CfC | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y6Z9 | Spiking sLTC | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y6Z9 | Mamba / S4 SSM | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y6Z9 | Modern Hopfield | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y6Z9 | KAN Spline-LUT | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X6Y6Z9 | dCaAP 2-Comp | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y6Z9 | Active Inf PC | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y6Z9 | VSA / HDC Bind | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y6Z9 | NCA / Chemoton | FP8 / MXFP8 | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y7Z9 | LIF/AdEx SNN | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y7Z9 | Closed-Form CfC | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y7Z9 | Spiking sLTC | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y7Z9 | Mamba / S4 SSM | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y7Z9 | Modern Hopfield | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y7Z9 | KAN Spline-LUT | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X6Y7Z9 | dCaAP 2-Comp | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y7Z9 | Active Inf PC | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y7Z9 | VSA / HDC Bind | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y7Z9 | NCA / Chemoton | FP16 / BF16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y8Z9 | LIF/AdEx SNN | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X1Y8Z9 | Closed-Form CfC | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X2Y8Z9 | Spiking sLTC | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X3Y8Z9 | Mamba / S4 SSM | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X4Y8Z9 | Modern Hopfield | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X5Y8Z9 | KAN Spline-LUT | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X6Y8Z9 | dCaAP 2-Comp | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X7Y8Z9 | Active Inf PC | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X8Y8Z9 | VSA / HDC Bind | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X9Y8Z9 | NCA / Chemoton | FP32 / Q16.16 | Nested Brains-in-Brains | [ADAPT] | missing |
| X0Y9Z9 | LIF/AdEx SNN | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X1Y9Z9 | Closed-Form CfC | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X2Y9Z9 | Spiking sLTC | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X3Y9Z9 | Mamba / S4 SSM | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X4Y9Z9 | Modern Hopfield | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X5Y9Z9 | KAN Spline-LUT | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X6Y9Z9 | dCaAP 2-Comp | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X7Y9Z9 | Active Inf PC | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X8Y9Z9 | VSA / HDC Bind | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |
| X9Y9Z9 | NCA / Chemoton | Hetero + StochR | Nested Brains-in-Brains | [OK] | missing |

## Workbook sheets (18)

Another rendering of the same spec. Not an independent requirement set, so these rows are not added to the count twice. Sheet names: Overview_Thermo, Checklists_825, Milestones_100, Substrates_75_WSE, HybridCube_1000, Forensic_36_Gates_13, Errata_Closure_160, Omega_Traceability_48, OVBS52_Benchmarks_52, Castration_13_WSE_Map, Empirical_Sim_8_FWER, Gradients_Margins_24, Comparative_Contrast_36, Adjacent_Possible_30, Layer_Coupling_11x11, Substrate_Spectrum_15, Pareto_Dilemmas_20, MegaAtlas_Crosswalk_25. Status for each: see the matching id table. None is implemented as a sheet-shaped artifact in the repo.

## Atlas domains

Tiers T1–T5 are an honesty rule: a proven theorem, a lab result, a philosophy, an original construct, and a performative artifact are not the same kind of claim. This repo does not tag those tiers because it does not implement the catalog. The language-facing rows:

| Id | Requirement | Status | Evidence |
| --- | --- | --- | --- |
| D1.02 | Balanced ternary | partial | `trit`. Not a full ternary machine. |
| D1.03 | Negabinary | missing | No type. |
| D1.04 | Base 2i | missing | No type. |
| D1.05 | p-adic / 10-adic | missing | No type. |
| D1.09 | Church numerals | missing | No type. |
| D1.10 | FRACTRAN | missing | No type. |
| D7.06 | Quake inverse square root as a language primitive | missing | Not a builtin. Not forbidden; just absent. |
| D7.07 | Weird machines, ROP, type confusion | missing | Refused. `docs/BOTTOM.md`. |
| D7.08 | Fork bomb | missing | Refused. |
| D7.09 | Rowhammer and cosmic-ray bit flips as a feature | missing | Refused. |
| D7.10 | Dopant trojans | missing | Refused. |
| D7.11 | Landauer: erasing a bit costs heat | missing | The ledger can book heat. Nothing ties bit erasure to it. |

The remaining Atlas ids are one row each in the next table. They are not language types. D6's body text extracted through D6.11; the taxonomy lists fourteen D6 entries, so D6.12–D6.14 are included as missing even where the extractor did not recover a heading. D8 is thirteen entries in the taxonomy (D8.01–D8.13).

| Id | Status | Evidence |
| --- | --- | --- |
| D1.01 | missing | Not a type or a backend in ftl-lang. |
| D1.06 | missing | Not a type or a backend in ftl-lang. |
| D1.07 | missing | Not a type or a backend in ftl-lang. |
| D1.08 | missing | Not a type or a backend in ftl-lang. |
| D2.01 | missing | Not a type or a backend in ftl-lang. |
| D2.02 | missing | Not a type or a backend in ftl-lang. |
| D2.03 | missing | Not a type or a backend in ftl-lang. |
| D2.04 | missing | Not a type or a backend in ftl-lang. |
| D2.05 | missing | Not a type or a backend in ftl-lang. |
| D2.06 | missing | Not a type or a backend in ftl-lang. |
| D2.07 | missing | Not a type or a backend in ftl-lang. |
| D2.08 | missing | Not a type or a backend in ftl-lang. |
| D2.09 | missing | Not a type or a backend in ftl-lang. |
| D2.10 | missing | Not a type or a backend in ftl-lang. |
| D2.11 | missing | Not a type or a backend in ftl-lang. |
| D2.12 | missing | Not a type or a backend in ftl-lang. |
| D2.13 | missing | Not a type or a backend in ftl-lang. |
| D2.14 | missing | Not a type or a backend in ftl-lang. |
| D3.01 | missing | Not a type or a backend in ftl-lang. |
| D3.02 | missing | Not a type or a backend in ftl-lang. |
| D3.03 | missing | Not a type or a backend in ftl-lang. |
| D3.04 | missing | Not a type or a backend in ftl-lang. |
| D3.05 | missing | Not a type or a backend in ftl-lang. |
| D3.06 | missing | Not a type or a backend in ftl-lang. |
| D3.07 | missing | Not a type or a backend in ftl-lang. |
| D3.08 | missing | Not a type or a backend in ftl-lang. |
| D3.09 | missing | Not a type or a backend in ftl-lang. |
| D3.10 | missing | Not a type or a backend in ftl-lang. |
| D3.11 | missing | Not a type or a backend in ftl-lang. |
| D3.12 | missing | Not a type or a backend in ftl-lang. |
| D3.13 | missing | Not a type or a backend in ftl-lang. |
| D3.14 | missing | Not a type or a backend in ftl-lang. |
| D3.15 | missing | Not a type or a backend in ftl-lang. |
| D3.16 | missing | Not a type or a backend in ftl-lang. |
| D3.17 | missing | Not a type or a backend in ftl-lang. |
| D3.18 | missing | Not a type or a backend in ftl-lang. |
| D3.19 | missing | Not a type or a backend in ftl-lang. |
| D4.01 | missing | Not a type or a backend in ftl-lang. |
| D4.02 | missing | Not a type or a backend in ftl-lang. |
| D4.03 | missing | Not a type or a backend in ftl-lang. |
| D4.04 | missing | Not a type or a backend in ftl-lang. |
| D4.05 | missing | Not a type or a backend in ftl-lang. |
| D4.06 | missing | Not a type or a backend in ftl-lang. |
| D4.07 | missing | Not a type or a backend in ftl-lang. |
| D4.08 | missing | Not a type or a backend in ftl-lang. |
| D4.09 | missing | Not a type or a backend in ftl-lang. |
| D4.10 | missing | Not a type or a backend in ftl-lang. |
| D4.11 | missing | Not a type or a backend in ftl-lang. |
| D4.12 | missing | Not a type or a backend in ftl-lang. |
| D5.01 | missing | Not a type or a backend in ftl-lang. |
| D5.02 | missing | Not a type or a backend in ftl-lang. |
| D5.03 | missing | Not a type or a backend in ftl-lang. |
| D5.04 | missing | Not a type or a backend in ftl-lang. |
| D5.05 | missing | Not a type or a backend in ftl-lang. |
| D5.06 | missing | Not a type or a backend in ftl-lang. |
| D5.07 | missing | Not a type or a backend in ftl-lang. |
| D5.08 | missing | Not a type or a backend in ftl-lang. |
| D5.09 | missing | Not a type or a backend in ftl-lang. |
| D5.10 | missing | Not a type or a backend in ftl-lang. |
| D5.11 | missing | Not a type or a backend in ftl-lang. |
| D5.12 | missing | Not a type or a backend in ftl-lang. |
| D5.13 | missing | Not a type or a backend in ftl-lang. |
| D5.14 | missing | Not a type or a backend in ftl-lang. |
| D6.01 | missing | Not a type or a backend in ftl-lang. |
| D6.02 | missing | Not a type or a backend in ftl-lang. |
| D6.03 | missing | Not a type or a backend in ftl-lang. |
| D6.04 | missing | Not a type or a backend in ftl-lang. |
| D6.05 | missing | Not a type or a backend in ftl-lang. |
| D6.06 | missing | Not a type or a backend in ftl-lang. |
| D6.07 | missing | Not a type or a backend in ftl-lang. |
| D6.08 | missing | Not a type or a backend in ftl-lang. |
| D6.09 | missing | Not a type or a backend in ftl-lang. |
| D6.10 | missing | Not a type or a backend in ftl-lang. |
| D6.11 | missing | Not a type or a backend in ftl-lang. |
| D6.12 | missing | Not a type or a backend in ftl-lang. |
| D6.13 | missing | Not a type or a backend in ftl-lang. |
| D6.14 | missing | Not a type or a backend in ftl-lang. |
| D8.01 | missing | Not a type or a backend in ftl-lang. |
| D8.02 | missing | Not a type or a backend in ftl-lang. |
| D8.03 | missing | Not a type or a backend in ftl-lang. |
| D8.04 | missing | Not a type or a backend in ftl-lang. |
| D8.05 | missing | Not a type or a backend in ftl-lang. |
| D8.06 | missing | Not a type or a backend in ftl-lang. |
| D8.07 | missing | Not a type or a backend in ftl-lang. |
| D8.08 | missing | Not a type or a backend in ftl-lang. |
| D8.09 | missing | Not a type or a backend in ftl-lang. |
| D8.10 | missing | Not a type or a backend in ftl-lang. |
| D8.11 | missing | Not a type or a backend in ftl-lang. |
| D8.12 | missing | Not a type or a backend in ftl-lang. |
| D8.13 | missing | Not a type or a backend in ftl-lang. |
| D9.01 | missing | Not a type or a backend in ftl-lang. |
| D9.02 | missing | Not a type or a backend in ftl-lang. |
| D9.03 | missing | Not a type or a backend in ftl-lang. |
| D9.04 | missing | Not a type or a backend in ftl-lang. |
| D10.01 | missing | Not a type or a backend in ftl-lang. |
| D10.02 | missing | Not a type or a backend in ftl-lang. |
| D10.03 | missing | Not a type or a backend in ftl-lang. |
| D10.04 | missing | Not a type or a backend in ftl-lang. |
| D10.05 | missing | Not a type or a backend in ftl-lang. |
| D10.06 | missing | Not a type or a backend in ftl-lang. |
| D10.07 | missing | Not a type or a backend in ftl-lang. |
| D10.08 | missing | Not a type or a backend in ftl-lang. |
| D10.09 | missing | Not a type or a backend in ftl-lang. |
| D10.10 | missing | Not a type or a backend in ftl-lang. |
| D10.11 | missing | Not a type or a backend in ftl-lang. |
| D10.12 | missing | Not a type or a backend in ftl-lang. |
| D10.13 | missing | Not a type or a backend in ftl-lang. |

## Humunculus (ids only)

The PDF is a design study. It says producing the document did not implement an agent. Nothing in that study is implemented in ftl-lang. Fast-loop versus slow-loop, and keeping a language model off the actuator deadline, are substrate concerns, not compiler features, and they are not in this repo either.

| Id | Requirement | Status | Evidence |
| --- | --- | --- | --- |
| HUM-M0 | Reproducible body and observation interface | missing | Not in ftl-lang. |
| HUM-M1 | Learned movement and navigation | missing | Not in ftl-lang. |
| HUM-M2 | Identity, memory, grounded dialogue | missing | Not in ftl-lang. |
| HUM-M3 | Learned routing and composed skills | missing | Not in ftl-lang. |
| HUM-M4 | Self-directed practice | missing | Not in ftl-lang. |
| HUM-M5 | Speech and social interaction | missing | Not in ftl-lang. |
| HUM-M6 | Host continuity and handoff | missing | Not in ftl-lang. |
| HUM-M7 | Self-designed body | missing | Not in ftl-lang. |
| HUM-M8 | Connectome specialist | missing | Not in ftl-lang. |
| HUM-G1 | Reach success at or above 90 percent | missing | No measurement in this repo. The study marks the target Proposed. |
| HUM-G2 | p95 policy step at or under 10 ms | missing | No measurement in this repo. |
| HUM-G3 | Deadline-miss policy: hold, then neutral, and do not count the miss as skill | missing | Not in ftl-lang. |
| HUM-G4 | Restart keeps the improvement, with evidence | missing | Not in ftl-lang. |
| HUM-LLM | A language model must not sit on the actuator deadline | missing | Not in ftl-lang. There is no actuator loop here. |

## Fraser Price report (ids only)

Six ideas in that report that would touch a language or runtime if we built them. None are in ftl-lang. The report's hardware, repo, and score details are not repeated.

| Id | Requirement | Status | Evidence |
| --- | --- | --- | --- |
| FP-1 | Local bonds: adhesion and shear, not field-only coupling | missing | Verb ADHERE is a name. No spatial hash, no body. |
| FP-2 | In-lifetime learning: plasticity on a fast weight, not only evolution | missing | Not in ftl-lang. |
| FP-3 | Multi-scale fields | missing | Not in ftl-lang. |
| FP-4 | Structural open-endedness metrics, not an aesthetic judge | missing | Not in ftl-lang. |
| FP-5 | Conserved mass and energy, population not pinned by instant refill | partial | L0 ledger conserves a toy transfer. No population. |
| FP-6 | Open reproducible benchmark and a live viewer | partial | Levenshtein harness is reproducible. No A-Life viewer, no leaderboard. |

## Operator-catalog measurement gates

Section 8 of the operator catalog lists eight measurements that have to exist before the catalog is believed. None have been run, because the verbs do not run.

| Id | Gate | Status |
| --- | --- | --- |
| OP-M1 | Legality soak: random 16-bit words, no faults, energy conserved | missing |
| OP-M2 | Identity: parameter a=0 leaves state unchanged | missing |
| OP-M3 | Inverse round-trip within quantisation | missing |
| OP-M4 | Local verbs are silent with no neighbours | missing |
| OP-M5 | Emergence counts versus a shuffled-genome control | missing |
| OP-M6 | Nanoseconds per word, replacing the guess tiers | missing |
| OP-M7 | Visual-only pass does not change the replay hash | missing |
| OP-M8 | Open-endedness counts, expecting a plateau unless shown otherwise | missing |

## Count

Rows in this file: 3463.

| Status | Rows |
| --- | ---: |
| done-verified | 18 |
| partial | 165 |
| missing | 3280 |

The largest gaps, in order:

1. **The creature is not in the language.** 825 checks, 929 operators, 1,000 cube cells, 100 milestones past the numeric kernel, the nine stages, and the Fraser and Humunculus bodies are missing. The compiler can name a verb. It cannot run one.
2. **Open-endedness is a prompt, not a system.** There is no population, no selection-versus-drift control, no novelty metric, no viewer, and no color or style space.
3. **Speed claims that are not this machine's numbers.** Blood cannot be built. The 275HX and the 5070 Ti were not timed. Picoseconds in `docs/SPEED.md` are amortized throughput of independent MACs. The Levenshtein cell is 0.944 ns on this 4-core VM, one thread, C backend.
4. **Two numeric stories that do not meet.** The spec's ledger is FP64 and forbids a scalar energy counter. The language shipped the counter, plus a separate `q16` type, plus a Philox packing that does not match `alife.Draw`.
5. **Backends.** macOS Mach-O is missing. Windows PE is a header. The native ELF runs the harness and is about ten times slower than `gcc` on one observed call. Life types do not lower to the uop machine or the ELF walker.
6. **Harvest left on the table.** QRNG health tests, the hash-chained journal, Z-sets, CDCL, the e-graph on the IR, Ozaki on the dot, and the GPU runtime.

done-verified 18, partial 165, missing 3280.
