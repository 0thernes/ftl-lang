// Genome mutation and crossover microbenchmark.
// Every bit pattern of a 0/1 string is a legal genome.
// Prints the population count of the child after a fixed number of flips.

fn bits_set(g: genome) -> int {
    var n: int = 0;
    for i in 0 .. len(g) {
        n = n + genome_bit(g, i);
    }
    return n;
}

fn main() {
    var a = genome("10110011100011110000111101010101");
    var b = genome("11110000111100001111000011110000");
    for i in 0 .. 16 {
        a = mutate(a, i);
    }
    let child = crossover(a, b, 16);
    println(bits_set(child));
}
