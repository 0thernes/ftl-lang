// Runs substrate milestones M001 through M015, then the same
// 200-tick world the substrate hashes. The last line is that hash.

fn main() {
    var i: int = 1;
    while i <= 15 {
        println(milestone(i));
        i = i + 1;
    }
    world_init(7);
    world_ticks(200);
    println(world_hash());
}
