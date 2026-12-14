package compile_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/0thernes/ftl/internal/compile"
	"github.com/0thernes/ftl/internal/gen"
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

func TestNativeLevenshteinChecksum(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("native ELF")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "lev")
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "examples", "levenshtein.ftl")
	words := filepath.Join(root, "bench", "testdata", "levenshtein-words.txt")
	cmd := exec.Command("go", "run", "./cmd/ftl", "build", "--backend=native", "-o", bin, src)
	cmd.Dir = filepath.Join(root, "compiler")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	run := exec.Command(bin, "50", "0", words)
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	fields := strings.Split(line, ",")
	if len(fields) != 6 || fields[5] != "554324" {
		t.Fatalf("got %q", line)
	}
}

func TestLifeTypes(t *testing.T) {
	out := buildAndRun(t, `
fn tick() -> int @swap @energy(1) { return 1; }
fn tick2() -> int @swap @energy(1) { return 2; }
fn main() {
    let t: trit = 1;
    println(t * -1);
    println(1 + 1 as trit);
    let p: posit16 = 1 as posit16;
    println((p + p) as int);
    let g = genome("10110");
    println(len(g));
    println(genome_bit(g, 0));
    let g2 = mutate(g, 0);
    println(genome_bit(g2, 0));
    println(philox(1, 1, 2, 3, 4, 5, 6));
    energy_limit(5);
    println(tick());
    println(energy_left());
    swap(tick, tick2);
    println(tick());
    let s = substrate(1, 0, 0, 0, 0);
    println(s.0);
}
`)
	want := "-1\n1\n2\n5\n1\n0\n1580244677\n1\n4\n2\n0\n"
	if out != want {
		t.Fatalf("got %q want %q", out, want)
	}
}

func TestSwapCannotWiden(t *testing.T) {
	_, _, err := compile.Front(`
fn a() -> int @swap { return 1; }
fn b() -> int @swap @energy(4) { return 2; }
fn main() { swap(a, b); }
`)
	if err == nil || !strings.Contains(err.Error(), "widen") {
		t.Fatal(err)
	}
}

func TestPEHeader(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "add.exe")
	src := filepath.Join(dir, "add.ftl")
	body := "fn main() -> int { return 2 + 3 * 4; }\n"
	if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "./cmd/ftl", "build", "--backend=pe", "-o", bin, src)
	cmd.Dir = filepath.Join("..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	b, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if string(b[:2]) != "MZ" || string(b[0x80:0x84]) != "PE\x00\x00" {
		t.Fatalf("not a PE: %q %q", b[:2], b[0x80:0x84])
	}
	if !strings.Contains(string(b), "ExitProcess") || !strings.Contains(string(b), "kernel32.dll") {
		t.Fatal("missing kernel32 import")
	}
}

func TestUnicodeOps(t *testing.T) {
	out := buildAndRun(t, `
fn main() {
    let λ: int = 2;
    if λ ≤ 3 {
        println(λ × 3);
    }
}
`)
	if out != "6\n" {
		t.Fatalf("got %q", out)
	}
}

func TestDotI8(t *testing.T) {
	out := buildAndRun(t, `
fn main() {
    var a: [i8] = make([i8], 3);
    var b: [i8] = make([i8], 3);
    a[0] = 1;
    a[1] = 2;
    a[2] = 3;
    b[0] = 4;
    b[1] = 5;
    b[2] = 6;
    println(dot_i8(a, b));
    println(dot_i8_threads(a, b, 2));
}
`)
	if out != "32\n32\n" {
		t.Fatalf("got %q", out)
	}
	out = buildAndRun(t, `
fn main() {
    var a: [i8] = make([i8], 40);
    var b: [i8] = make([i8], 40);
    for i in 0 .. 40 {
        a[i] = (i - 20) as i8;
        b[i] = (3 - i) as i8;
    }
    let s = dot_i8(a, b);
    println(s);
    println(dot_i8_isa(a, b, 4));
    println(dot_i8_isa(a, b, 5));
}
`)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 || lines[0] != lines[1] || lines[0] != lines[2] {
		t.Fatalf("avx2/vnni/ozaki diverged: %q", out)
	}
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

func TestVerbHeaderMatchesCore(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "include", "ftl_substrate.h"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	want := []string{
		"TRANSLATE", "ROTATE", "SCALE", "SHEAR", "REFLECT", "TWIST", "BEND", "FOLD",
		"INVERT", "GLUE", "PROJECT4", "GROW", "CUT", "SPLIT", "MERGE", "PHASE",
		"DRIVE", "DAMP", "OSC", "NOISE", "DELAY", "FEEDBACK", "THRESH", "SMOOTH",
		"SHARPEN", "QUANT", "SENSE", "ATTRACT", "REPEL", "ADHERE", "ENCLOSE", "EXCHANGE",
		"EMIT", "ABSORB", "ALIGN", "COUPLE", "COLOR", "BLEND", "COPY", "SELECT",
		"RANK", "ACCUM", "SCRAMBLE", "COMPRESS", "DECAY", "ADAPT", "SYMMETRIZE", "CA",
	}
	pos := 0
	for i, name := range want {
		needle := "FTL_VERB_" + name
		j := strings.Index(text[pos:], needle)
		if j < 0 {
			t.Fatalf("missing %s", needle)
		}
		pos += j + len(needle)
		if i == 0 && !strings.Contains(text, "FTL_VERB_TRANSLATE = 0") {
			t.Fatal("TRANSLATE is not verb 0")
		}
	}
	if !strings.Contains(text, "FTL_VERB_COUNT") {
		t.Fatal("no count")
	}
	if strings.Contains(text, "FTL_VERB_NOP") || strings.Contains(text, "FTL_VERB_TURN") {
		t.Fatal("header still has the stand-in verb names")
	}
}

func TestScalarEnergyRejected(t *testing.T) {
	_, _, err := compile.Front(`
fn main() { energy_scalar(1); }
`)
	if err == nil || !strings.Contains(err.Error(), "scalar energy shortcut") {
		t.Fatal(err)
	}
}

func TestLedgerNotScalar(t *testing.T) {
	file, info, err := compile.Front(`
fn tick() -> int @energy(1) { return 1; }
fn main() { energy_limit(5); tick(); println(ledger_pool(9)); println(ledger_ok()); }
`)
	if err != nil {
		t.Fatal(err)
	}
	out := gen.Generate(file, info)
	if !strings.Contains(out, "fsa_ledger_move") {
		t.Fatal("charge does not move a ledger pool")
	}
	if strings.Contains(out, "ftl_energy_left -=") {
		t.Fatal("scalar energy counter is still in the runtime")
	}
	got := buildAndRun(t, `
fn tick() -> int @energy(1) { return 1; }
fn main() {
    energy_limit(5);
    tick();
    tick();
    println(ledger_pool(4));
    println(ledger_pool(9));
    println(ledger_ok());
}
`)
	if got != "3\n2\n1\n" {
		t.Fatalf("got %q", got)
	}
}

func TestMilestonesMatchSubstrate(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc")
	}
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "examples", "milestones.ftl"))
	if err != nil {
		t.Fatal(err)
	}
	out := buildAndRun(t, string(b))
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 16 {
		t.Fatalf("lines %d\n%s", len(lines), out)
	}
	for i := 0; i < 15; i++ {
		if lines[i] != "1" {
			t.Fatalf("M%03d = %s\n%s", i+1, lines[i], out)
		}
	}
	hash := lines[15]
	ref := substrateHash(t, root)
	if hash != ref {
		t.Fatalf("ftl %s substrate %s", hash, ref)
	}
}

func substrateHash(t *testing.T, root string) string {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "h.c")
	body := `#include "fsa.h"
#include <stdio.h>
int main(void) {
    FsaWorld w;
    fsa_world_init(&w, 7);
    for (int i = 0; i < 200; i++) fsa_world_tick(&w);
    uint8_t h[32];
    fsa_world_hash(&w, h);
    for (int i = 0; i < 32; i++) printf("%02x", h[i]);
    printf("\n");
    return 0;
}
`
	if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "h")
	sub := "/tmp/ftl-substrate"
	cmd := exec.Command("gcc", "-O2", "-I"+filepath.Join(sub, "include"), "-o", bin, src,
		filepath.Join(sub, "build", "libfsa.a"), "-lm", "-lpthread")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ref: %v\n%s", err, out)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestEntropyJournal(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "p.ftl")
	if err := os.WriteFile(src, []byte("fn main() { println(entropy()); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "p")
	cmd := exec.Command("go", "run", "./cmd/ftl", "build", "-o", bin, src)
	cmd.Dir = filepath.Join("..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build %v\n%s", err, out)
	}
	run := exec.Command(bin)
	run.Dir = dir
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("run %v\n%s", err, out)
	}
	chk := filepath.Join(dir, "c.c")
	body := `#include "fsa.h"
#include <stdio.h>
#include <string.h>
int main(int argc, char **argv) {
    FsaFeral f;
    memset(&f, 0, sizeof f);
    if (fsa_feral_load(&f, argv[1]) != 0) return 2;
    if (fsa_feral_check(&f) != 0) return 3;
    printf("ok\n");
    return 0;
}
`
	if err := os.WriteFile(chk, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cbin := filepath.Join(dir, "c")
	sub := "/tmp/ftl-substrate"
	cc := exec.Command("gcc", "-O2", "-I"+filepath.Join(sub, "include"), "-o", cbin, chk,
		filepath.Join(sub, "build", "libfsa.a"), "-lm")
	if out, err := cc.CombinedOutput(); err != nil {
		t.Fatalf("cc %v\n%s", err, out)
	}
	out, err := exec.Command(cbin, filepath.Join(dir, "ftl-entropy.journal")).CombinedOutput()
	if err != nil {
		t.Fatalf("check %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("journal %q", out)
	}
}

func TestNativeLife(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("native ELF")
	}
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ file, want string }{
		{"trit_forager.ftl", "2\n"},
		{"genome_mutate.ftl", "14\n"},
	} {
		dir := t.TempDir()
		bin := filepath.Join(dir, "p")
		cmd := exec.Command("go", "run", "./cmd/ftl", "build", "--backend=native", "-o", bin, filepath.Join(root, "examples", c.file))
		cmd.Dir = filepath.Join(root, "compiler")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v\n%s", c.file, err, out)
		}
		out, err := exec.Command(bin).CombinedOutput()
		if err != nil || string(out) != c.want {
			t.Fatalf("%s got %q err %v", c.file, out, err)
		}
	}
}

func TestLifeExamples(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ file, want string }{
		{"trit_forager.ftl", "2\n"},
		{"genome_mutate.ftl", "14\n"},
	}
	for _, c := range cases {
		b, err := os.ReadFile(filepath.Join(root, "examples", c.file))
		if err != nil {
			t.Fatal(err)
		}
		if out := buildAndRun(t, string(b)); out != c.want {
			t.Fatalf("%s got %q want %q", c.file, out, c.want)
		}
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
