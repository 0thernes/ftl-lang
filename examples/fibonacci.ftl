// Naive recursive Fibonacci, the same algorithm class as bddicken/languages.
// The benchmark times fib(n) itself; this program prints fib of the first argument,
// or fib(30) when none is given.

fn fib(n: int) -> int {
    if n < 2 {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}

fn main() {
    let argv: [str] = args();
    var n: int = 30;
    if len(argv) > 1 {
        n = parse_int(argv[1]);
    }
    println(fib(n));
}
