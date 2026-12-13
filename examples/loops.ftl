// The loops microbenchmark from bddicken/languages: 10_000 by 10_000
// iterations of a running sum, then one random offset per row.
// Upstream seeds the RNG from the clock, so the checksum is not stable.
// This program takes u and r on the command line so the result is reproducible.
//   ftl run examples/loops.ftl -- 10 1234

fn loops(u: int, r: int) -> int {
    var a: [int] = make([int], 10000);
    for i in 0 .. 10000 {
        for j in 0 .. 10000 {
            a[i] = a[i] + (j % u);
        }
        a[i] = a[i] + r;
    }
    return a[r];
}

fn main() {
    let argv: [str] = args();
    var u: int = 10;
    var r: int = 0;
    if len(argv) > 1 {
        u = parse_int(argv[1]);
    }
    if len(argv) > 2 {
        r = parse_int(argv[2]);
    }
    println(loops(u, r));
}
