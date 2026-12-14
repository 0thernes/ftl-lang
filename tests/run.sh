#!/usr/bin/env bash
# End-to-end checks against a built bin/ftl. `make test` builds it first.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FTL="$ROOT/bin/ftl"
OUT="$(mktemp -d)"
trap 'rm -rf "$OUT"' EXIT

build() {
  "$FTL" build -o "$OUT/$1" "$ROOT/examples/$2"
}

build hello hello.ftl
got="$("$OUT/hello")"
[[ "$got" == "hello, world" ]]

build fib fibonacci.ftl
got="$("$OUT/fib" 10)"
[[ "$got" == "55" ]]

build structs structs.ftl
got="$("$OUT/structs")"
[[ "$got" == "8" ]]

build loops loops.ftl
# 10_000 * sum_{j=0}^{9999} (j % 10) + r, at index r.
# sum of one residue class: 1000 of each 0..9, so sum = 1000*(0+...+9) = 45000.
# a[r] = 45000 + r. For r=0, u=10: 45000.
got="$("$OUT/loops" 10 0)"
[[ "$got" == "45000" ]]

build lev levenshtein.ftl
line="$("$OUT/lev" 400 100 "$ROOT/bench/testdata/levenshtein-words.txt" | tail -n 1)"
sum="$(printf '%s\n' "$line" | awk -F, '{print $6}')"
[[ "$sum" == "554324" ]]

# Out-of-bounds must abort.
cat > "$OUT/oob.ftl" << 'EOF'
fn main() {
    var a: [int] = make([int], 2);
    println(a[3]);
}
EOF
"$FTL" build -o "$OUT/oob" "$OUT/oob.ftl"
set +e
"$OUT/oob" >"$OUT/oob.out" 2>"$OUT/oob.err"
code=$?
set -e
[[ "$code" -ne 0 ]]
grep -q "index out of bounds" "$OUT/oob.err"

echo "tests passed"
