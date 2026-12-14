package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// cells is the DP cell count of one call of examples/levenshtein.ftl
// on bench/testdata/levenshtein-words.txt.
const levCells = 44919840

type benchReport struct {
	Host        string   `json:"host"`
	Cores       int      `json:"cores"`
	Note        string   `json:"note"`
	Levenshtein *levRow  `json:"levenshtein,omitempty"`
	Dot         []dotRow `json:"dot,omitempty"`
	Compare     []cmpRow `json:"compare,omitempty"`
}

type levRow struct {
	Backend  string  `json:"backend"`
	MeanMS   float64 `json:"mean_ms"`
	NSPer    float64 `json:"ns_per_cell"`
	PSPer    float64 `json:"ps_per_cell"`
	Checksum string  `json:"checksum"`
	Runs     string  `json:"runs"`
}

type dotRow struct {
	ISA     string  `json:"isa"`
	Threads int     `json:"threads"`
	NSPer   float64 `json:"ns_per_mac"`
	PSPer   float64 `json:"ps_per_mac"`
	Note    string  `json:"note,omitempty"`
}

type cmpRow struct {
	Compiler string  `json:"compiler"`
	MeanMS   float64 `json:"mean_ms"`
	NSPer    float64 `json:"ns_per_cell"`
	PSPer    float64 `json:"ps_per_cell"`
	Present  bool    `json:"present"`
}

func benchMSI(args []string) error {
	outPath := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "msi" {
			continue
		}
		if args[i] == "-o" && i+1 < len(args) {
			outPath = args[i+1]
			i++
			continue
		}
		return fmt.Errorf("usage: ftl bench msi [-o result.json]")
	}
	rep := benchReport{
		Host:  runtime.GOOS + "/" + runtime.GOARCH,
		Cores: runtime.NumCPU(),
		Note:  "Picoseconds are amortized throughput of a loop. One dependent operation is not faster than one clock. This JSON is this machine, not a claim about a Core Ultra 9 275HX unless host says so.",
	}
	if row, err := timeLevenshtein(); err == nil {
		rep.Levenshtein = row
	} else {
		rep.Note += " Levenshtein: " + err.Error()
	}
	rep.Compare = compareCompilers()
	if rows, err := timeDots(); err == nil {
		rep.Dot = rows
	}
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if outPath == "" {
		os.Stdout.Write(b)
		return nil
	}
	return os.WriteFile(outPath, b, 0o644)
}

func repoRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := wd
	for i := 0; i < 6; i++ {
		if st, err := os.Stat(filepath.Join(dir, "examples", "levenshtein.ftl")); err == nil && !st.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("repo root not found from %s", wd)
}

func timeLevenshtein() (*levRow, error) {
	root, err := repoRoot()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "ftl-bench-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "lev")
	cmd := exec.Command("go", "run", "./cmd/ftl", "build", "-o", bin, filepath.Join(root, "examples", "levenshtein.ftl"))
	cmd.Dir = filepath.Join(root, "compiler")
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("build: %w\n%s", err, out)
	}
	words := filepath.Join(root, "bench", "testdata", "levenshtein-words.txt")
	run := exec.Command(bin, "400", "100", words)
	out, err := run.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("run: %w\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	f := strings.Split(line, ",")
	if len(f) != 6 {
		return nil, fmt.Errorf("bad report %q", line)
	}
	ms, err := strconv.ParseFloat(f[0], 64)
	if err != nil {
		return nil, err
	}
	ns := ms * 1e6 / levCells
	return &levRow{
		Backend:  "c",
		MeanMS:   ms,
		NSPer:    ns,
		PSPer:    ns * 1000,
		Checksum: f[5],
		Runs:     f[4],
	}, nil
}

func compareCompilers() []cmpRow {
	root, err := repoRoot()
	if err != nil {
		return nil
	}
	words := filepath.Join(root, "bench", "testdata", "levenshtein-words.txt")
	var rows []cmpRow
	if path, err := exec.LookPath("gcc"); err == nil {
		rows = append(rows, compileAndTime("gcc", path, root, words, []string{
			"-O3", "-march=native", "-I" + filepath.Join(root, "bench", "reference"),
			filepath.Join(root, "bench", "reference", "benchmark.c"),
			filepath.Join(root, "bench", "reference", "levenshtein.c"),
			filepath.Join(root, "bench", "reference", "run.c"),
			"-lm",
		}))
	} else {
		rows = append(rows, cmpRow{Compiler: "gcc", Present: false})
	}
	if path, err := exec.LookPath("clang"); err == nil {
		rows = append(rows, compileAndTime("clang", path, root, words, []string{
			"-O3", "-march=native", "-I" + filepath.Join(root, "bench", "reference"),
			filepath.Join(root, "bench", "reference", "benchmark.c"),
			filepath.Join(root, "bench", "reference", "levenshtein.c"),
			filepath.Join(root, "bench", "reference", "run.c"),
			"-lm",
		}))
	} else {
		rows = append(rows, cmpRow{Compiler: "clang", Present: false})
	}
	if path, err := exec.LookPath("rustc"); err == nil {
		rows = append(rows, compileAndTime("rustc", path, root, words, []string{
			"-C", "opt-level=3", "-C", "lto=fat",
			filepath.Join(root, "bench", "reference", "rust_levenshtein.rs"),
		}))
	} else {
		rows = append(rows, cmpRow{Compiler: "rustc", Present: false})
	}
	return rows
}

func compileAndTime(name, bin, root, words string, args []string) cmpRow {
	dir, err := os.MkdirTemp("", "ftl-cmp-")
	if err != nil {
		return cmpRow{Compiler: name, Present: true}
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "lev")
	cmdArgs := append([]string{}, args...)
	cmdArgs = append([]string{"-o", out}, cmdArgs...)
	cmd := exec.Command(bin, cmdArgs...)
	if msg, err := cmd.CombinedOutput(); err != nil {
		return cmpRow{Compiler: name, Present: true}
	} else {
		_ = msg
	}
	run := exec.Command(out, "400", "100", words)
	msg, err := run.CombinedOutput()
	if err != nil {
		return cmpRow{Compiler: name, Present: true}
	}
	lines := strings.Split(strings.TrimSpace(string(msg)), "\n")
	f := strings.Split(lines[len(lines)-1], ",")
	if len(f) < 6 {
		return cmpRow{Compiler: name, Present: true}
	}
	ms, err := strconv.ParseFloat(f[0], 64)
	if err != nil {
		return cmpRow{Compiler: name, Present: true}
	}
	ns := ms * 1e6 / levCells
	return cmpRow{Compiler: name, Present: true, MeanMS: ms, NSPer: ns, PSPer: ns * 1000}
}

func timeDots() ([]dotRow, error) {
	root, err := repoRoot()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "ftl-dot-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "dot")
	cmd := exec.Command("go", "run", "./cmd/ftl", "build", "-o", bin, filepath.Join(root, "examples", "dot_time.ftl"))
	cmd.Dir = filepath.Join(root, "compiler")
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("dot build: %w\n%s", err, out)
	}
	type job struct {
		isa, threads int
		name         string
	}
	jobs := []job{{2, 1, "avx2"}, {4, 1, "vnni"}, {5, 1, "ozaki"}, {2, 1, "avx2"}, {2, 2, "avx2"}, {2, 4, "avx2"}, {2, runtime.NumCPU(), "avx2"}}
	if runtime.NumCPU() < 24 {
		jobs = append(jobs, job{2, 24, "avx2"})
	}
	var rows []dotRow
	seen := map[string]bool{}
	for _, j := range jobs {
		key := fmt.Sprintf("%s-%d", j.name, j.threads)
		if seen[key] {
			continue
		}
		seen[key] = true
		n := "262144"
		reps := "4"
		if j.name == "ozaki" {
			n = "4096"
			reps = "2"
		}
		args := []string{n, reps, strconv.Itoa(j.isa), strconv.Itoa(j.threads)}
		if j.threads > 1 {
			args[2] = "2"
		}
		out, err := exec.Command(bin, args...).CombinedOutput()
		if err != nil {
			rows = append(rows, dotRow{ISA: j.name, Threads: j.threads, Note: err.Error()})
			continue
		}
		f := strings.Fields(string(out))
		if len(f) < 2 {
			rows = append(rows, dotRow{ISA: j.name, Threads: j.threads, Note: "bad output " + string(out)})
			continue
		}
		ps, _ := strconv.ParseFloat(f[len(f)-1], 64)
		note := "amortized throughput; acc=" + f[0]
		if j.threads > 1 {
			note += "; includes thread create and join; n=262144, so this is not the large-vector table in docs/SPEED.md"
		}
		if j.name == "vnni" {
			note += "; vpdpbusd with a +128 bias, slower than AVX2 on this host"
		}
		if j.name == "ozaki" {
			note += "; exact residue dot, n=4096, not the fast path"
		}
		if j.threads == 24 && runtime.NumCPU() < 24 {
			note += "; 24 threads on fewer cores, not a 275HX result"
		}
		rows = append(rows, dotRow{ISA: j.name, Threads: j.threads, NSPer: ps / 1000, PSPer: ps, Note: note})
	}
	return rows, nil
}
