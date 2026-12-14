package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/0thernes/ftl/internal/compile"
	"github.com/0thernes/ftl/internal/gen"
	"github.com/0thernes/ftl/internal/native"
	"github.com/0thernes/ftl/internal/sublink"
	"github.com/0thernes/ftl/internal/uop"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "build", "run", "bench":
		if os.Args[1] == "bench" {
			if err := benchMSI(os.Args[2:]); err != nil {
				fmt.Fprintf(os.Stderr, "ftl: %s\n", err)
				os.Exit(1)
			}
			return
		}
		if err := build(os.Args[1], os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "ftl: %s\n", err)
			os.Exit(1)
		}
	case "version", "-v", "--version":
		fmt.Println("ftl v1")
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "FTL compiler v0\n\n")
	fmt.Fprintf(os.Stderr, "  ftl build [-o binary] [--emit-c] file.ftl\n")
	fmt.Fprintf(os.Stderr, "  ftl run file.ftl [-- args...]\n")
	fmt.Fprintf(os.Stderr, "\nCompiles an FTL program to a native binary via C (gcc -O3 -march=native).\n")
}

func build(cmd string, args []string) error {
	out := ""
	emitC := false
	backend := "c"
	debug := false
	var src string
	var runArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			runArgs = args[i+1:]
			i = len(args)
		case a == "--emit-c":
			emitC = true
		case a == "--debug":
			debug = true
		case a == "--release":
			debug = false
		case stringsHasPrefix(a, "--backend="):
			backend = a[len("--backend="):]
		case a == "-o":
			if i+1 >= len(args) {
				return fmt.Errorf("-o needs a path")
			}
			i++
			out = args[i]
		case stringsHasPrefix(a, "-"):
			return fmt.Errorf("unknown flag %s", a)
		default:
			if src != "" {
				return fmt.Errorf("unexpected argument %s", a)
			}
			src = a
		}
	}
	if src == "" {
		return fmt.Errorf("missing .ftl file")
	}
	text, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	file, info, err := compile.Front(string(text))
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	if backend == "interp" || backend == "jit" || backend == "uop" {
		p, err := uop.Lower(file, info)
		if err != nil {
			return err
		}
		switch backend {
		case "interp":
			v, prints, err := uop.Eval(p)
			if err != nil {
				return err
			}
			for _, n := range prints {
				fmt.Println(n)
			}
			if cmd == "run" {
				fmt.Println(v)
			}
			return nil
		case "jit":
			img, err := uop.Assemble(p)
			if err != nil {
				return err
			}
			v, err := uop.Exec(img)
			if err != nil {
				return err
			}
			fmt.Println(v)
			return nil
		default:
			img, err := uop.Assemble(p)
			if err != nil {
				return err
			}
			if out == "" {
				out = stringsTrimSuffix(filepath.Base(src), ".ftl")
			}
			if err := os.WriteFile(out, uop.ELF(img), 0o755); err != nil {
				return err
			}
			if cmd == "run" {
				r := exec.Command(out, runArgs...)
				r.Stdout = os.Stdout
				r.Stderr = os.Stderr
				if err := r.Run(); err != nil {
					if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() != 0 {
						fmt.Println(ee.ExitCode())
						return nil
					}
					return err
				}
			}
			return nil
		}
	}
	if backend == "native" || backend == "pe" {
		var img []byte
		var err error
		if backend == "pe" {
			img, err = native.CompilePE(file, info)
		} else {
			img, err = native.Compile(file, info)
		}
		if err != nil {
			return err
		}
		if out == "" {
			out = stringsTrimSuffix(filepath.Base(src), ".ftl")
		}
		if err := os.WriteFile(out, img, 0o755); err != nil {
			return err
		}
		if cmd == "run" {
			r := exec.Command(out, runArgs...)
			r.Stdout = os.Stdout
			r.Stderr = os.Stderr
			if err := r.Run(); err != nil {
				if ee, ok := err.(*exec.ExitError); ok {
					os.Exit(ee.ExitCode())
				}
				return err
			}
		}
		return nil
	}
	c := gen.GenerateDebug(file, info, debug)
	if emitC && cmd == "build" && out == "" {
		fmt.Print(c)
		return nil
	}
	dir, err := os.MkdirTemp("", "ftl-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cpath := filepath.Join(dir, "prog.c")
	if err := os.WriteFile(cpath, []byte(c), 0o644); err != nil {
		return err
	}
	if out == "" {
		base := filepath.Base(src)
		base = stringsTrimSuffix(base, ".ftl")
		out = base
		if cmd == "run" {
			out = filepath.Join(dir, "prog")
		}
	}
	if !filepath.IsAbs(out) && cmd == "build" {
		abs, err := filepath.Abs(out)
		if err != nil {
			return err
		}
		out = abs
	}
	cc := os.Getenv("FTL_CC")
	if cc == "" {
		if _, err := exec.LookPath("gcc"); err == nil {
			cc = "gcc"
		} else {
			cc = "cc"
		}
	}
	cflags := []string{
		"-O3", "-march=native", "-std=gnu11", "-fno-plt",
		"-Wno-unused-function", "-Wno-unused-variable",
	}
	if debug {
		cflags = []string{"-O0", "-g", "-std=gnu11", "-ftrapv", "-Wno-unused-function", "-Wno-unused-variable"}
	}
	cflags = append(cflags, "-o", out, cpath, "-pthread", "-lm")
	if extra := os.Getenv("FTL_CFLAGS"); extra != "" {
		cflags = append([]string{}, splitFields(extra)...)
		cflags = append(cflags, "-o", out, cpath, "-pthread", "-lm")
	}
	cflags = append(cflags, sublink.CFlags()...)
	cflags = append(cflags, "-lm")
	g := exec.Command(cc, cflags...)
	g.Stdout = os.Stdout
	g.Stderr = os.Stderr
	if err := g.Run(); err != nil {
		if os.Getenv("FTL_KEEP_C") == "1" {
			fmt.Fprintf(os.Stderr, "generated C kept at %s\n", cpath)
			os.RemoveAll(dir) // still removed by defer; print path before
		}
		return fmt.Errorf("%s failed: %w", cc, err)
	}
	if emitC {
		side := out + ".c"
		if err := os.WriteFile(side, []byte(c), 0o644); err != nil {
			return err
		}
	}
	if cmd == "run" {
		r := exec.Command(out, runArgs...)
		r.Stdout = os.Stdout
		r.Stderr = os.Stderr
		r.Stdin = os.Stdin
		if err := r.Run(); err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				os.Exit(ee.ExitCode())
			}
			return err
		}
	}
	return nil
}

func stringsHasPrefix(s, pfx string) bool { return len(s) >= len(pfx) && s[:len(pfx)] == pfx }

func stringsTrimSuffix(s, sfx string) string {
	if len(s) >= len(sfx) && s[len(s)-len(sfx):] == sfx {
		return s[:len(s)-len(sfx)]
	}
	return s
}

func splitFields(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ' ' || r == '\t' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
