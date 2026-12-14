// One creature, one bounded region. The bytes are the memory budget.
// Leaving the region releases every make inside it. free of that memory
// is rejected by the checker.

fn main() {
    region bounded(64) {
        var cells: [i32] = make([i32], 4);
        cells[0] = 7;
        println(cells[0]);
        println(region_left());
    }
}
