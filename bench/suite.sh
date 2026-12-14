#!/usr/bin/env bash
# One-shot scoreboard: Levenshtein on the upstream words file, plus a note line
# for nanoseconds per DP cell. Checksum must be 554324.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/bench/out"
mkdir -p "$OUT"
WORDS="$ROOT/bench/testdata/levenshtein-words.txt"
RUN_MS="${RUN_MS:-1500}"
WARMUP_MS="${WARMUP_MS:-300}"
CELLS="$(python3 - << PY
words=[w.rstrip('\r') for w in open("$WORDS") if w.strip()]
cells=0
for i in range(len(words)):
  for j in range(i+1,len(words)):
    a,b=len(words[i]),len(words[j])
    if a>b: a,b=b,a
    cells += a*b
print(cells)
PY
)"
echo "cells=$CELLS"

build() {
  echo "build $1" >&2
  eval "$2"
}

build ftl "(cd '$ROOT/compiler' && go build -o '$ROOT/bin/ftl' ./cmd/ftl) && '$ROOT/bin/ftl' build -o '$OUT/ftl-lev' '$ROOT/examples/levenshtein.ftl'"
build c "gcc -O3 -I'$ROOT/bench/reference' -c '$ROOT/bench/reference/benchmark.c' -o '$OUT/benchmark.o' && gcc -O3 -I'$ROOT/bench/reference' '$OUT/benchmark.o' '$ROOT/bench/reference/levenshtein.c' '$ROOT/bench/reference/run.c' -o '$OUT/c-lev' -lm"
build rust "rustc -C opt-level=3 -C lto=fat -C codegen-units=1 -C panic=abort -C debug-assertions=false -C overflow-checks=false -o '$OUT/rust-lev' '$ROOT/bench/reference/rust_levenshtein.rs'"
build zig "$HOME/zig/zig build-exe '$ROOT/bench/reference/zig_main.zig' -O ReleaseFast -femit-bin='$OUT/zig-lev' --cache-dir '$OUT/zig-cache' --global-cache-dir '$OUT/zig-cache'"
build fortran "gfortran -O3 '$ROOT/bench/reference/lev_fortran.f90' -o '$OUT/fortran-lev'"
build ada "cd '$OUT' && gnatmake -O3 -gnat2012 -D '$OUT' '$ROOT/bench/reference/lev_ada.adb' -o '$OUT/ada-lev'"
build asm "gcc -O3 -c '$ROOT/bench/reference/lev_row.s' -o '$OUT/lev_row.o' && gcc -O3 '$OUT/lev_row.o' '$ROOT/bench/reference/lev_asm_main.c' -o '$OUT/asm-lev' -lm"

normalize() {
  local line="$1"
  if [[ "$line" == *,* ]]; then
    printf '%s\n' "$line"
    return
  fi
  LINE="$line" python3 - << 'PY'
import os
parts=os.environ["LINE"].split()
mean,std,mn,mx,runs,chk=[float(p) for p in parts]
print(f"{mean:.6f},{std:.6f},{mn:.6f},{mx:.6f},{int(runs)},{int(chk)}")
PY
}

run_csv() {
  local name="$1"
  shift
  local line sum ns
  line="$(normalize "$("$@" "$RUN_MS" "$WARMUP_MS" "$WORDS" | tail -n 1)")"
  sum="$(printf '%s\n' "$line" | awk -F, '{print $6}')"
  if [[ "$sum" != "554324" ]]; then
    echo "$name bad checksum: $line" >&2
    exit 1
  fi
  ns="$(python3 - << PY
mean=float("$line".split(",")[0])
print(f"{mean*1e6/$CELLS:.3f}")
PY
)"
  printf '%s\t%s\t%s\n' "$name" "$line" "$ns"
}

{
  echo "cells=$CELLS run_ms=$RUN_MS warmup_ms=$WARMUP_MS"
  run_csv "FTL" "$OUT/ftl-lev"
  run_csv "C" "$OUT/c-lev"
  run_csv "Rust" "$OUT/rust-lev"
  run_csv "Zig" "$OUT/zig-lev"
  run_csv "Fortran" "$OUT/fortran-lev"
  run_csv "Ada" "$OUT/ada-lev"
  run_csv "SBCL" sbcl --noinform --script "$ROOT/bench/reference/lev.lisp"
  run_csv "Asm row" "$OUT/asm-lev"
} | tee "$OUT/suite.tsv"

echo "SBCL note: the script path is passed as the program; args follow." >&2
