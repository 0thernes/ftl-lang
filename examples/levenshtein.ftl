// Levenshtein distance, Wagner-Fischer, as specified by
// https://github.com/bddicken/languages/tree/48fce55eef1aab3d88cbc969ae0824d6fca31fcc/levenshtein
//
// Rules followed:
//   - two rows, not a full matrix (O(min(m, n)) space)
//   - the shorter string is the column axis
//   - the two rows are reused across characters (pointer swap, not a fresh allocation)
//   - distance() does not receive a preallocated buffer
//   - every unordered pair is measured; the sum is taken outside the timed region
//   - nothing about the answer is precomputed
//
// Usage: levenshtein <run_ms> <warmup_ms> <words-file>
// Output: mean_ms,std_dev_ms,min_ms,max_ms,runs,checksum

fn min3(a: i32, b: i32, c: i32) -> i32 {
    var m: i32 = a;
    if b < m {
        m = b;
    }
    if c < m {
        m = c;
    }
    return m;
}

fn levenshtein(s1: str, s2: str) -> i32 {
    var a: str = s1;
    var b: str = s2;
    if len(s1) > len(s2) {
        a = s2;
        b = s1;
    }
    let m: int = len(a);
    let n: int = len(b);
    var prev: [i32] = make([i32], m + 1);
    var curr: [i32] = make([i32], m + 1);
    for i in 0 .. m + 1 {
        prev[i] = i as i32;
    }
    for i in 1 .. n + 1 {
        curr[0] = i as i32;
        let ch2: i32 = b[i - 1];
        for j in 1 .. m + 1 {
            var cost: i32 = 1;
            if a[j - 1] == ch2 {
                cost = 0;
            }
            curr[j] = min3(prev[j] + 1, curr[j - 1] + 1, prev[j - 1] + cost);
        }
        let tmp: [i32] = prev;
        prev = curr;
        curr = tmp;
    }
    return prev[m];
}

fn distances(words: [str]) -> [i32] {
    let n: int = len(words);
    let count: int = n * (n - 1) / 2;
    var out: [i32] = make([i32], count);
    var idx: int = 0;
    for i in 0 .. n {
        for j in i + 1 .. n {
            out[idx] = levenshtein(words[i], words[j]);
            idx = idx + 1;
        }
    }
    return out;
}

fn sum_i32(xs: [i32]) -> int {
    var s: int = 0;
    let n: int = len(xs);
    for i in 0 .. n {
        s = s + (xs[i] as int);
    }
    return s;
}

fn warmup(words: [str], warmup_ms: int) {
    var total: int = 0;
    let budget: int = warmup_ms * 1000000;
    while total < budget {
        let t0: int = clock_ns();
        let d: [i32] = distances(words);
        let t1: int = clock_ns();
        total = total + (t1 - t0);
        keep(sum_i32(d));
    }
}

fn bench(words: [str], run_ms: int) {
    var samples: [int] = make([int], 4096);
    var runs: int = 0;
    var total: int = 0;
    let budget: int = run_ms * 1000000;
    var last: [i32] = distances(words);
    while total < budget {
        let t0: int = clock_ns();
        let d: [i32] = distances(words);
        let t1: int = clock_ns();
        let dt: int = t1 - t0;
        total = total + dt;
        if runs < len(samples) {
            samples[runs] = dt;
            runs = runs + 1;
            last = d;
        }
    }
    report(samples, runs, sum_i32(last));
}

fn main() {
    let argv: [str] = args();
    if len(argv) < 4 {
        println("usage: levenshtein <run_ms> <warmup_ms> <words-file>");
        return;
    }
    let run_ms: int = parse_int(argv[1]);
    let warmup_ms: int = parse_int(argv[2]);
    let text: str = read_file(argv[3]);
    let words: [str] = split_lines(text);
    if warmup_ms > 0 {
        warmup(words, warmup_ms);
    }
    bench(words, run_ms);
}
