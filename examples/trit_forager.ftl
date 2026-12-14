// Tiny ternary forager. A trit weight of 1 steps forward, -1 steps back,
// and 0 stays. The step sign comes from a deterministic Philox draw.
// Food is collected when position reaches 4. Prints the food count.

fn clamp_pos(x: int) -> int {
    if x < 0 {
        return 0;
    }
    if x > 8 {
        return 8;
    }
    return x;
}

fn main() {
    var x: int = 0;
    var food: int = 0;
    var w: trit = 0;
    for i in 0 .. 64 {
        let r = philox(1, 1, 0, 0, i, 1, 0);
        if r % 3 == 0 {
            w = -1;
        } else {
            if r % 3 == 1 {
                w = 0;
            } else {
                w = 1;
            }
        }
        x = clamp_pos(x + (w as int));
        if x == 4 {
            food = food + 1;
            x = 0;
        }
    }
    println(food);
}
