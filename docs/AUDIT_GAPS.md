# Gap pass against the package list

Scope is ftl-lang. The package list has 51 findings. This file says what this repo did with each one that touches the language. It does not quote prompt text. Ids are the package's G-numbers.

| Id | In this repo | Result |
| --- | --- | --- |
| G001 | Substrate build. | Not this repo. |
| G002 | Substrate audit text. | Not this repo. |
| G003 | Soup population. | Not this repo. |
| G004 | Feral default. | Not this repo. The language default streams stay deterministic. `entropy` is opt-in and journaled. |
| G005 | The compiler emits C. | Still true. `ftl build` calls gcc unless `--backend=native` or `--backend=pe`. Removing C is not done. The native ELF is the path that does not call gcc, and it is slower: 290.052 ms mean versus about 42.4 ms, checksum 554324, this VM, 14 Dec 2026. |
| G006 | No 275HX measurement. | `ftl bench msi` and `bench/msi.ps1` write ns and ps. They were run on this 4-core VM, not on a Core Ultra 9 275HX. |
| G007 | RTX 5070 Ti. | No GPU backend. Unmet. |
| G008 | 100k glyphs. | `TestUnicodeOps` covers a small operator table and non-ASCII identifiers. Unmet as a glyph catalog. |
| G009 | Fraser Price comparison. | Not built. Private report not quoted. |
| G010 | Public Humunculus prose. | Nothing added. |
| G011 | 825 checks. | No per-check oracle in this repo. Counted missing in `docs/AUDIT_REQUIREMENTS.md`. |
| G012 | Milestones past M015. | M001–M015 have a fixture test. M016–M100 are missing here. |
| G013 | Multi-arm statistics. | Not in this repo. |
| G014 | 19 viewer tabs. | Not this repo. |
| G015 | Receipts that claim 825 passed. | Not imported as results. |
| G016 | Templated LIFE checks. | Counted as separate missing rows, not collapsed. |
| G017 | Lean arithmetic in the spec file. | Not a compiler bug. |
| G018 | Errata export. | Not a compiler bug. |
| G019 | Sentience wording. | No sentience claim added. |
| G020 | Ledger and Philox disagreed. | Fixed before this pass. `TestLedgerNotScalar` and `TestPhiloxMatchesLanguageVector` still pass. The shared value is 1580244677. |
| G021 | PE, Mach-O, native speed. | PE is still a header test. Mach-O is not emitted. Native mean is 290.052 ms (6.457 ns/cell, 6457 ps/cell), down from about 411 ms. Still about 7× the C backend. |
| G022 | Tsotchke harvest. | Picks 7 and 14 are tested (Ozaki dot, e-graph fold). Picks 1, 5, 6, 10, 11 are partial. The other picks are missing. Non-MIT repos were not copied. |
| G023 | Stale branches. | Not deleted from here. |
| G024 | Viewer versus a webpage. | Not this repo. |
| G025 | Named motions. | Verb names are in the header. `fsa_apply_op` runs one creature. No per-motion oracle. |
| G026 | Devolution and pruning. | Missing. |
| G027 | Three-style blend. | Not this repo. |
| G028 | Cosmetic gradient. | Not this repo. |
| G029 | 4D geometry. | Missing. |
| G030 | Atlas entries. | Not language types, except `trit`. |
| G031 | Provability toy. | Missing. |
| G032 | Humunculus stages. | Not in this repo. |
| G033 | Cube cells. | 1000 rows rescored missing. |
| G034 | JEPA, LSM, SSM at scale. | Missing in this repo. |
| G035 | Living prompt log. | The log stays in the private notes. This repo does not commit it. |
| G036 | Package delivery. | This pass read the package and rescored. It does not send anything to another workspace. |
| G037 | Builders lacked the package. | This rescore is the language side of that gap. |
| G038 | Early 44.7 ms figure. | Superseded. `docs/SPEED.md` has later windows. The C backend on a later short `ftl bench msi` run was 42.869 ms, 0.954 ns/cell, 10 runs, checksum 554324. That short window is above 0.948 ns/cell. The longer window in SPEED.md is 42.399 ms, 0.944 ns/cell. Both are real runs. Neither is a guarantee of the next run. |
| G039 | Substrate called private. | The substrate repo is public. Not a ftl-lang code defect. |
| G040 | Unicode count 155,000. | This repo does not claim a Unicode assigned-character total. |
| G041 | Blood star count. | Not checked. Not used as evidence. |
| G042 | Verb throughput and glyph coverage figures. | Not in this repo. Unverified here, and not repeated. |
| G043 | Unbounded claims versus tests. | This file and `docs/AUDIT_REQUIREMENTS.md` pair claims with tests. Unbounded speed and coverage claims stay unmet. |
| G044 | MIT plus non-commercial. | Kept as PolyForm NC, not MIT, for this repo's own code. |
| G045 | Capacity of a combinatorial space. | Not materialized. No crash test of "quadrillions" of options, because they are not allocated. |
| G046 | Copy on Z:. | Cannot see that drive from this machine. |
| G047 | Blood. | Still no compiler to build. |
| G048 | Errata applied in code. | Not applied as a suite. |
| G049 | Telemetry mesh. | Missing. |
| G050 | Pending promises. | See `docs/AUDIT_CLAIMS.md`. |
| G051 | Transcript pages. | Not a compiler defect. |

## Ranked items that name this repo

3, 4, 12, 13, 15, 16, 29, 30, 31, 32, 41. Item 12 (ledger and Philox) is closed by tests. Item 15 is improved and still open: 6.457 ns/cell versus 0.944 ns/cell. Items 3 and 4 cannot be measured here. Item 16 stays: the default backend is C. Item 41: the 44.7 ms figure is an older window; current notes use the windows in `docs/SPEED.md` and the 290.052 ms native window above.
