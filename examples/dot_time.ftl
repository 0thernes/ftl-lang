// Times one int8 dot kernel. Args: n reps isa threads
// Prints: acc,ns_per_mac_x1000  (the second field is picoseconds, an integer)

fn main() {
    let argv: [str] = args();
    var n: int = 262144;
    var reps: int = 8;
    var isa: int = 2;
    var threads: int = 1;
    if len(argv) > 1 { n = parse_int(argv[1]); }
    if len(argv) > 2 { reps = parse_int(argv[2]); }
    if len(argv) > 3 { isa = parse_int(argv[3]); }
    if len(argv) > 4 { threads = parse_int(argv[4]); }
    var a: [i8] = make([i8], n);
    var b: [i8] = make([i8], n);
    for i in 0 .. n {
        a[i] = ((i * 3) - 100) as i8;
        b[i] = (50 - i) as i8;
    }
    var acc: int = 0;
    let t0: int = clock_ns();
    for r in 0 .. reps {
        if threads > 1 {
            acc = acc + dot_i8_threads(a, b, threads);
        } else {
            acc = acc + dot_i8_isa(a, b, isa);
        }
    }
    let dt: int = clock_ns() - t0;
    let ops: int = reps * n;
    var ps: int = 0;
    if ops > 0 {
        ps = (dt * 1000) / ops;
    }
    println(acc);
    println(ps);
}
