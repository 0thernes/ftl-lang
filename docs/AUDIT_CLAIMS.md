# Claims from earlier reports

Checked against ftl-lang main on 14 Dec 2026. Verdicts are verified, wrong, or unverified. Prompt text is not copied.

| Claim | Verdict | Evidence |
| --- | --- | --- |
| Levenshtein checksum 554324 | verified | `go test ./internal/compile -run TestNativeLevenshteinChecksum` passed this session. The C-backend bench printed 554324. |
| C backend about 42.4 ms, 0.944 ns/cell, on the long window in docs/SPEED.md | verified as that window | The file still records 42.399 ms, 29 runs. A later `ftl bench msi` window (400 ms run) printed 42.869 ms, 0.954 ns/cell, 10 runs. The short window is not under 0.948. |
| Early reply of 44.7 ms FTL, 65.3 Rust, 70.8 C, 112.1 Zig | wrong as a current number | Superseded by later windows. gcc on the short bench was 69.991 ms. rustc on that same short bench was 125.835 ms. Those are not the early figures. |
| Native ELF one call about 411 ms | wrong as the current binary | Superseded. Mean 290.052 ms, 3 runs, checksum 554324, 800 ms budget, this VM. 6.457 ns/cell, 6457 ps/cell. |
| Native mean 296.093 ms, 6.591 ns/cell | wrong as the current binary | That was the previous binary. This binary measured 290.052 ms. |
| `@energy` is a scalar counter | wrong | `TestLedgerNotScalar`: generated code calls `fsa_ledger_move`; two charges from 5 leave ATP 3 and heat 2. |
| `alife.Draw` packing differs from language `philox` | wrong | `TestPhiloxMatchesLanguageVector`: Go, FTL, and `fsa_philox_u32` return 1580244677. |
| Slice-base pinning fixed the native gap | wrong | Tried. Checksum became 103578. Reverted. The gap remains. |
| AVX-VNNI dot is faster than AVX2 | wrong on this host | `ftl bench msi`: AVX2 0.080 ns/MAC (80 ps); VNNI 0.227 ns/MAC (227 ps); same accumulator. |
| Ozaki dot is the fast path | wrong | isa 5 matched the scalar sum in `TestDotI8` and measured 75.518 ns/MAC on 4096 elements. |
| 24-thread speedup on this VM | wrong | `ftl bench msi` on n=262144: 1 thread 0.080 ns, 24 threads 3.138 ns. Create/join is inside the number. Not a 275HX run. |
| M001–M015 done as specified | unverified as the full row text | `TestMilestonesMatchSubstrate` prints 1 fifteen times and the hash matches. The rows ask for more than that fixture. Status in the rescore is partial. |
| Blood beaten | unverified | No compiler in the Blood repo. Not run. |
| Measured on the 275HX or the 5070 Ti | unverified | This machine is a 4-core Linux VM. |
| e-graph fold reduces heavy ops 4 to 0 | verified | `go test ./internal/uop -run TestFoldShrinks`. |
| Entropy journal matches the substrate checker | verified | `go test ./internal/compile -run TestEntropyJournal`. |
| License is PolyForm Noncommercial and docs are CC BY-NC | verified | `LICENSE` and `LICENSE-DOCS` on main since 18d89b0. Not re-hashed this session. |
| R03458 is done because the license is non-commercial | wrong | The row also names MIT and Apache. Own code is not under those. Second pass marks R03458 partial. |
