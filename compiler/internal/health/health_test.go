package health

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCutoffsMatchSubstrate(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "c.c")
	body := `#include "fsa.h"
#include <stdio.h>
int main(void) {
    printf("%u %u\n", fsa_health_rct_cutoff(4.0), fsa_health_apt_cutoff(4.0, 512));
    FsaHealth h;
    memset(&h, 0, sizeof h);
    uint8_t stuck[64];
    memset(stuck, 7, sizeof stuck);
    printf("%d\n", fsa_health_feed(&h, stuck, 64));
    return 0;
}
`
	// string.h via fsa? add it
	body = "#include <string.h>\n" + body
	if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "c")
	sub := "/tmp/ftl-substrate"
	cmd := exec.Command("gcc", "-O2", "-I"+filepath.Join(sub, "include"), "-o", bin, src,
		filepath.Join(sub, "build", "libfsa.a"), "-lm")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(string(out))
	if len(f) != 3 {
		t.Fatalf("%q", out)
	}
	rct, _ := strconv.Atoi(f[0])
	apt, _ := strconv.Atoi(f[1])
	code, _ := strconv.Atoi(f[2])
	if uint32(rct) != RCTCutoff(4) || uint32(apt) != APTCutoff(4, 512) {
		t.Fatalf("cutoff go %d %d c %d %d", RCTCutoff(4), APTCutoff(4, 512), rct, apt)
	}
	stuck := make([]byte, 64)
	for i := range stuck {
		stuck[i] = 7
	}
	if got := NewTester().Feed(stuck); got != code {
		t.Fatalf("feed go %d c %d", got, code)
	}
	if code != -2 {
		t.Fatalf("stuck sample should fail RCT, got %d", code)
	}
}

func TestFreshBytesPass(t *testing.T) {
	b := make([]byte, 200)
	for i := range b {
		b[i] = byte(i)
	}
	if got := NewTester().Feed(b); got != 0 {
		t.Fatal(got)
	}
}
