// Package sublink finds a checkout of github.com/0thernes/ftl-substrate
// and builds libfsa.a so the FTL C backend can call it.
package sublink

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Root is the substrate checkout, or "" if none is visible.
func Root() string {
	if p := os.Getenv("FTL_SUBSTRATE"); p != "" {
		if st, err := os.Stat(filepath.Join(p, "include", "fsa.h")); err == nil && !st.IsDir() {
			return p
		}
	}
	for _, p := range []string{"/tmp/ftl-substrate", "../ftl-substrate", "../../ftl-substrate"} {
		if st, err := os.Stat(filepath.Join(p, "include", "fsa.h")); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(p)
			if err != nil {
				return p
			}
			return abs
		}
	}
	return ""
}

// Lib builds libfsa.a if needed and returns include dir plus the archive path.
func Lib() (include, archive string, err error) {
	root := Root()
	if root == "" {
		return "", "", fmt.Errorf("ftl-substrate not found; set FTL_SUBSTRATE")
	}
	include = filepath.Join(root, "include")
	archive = filepath.Join(root, "build", "libfsa.a")
	if st, err := os.Stat(archive); err == nil && st.Size() > 0 {
		return include, archive, nil
	}
	if err := os.MkdirAll(filepath.Join(root, "build"), 0o755); err != nil {
		return "", "", err
	}
	srcs, err := filepath.Glob(filepath.Join(root, "src", "*.c"))
	if err != nil {
		return "", "", err
	}
	var objs []string
	for _, src := range srcs {
		if filepath.Base(src) == "main.c" {
			continue
		}
		obj := filepath.Join(root, "build", filepath.Base(src)+".o")
		cmd := exec.Command("gcc", "-std=c11", "-O2", "-I"+include,
			"-DFSA_GIT_SHA=\"linked\"", "-c", src, "-o", obj)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", "", fmt.Errorf("gcc %s: %w\n%s", src, err, out)
		}
		objs = append(objs, obj)
	}
	args := append([]string{"rcs", archive}, objs...)
	cmd := exec.Command("ar", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", "", fmt.Errorf("ar: %w\n%s", err, out)
	}
	return include, archive, nil
}

// CFlags is what the C backend appends when the substrate is present.
func CFlags() []string {
	inc, lib, err := Lib()
	if err != nil {
		return nil
	}
	return []string{"-DFTL_SUBSTRATE=1", "-I" + inc, lib}
}
