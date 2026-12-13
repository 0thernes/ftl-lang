#!/usr/bin/env bash
# Build and time FTL against the upstream C, Zig, and Rust Levenshtein entries.
# Same words file, same checksum (554324), in-process timing of distances().
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/bench/out"
mkdir -p "$OUT"

RUN_MS="${RUN_MS:-2000}"
WARMUP_MS="${WARMUP_MS:-400}"
WORDS="$ROOT/bench/testdata/levenshtein-words.txt"
EXPECTED="554324"
ZIG="${ZIG:-$HOME/zig/zig}"

echo "Building FTL compiler"
(cd "$ROOT/compiler" && go build -o "$ROOT/bin/ftl" ./cmd/ftl)

echo "Building FTL levenshtein (gcc -O3 -march=native)"
"$ROOT/bin/ftl" build -o "$OUT/ftl-lev" "$ROOT/examples/levenshtein.ftl"

echo "Building FTL levenshtein (gcc -O3, same family of flags as upstream C)"
FTL_CFLAGS="-O3 -std=gnu11 -fno-plt -Wno-unused-function -Wno-unused-variable" \
  "$ROOT/bin/ftl" build -o "$OUT/ftl-lev-o3" "$ROOT/examples/levenshtein.ftl"

echo "Building upstream C (gcc -O3)"
gcc -O3 -I"$ROOT/bench/reference" -c "$ROOT/bench/reference/benchmark.c" -o "$OUT/benchmark.o"
gcc -O3 -I"$ROOT/bench/reference" "$OUT/benchmark.o" \
  "$ROOT/bench/reference/levenshtein.c" "$ROOT/bench/reference/run.c" \
  -o "$OUT/c-lev" -lm

echo "Building upstream C (gcc -O3 -march=native)"
gcc -O3 -march=native -I"$ROOT/bench/reference" "$OUT/benchmark.o" \
  "$ROOT/bench/reference/levenshtein.c" "$ROOT/bench/reference/run.c" \
  -o "$OUT/c-lev-native" -lm

echo "Building Rust reference (cargo-release equivalent flags)"
rustc -C opt-level=3 -C lto=fat -C codegen-units=1 -C panic=abort \
  -C debug-assertions=false -C overflow-checks=false \
  -o "$OUT/rust-lev" "$ROOT/bench/reference/rust_levenshtein.rs"

echo "Building Zig reference (ReleaseFast)"
"$ZIG" build-exe "$ROOT/bench/reference/zig_main.zig" \
  -O ReleaseFast \
  -femit-bin="$OUT/zig-lev" \
  --cache-dir "$OUT/zig-cache" \
  --global-cache-dir "$OUT/zig-cache"

run_one() {
  local name="$1"
  local bin="$2"
  shift 2
  echo "Running $name"
  local line
  line="$("$bin" "$RUN_MS" "$WARMUP_MS" "$WORDS" | tail -n 1)"
  local sum
  sum="$(printf '%s\n' "$line" | awk -F, '{print $6}')"
  if [[ "$sum" != "$EXPECTED" ]]; then
    echo "$name checksum $sum, expected $EXPECTED" >&2
    echo "$line" >&2
    exit 1
  fi
  printf '%s\t%s\n' "$name" "$line"
}

{
  echo "run_ms=$RUN_MS warmup_ms=$WARMUP_MS"
  echo "words=$WORDS expected=$EXPECTED"
  run_one "FTL" "$OUT/ftl-lev"
  run_one "FTL -O3" "$OUT/ftl-lev-o3"
  run_one "C" "$OUT/c-lev"
  run_one "C -march=native" "$OUT/c-lev-native"
  run_one "Rust" "$OUT/rust-lev"
  run_one "Zig" "$OUT/zig-lev"
} | tee "$OUT/results.tsv"

echo
echo "Machine:"
lscpu | awk -F: '/Model name|CPU\(s\)|Thread|MHz|Architecture/ {gsub(/^[ \t]+/, "", $2); print}'
gcc --version | head -1
rustc --version
"$ZIG" version
uname -sr
echo "Results written to $OUT/results.tsv"
