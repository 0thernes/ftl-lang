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
