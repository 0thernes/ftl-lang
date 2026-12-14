package compile_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0thernes/ftl/internal/compile"
)

func TestHello(t *testing.T) {
	out := buildAndRun(t, `
fn main() {
    println("hello, world");
}
`)
	if out != "hello, world\n" {
		t.Fatalf("got %q", out)
	}
}

func TestFib(t *testing.T) {
	out := buildAndRun(t, `
fn fib(n: int) -> int {
    if n < 2 {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}
fn main() {
    println(fib(10));
}
`)
	if out != "55\n" {
		t.Fatalf("got %q", out)
	}
}

func TestLevenshteinPair(t *testing.T) {
	out := buildAndRun(t, `
fn min3(a: i32, b: i32, c: i32) -> i32 {
    var m: i32 = a;
    if b < m { m = b; }
    if c < m { m = c; }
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
fn main() {
    println(levenshtein("kitten", "sitting"));
    println(levenshtein("saturday", "sunday"));
    println(levenshtein("", "abc"));
}
`)
	if out != "3\n3\n3\n" {
		t.Fatalf("got %q", out)
	}
}

func TestV1BitsEnumsGenerics(t *testing.T) {
	out := buildAndRun(t, `
const TEN: int = 10;
enum Opt { None, Some(int), }
fn id<T>(x: T) -> T { return x; }
struct Point { x: int; y: int; }
fn (p: Point) manhattan() -> int {
    var x: int = p.x;
    if x < 0 { x = 0 - x; }
    return x + p.y;
}
fn main() {
    println(id::<int>(TEN));
    println(popcount(7));
    println((15 as u8)[3..0]);
    var p: Point = Point { x: 3, y: 4 };
    println(p.manhattan());
    var o: Opt = Some(4);
    match o {
        None -> { println(0); }
        Some(v) -> { println(v); }
    }
    println(1.5 + 2.5);
    println(rotl(1 as u8, 1 as u8));
}
`)
	if out != "10\n3\n15\n7\n4\n4\n2\n" {
		t.Fatalf("got %q", out)
	}
}

func TestBoundsTrap(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "oob.ftl")
	if err := os.WriteFile(src, []byte(`
fn main() {
    var a: [int] = make([int], 2);
    a[0] = 1;
    println(a[5]);
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "oob")
	cmd := exec.Command("go", "run", "./cmd/ftl", "build", "-o", bin, src)
	cmd.Dir = filepath.Join("..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	run := exec.Command(bin)
	out, err := run.CombinedOutput()
	if err == nil {
		t.Fatalf("expected trap, got %s", out)
	}
	if !strings.Contains(string(out), "index out of bounds") {
		t.Fatalf("stderr %q", out)
	}
}

func TestNoCheckInDistance(t *testing.T) {
	c, err := compile.Compile(`
fn min3(a: i32, b: i32, c: i32) -> i32 {
    var m: i32 = a;
    if b < m { m = b; }
    if c < m { m = c; }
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
            if a[j - 1] == ch2 { cost = 0; }
            curr[j] = min3(prev[j] + 1, curr[j - 1] + 1, prev[j - 1] + cost);
        }
        let tmp: [i32] = prev;
        prev = curr;
        curr = tmp;
    }
    return prev[m];
}
fn main() {}
`)
	if err != nil {
		t.Fatal(err)
	}
	body := between(c, "static int32_t ftlu_levenshtein(FtlStr v_s1, FtlStr v_s2) {", "static void ftlu_main(void) {")
	if strings.Contains(body, "ftl_check") {
		t.Fatalf("bounds checks remain in levenshtein:\n%s", body)
	}
	if !strings.Contains(body, "int32_t __t") {
		t.Fatalf("expected stack rows, got:\n%s", body)
	}
}

func between(s, a, b string) string {
	i := strings.Index(s, a)
	j := strings.Index(s, b)
	if i < 0 || j < 0 || j < i {
		return s
	}
	return s[i:j]
}

func TestRegionAndCap(t *testing.T) {
	out := buildAndRun(t, `
fn main() {
    region bounded(64) {
        var cells: [i32] = make([i32], 4);
        cells[0] = 7;
        println(cells[0]);
    }
    cap_open(10);
    cap_narrow(4);
    cap_spend(3);
    println(cap_ceiling());
    println(cap_left());
}
`)
	if out != "7\n4\n1\n" {
		t.Fatalf("got %q", out)
	}
}

func TestRegionBudgetTrap(t *testing.T) {
	out := buildAndRunStatus(t, `
fn main() {
    region bounded(8) {
        var cells: [i32] = make([i32], 4);
        println(cells[0]);
    }
}
`, 1)
	if !strings.Contains(out, "region budget exceeded") {
		t.Fatalf("got %q", out)
	}
}

func TestCapCannotWiden(t *testing.T) {
	out := buildAndRunStatus(t, `
fn main() {
    cap_open(4);
    cap_narrow(10);
}
`, 1)
	if !strings.Contains(out, "cannot widen") {
		t.Fatalf("got %q", out)
	}
}

func TestFreeOnce(t *testing.T) {
	_, _, err := compile.Front(`
fn main() {
    var xs: [i32] = make([i32], 2);
    free(xs);
    free(xs);
}
`)
	if err == nil || !strings.Contains(err.Error(), "more than once") {
		t.Fatal(err)
	}
}

func TestRegionFreeRejected(t *testing.T) {
	_, _, err := compile.Front(`
fn main() {
    region {
        var xs: [i32] = make([i32], 2);
        free(xs);
    }
}
`)
	if err == nil || !strings.Contains(err.Error(), "region") {
		t.Fatal(err)
	}
}

func TestCheckpoint(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "note.txt")
	src := "fn main() {\n    checkpoint(\"" + filepath.ToSlash(dest) + "\", \"hello\");\n}\n"
	buildAndRun(t, src)
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello" {
		t.Fatalf("got %q", got)
	}
	missing := filepath.Join(dir, "nope.txt")
	src = "fn main() {\n    checkpoint(\"" + filepath.ToSlash(missing) + "\", \"x\");\n}\n"
	out := buildAndRunEnv(t, src, []string{"FTL_CKPT_FAIL=rename"}, 1)
	if !strings.Contains(out, "rename failed") {
		t.Fatalf("got %q", out)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("destination appeared: %v", err)
	}
}

func buildAndRun(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.ftl")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "p")
	cmd := exec.Command("go", "run", "./cmd/ftl", "build", "-o", bin, path)
	cmd.Dir = filepath.Join("..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	run := exec.Command(bin)
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("run failed: %v\n%s", err, out)
	}
	return strings.ReplaceAll(string(out), "\r\n", "\n")
}

func buildAndRunStatus(t *testing.T, src string, _ int) string {
	t.Helper()
	return buildAndRunEnv(t, src, nil, 1)
}

func buildAndRunEnv(t *testing.T, src string, env []string, _ int) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.ftl")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "p")
	cmd := exec.Command("go", "run", "./cmd/ftl", "build", "-o", bin, path)
	cmd.Dir = filepath.Join("..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	run := exec.Command(bin)
	run.Env = append(os.Environ(), env...)
	out, err := run.CombinedOutput()
	if err == nil {
		t.Fatalf("expected a failure, got %q", out)
	}
	return strings.ReplaceAll(string(out), "\r\n", "\n")
}
