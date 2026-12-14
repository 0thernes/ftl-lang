// Value structs. Small enough to show the v0 data-type story.

struct Point {
    x: int;
    y: int;
}

fn manhattan(p: Point) -> int {
    var x: int = p.x;
    var y: int = p.y;
    if x < 0 {
        x = 0 - x;
    }
    if y < 0 {
        y = 0 - y;
    }
    return x + y;
}

fn main() {
    var p: Point = Point { x: 3, y: -4 };
    p.x = p.x + 1;
    println(manhattan(p));
}
