# Memory, capabilities, checkpoints

These are reimplementations of designs in [tsotchke/eshkol](https://github.com/tsotchke/eshkol) at `aae4153`. No Eshkol source is copied. See [THIRD_PARTY.md](../THIRD_PARTY.md).

## Regions

```ftl
region {
    var xs: [i32] = make([i32], 8);
}
region bounded(64) {
    var cells: [i32] = make([i32], 4);
    println(region_left());
    println(region_fit(16));
}
```

A region is a bump allocator. `make` inside it comes from that bump, not from `malloc`, and the whole bump is released at the closing brace. A bounded region does not grow. An allocation that does not fit prints `ftl: region budget exceeded` and aborts. That is a defined trap, not a null pointer. `region_fit` is the check you can branch on; `region_left` is the bytes still unused (`-1` outside a region).

`free` of a name allocated in a region is a compile error. So is returning a slice or `rawptr` from inside a region: the pointer would dangle when the region ends. A scalar computed inside the region is copied out first, then the region is released.

`free` of an ordinary heap array is once. A second `free` of the same name, or a `free` inside a loop, is a compile error. An `if` that frees on either branch marks the name freed, so a later `free` is rejected even when one path would have been safe.

The native ELF backend does not implement regions. They lower through the C backend.

## Capabilities

One process-local budget. It can be opened and it can be narrowed. There is no widen operation.

```ftl
cap_open(10);
cap_narrow(4);
cap_spend(3);
println(cap_left());
```

`cap_open` of a larger ceiling after the budget is open, and `cap_narrow` above the ceiling, both abort with `capability denied: cannot widen`. Spending past the remainder aborts with `capability denied: budget`. Denial is a message on stderr, not a silent success.

## Checkpoints

`checkpoint(path, data)` writes `path.tmp`, `fflush`es, `fsync`s the file, `rename`s it onto `path`, then `fsync`s the parent directory. Eshkol's atomic save skips `fsync`. Directory `fsync` is POSIX; the Windows C backend still `fsync`s the file via `_commit` and does not fsync the directory.

`FTL_CKPT_FAIL` may be `write`, `fsync`, `rename`, or `dirsync`. A failure before `rename` leaves the destination absent. `dirsync` fails after the rename, so the file is already in place and the process still aborts.

## Parity

[tests/parity/PARITY.tsv](../tests/parity/PARITY.tsv) names programs that the C backend, the interpreter, the Linux JIT, and the Linux ELF must all return. A cell marked `gap` would be a known miss. These two rows have no gaps. String programs and `println` are not in the manifest: the JIT does not print, and the native splitter is not implemented.

## Not on the Levenshtein path

`compiler/internal/egraph` saturates `x+0`, `x*1`, and `x*0`. It is not applied to code generation.

`compiler/internal/exact` is an Ozaki-style multi-modulus dot product with CRT reconstruction, tested against `big.Int`. The modulus pool is ours, not Eshkol's table. It is not the residue code in ftl-substrate, and it is not used by the Levenshtein program.
