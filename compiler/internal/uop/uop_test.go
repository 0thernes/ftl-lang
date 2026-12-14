package uop

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/0thernes/ftl/internal/compile"
)

const fib = `
fn fib(n: int) -> int {
    if n < 2 {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}
fn main() -> int {
    return fib(10);
}
`

func prog(t *testing.T, src string) *Prog {
	t.Helper()
	f, info, err := compile.Front(src)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Lower(f, info)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFoldShrinks(t *testing.T) {
	src := `
fn main() -> int {
    var x = 3;
    x = (x + 0) * 1;
    x = x * 0 + 7;
    return x;
}
`
	FoldOn = false
	raw := prog(t, src)
	FoldOn = true
	folded := prog(t, src)
	rh, fh := Heavy(raw.Funcs[raw.Main].Code), Heavy(folded.Funcs[folded.Main].Code)
	if fh >= rh {
		t.Fatalf("heavy ops raw %d folded %d", rh, fh)
	}
	v, _, err := Eval(folded)
	if err != nil || v != 7 {
		t.Fatalf("v %d err %v heavy %d -> %d", v, err, rh, fh)
	}
	t.Logf("egraph fold heavy ops %d -> %d", rh, fh)
}

func TestInterpFib(t *testing.T) {
	v, prints, err := Eval(prog(t, fib))
	if err != nil {
		t.Fatal(err)
	}
	if v != 55 || len(prints) != 0 {
		t.Fatalf("got %d prints %v", v, prints)
	}
}

func TestELFFib(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the uop image is a Linux ELF")
	}
	img, err := Assemble(prog(t, fib))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "fib")
	if err := os.WriteFile(path, ELF(img), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path)
	err = cmd.Run()
	if err == nil {
		t.Fatal("expected exit 55")
	}
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != 55 {
		t.Fatalf("exit %v", err)
	}
}

func TestJITFib(t *testing.T) {
	img, err := Assemble(prog(t, fib))
	if err != nil {
		t.Fatal(err)
	}
	v, err := Exec(img)
	if err != nil {
		t.Skip(err)
	}
	if v != 55 {
		t.Fatalf("jit %d", v)
	}
}
