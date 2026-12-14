package parity_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/0thernes/ftl/internal/compile"
	"github.com/0thernes/ftl/internal/native"
	"github.com/0thernes/ftl/internal/uop"
)

func TestManifest(t *testing.T) {
	root := filepath.Join("..", "..", "..", "tests", "parity")
	text, err := os.ReadFile(filepath.Join(root, "PARITY.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	linux := runtime.GOOS == "linux" && runtime.GOARCH == "amd64"
	for _, line := range strings.Split(string(text), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 6 {
			t.Fatalf("bad manifest row %q", line)
		}
		src, err := os.ReadFile(filepath.Join(root, f[0]))
		if err != nil {
			t.Fatal(err)
		}
		want, err := strconv.Atoi(f[5])
		if err != nil {
			t.Fatal(err)
		}
		file, info, err := compile.Front(string(src))
		if err != nil {
			t.Fatal(err)
		}
		if f[1] == "yes" {
			if got := cExit(t, string(src)); got != want {
				t.Fatalf("%s c exit %d want %d", f[0], got, want)
			}
		}
		p, err := uop.Lower(file, info)
		if f[2] == "yes" {
			if err != nil {
				t.Fatalf("%s interp lower: %v", f[0], err)
			}
			v, _, err := uop.Eval(p)
			if err != nil {
				t.Fatal(err)
			}
			if v != int64(want) {
				t.Fatalf("%s interp %d want %d", f[0], v, want)
			}
		} else if f[2] != "gap" {
			t.Fatalf("%s interp column %q", f[0], f[2])
		}
		if f[3] == "yes" {
			if !linux {
				t.Logf("%s jit skipped: not linux/amd64", f[0])
			} else {
				img, err := uop.Assemble(p)
				if err != nil {
					t.Fatal(err)
				}
				v, err := uop.Exec(img)
				if err != nil {
					t.Fatal(err)
				}
				if v != int64(want) {
					t.Fatalf("%s jit %d want %d", f[0], v, want)
				}
			}
		} else if f[3] != "gap" {
			t.Fatalf("%s jit column %q", f[0], f[3])
		}
		if f[4] == "yes" {
			if !linux {
				t.Logf("%s native skipped: not linux/amd64", f[0])
			} else {
				img, err := native.Compile(file, info)
				if err != nil {
					t.Fatalf("%s native: %v", f[0], err)
				}
				if got := runELF(t, img); got != want {
					t.Fatalf("%s native exit %d want %d", f[0], got, want)
				}
			}
		} else if f[4] != "gap" {
			t.Fatalf("%s native column %q", f[0], f[4])
		}
	}
}

func cExit(t *testing.T, src string) int {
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
		t.Fatalf("build: %v\n%s", err, out)
	}
	run := exec.Command(bin)
	err := run.Run()
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	t.Fatal(err)
	return -1
}

func runELF(t *testing.T, img []byte) int {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p")
	if err := os.WriteFile(path, img, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path)
	err := cmd.Run()
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	t.Fatal(err)
	return -1
}
