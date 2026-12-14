package native

import (
	"debug/elf"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/0thernes/ftl/internal/gen"
)

// lifeBlob compiles freestanding helpers and returns their image plus
// symbol offsets from the start of that image. loadAt is the virtual
// address of image[0].
func lifeBlob(loadAt uint64) ([]byte, map[string]int, error) {
	dir, err := os.MkdirTemp("", "ftl-life-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "life.c")
	if err := os.WriteFile(src, []byte(lifeC()), 0o644); err != nil {
		return nil, nil, err
	}
	obj := filepath.Join(dir, "life.o")
	cmd := exec.Command("gcc", "-std=c11", "-O2", "-ffreestanding", "-fno-pic",
		"-fno-asynchronous-unwind-tables", "-c", src, "-o", obj)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, nil, fmt.Errorf("life blob: %w\n%s", err, out)
	}
	return linkObject(obj, loadAt)
}

func lifeC() string {
	return `#include <stdint.h>
#include <stddef.h>
` + gen.PositC() + `
static uint8_t heap[1 << 16];
static uint32_t heap_at;
static uint8_t *bump(uint32_t n) {
    uint32_t a = (heap_at + 7u) & ~7u;
    if (a + n > sizeof heap) return 0;
    heap_at = a + n;
    for (uint32_t i = 0; i < n; i++) heap[a + i] = 0;
    return heap + a;
}
int8_t rt_trit_clamp(int64_t x) {
    if (x > 1) return 1;
    if (x < -1) return -1;
    return (int8_t)x;
}
int8_t rt_trit_add(int8_t a, int8_t b) { return rt_trit_clamp((int64_t)a + b); }
int8_t rt_trit_sub(int8_t a, int8_t b) { return rt_trit_clamp((int64_t)a - b); }
int8_t rt_trit_mul(int8_t a, int8_t b) { return rt_trit_clamp((int64_t)a * b); }
int8_t rt_trit_neg(int8_t a) { return rt_trit_clamp(-(int64_t)a); }
static uint32_t roundp(uint32_t *c0, uint32_t *c1, uint32_t *c2, uint32_t *c3, uint32_t *k0, uint32_t *k1) {
    uint64_t p0 = (uint64_t)0xD2511F53u * *c0;
    uint64_t p1 = (uint64_t)0xCD9E8D57u * *c2;
    uint32_t n0 = (uint32_t)(p1 >> 32) ^ *c1 ^ *k0;
    uint32_t n1 = (uint32_t)p1;
    uint32_t n2 = (uint32_t)(p0 >> 32) ^ *c3 ^ *k1;
    uint32_t n3 = (uint32_t)p0;
    *c0 = n0; *c1 = n1; *c2 = n2; *c3 = n3;
    *k0 += 0x9E3779B9u; *k1 += 0xBB67AE85u;
    return n0;
}
int64_t rt_philox(int64_t seed, int64_t domain, int64_t entity, int64_t organ, int64_t tick, int64_t packed) {
    uint32_t k0 = (uint32_t)seed;
    uint32_t k1 = 1u ^ ((uint32_t)domain * 0x9E3779B9u) ^ (((uint32_t)packed) * 0x85EBCA6Bu);
    uint32_t c0 = (uint32_t)entity, c1 = (uint32_t)organ, c2 = (uint32_t)tick, c3 = (uint32_t)(packed >> 32);
    uint32_t out = 0;
    for (int r = 0; r < 10; r++) out = roundp(&c0, &c1, &c2, &c3, &k0, &k1);
    (void)out;
    return (int64_t)c0;
}
typedef struct { uint8_t *ptr; int64_t len; } RTG;
RTG rt_genome(const char *s, int64_t n) {
    RTG g; g.len = n; g.ptr = bump((uint32_t)((n > 0 ? (n + 7) / 8 : 1)));
    if (!g.ptr) { g.len = 0; return g; }
    for (int64_t i = 0; i < n; i++) if (s[i] == '1') g.ptr[i / 8] |= (uint8_t)(1u << (i % 8));
    return g;
}
int64_t rt_genome_bit(RTG g, int64_t i) {
    if (i < 0 || i >= g.len || !g.ptr) return 0;
    return (g.ptr[i / 8] >> (i % 8)) & 1;
}
RTG rt_mutate(RTG g, int64_t i) {
    if (i >= 0 && i < g.len && g.ptr) g.ptr[i / 8] ^= (uint8_t)(1u << (i % 8));
    return g;
}
static int gbit(RTG g, int64_t i) {
    if (i < 0 || i >= g.len || !g.ptr) return 0;
    return (g.ptr[i / 8] >> (i % 8)) & 1;
}
RTG rt_crossover(RTG a, RTG b, int64_t point) {
    int64_t n = a.len > b.len ? a.len : b.len;
    if (point < 0) point = 0;
    if (point > n) point = n;
    RTG g; g.len = n; g.ptr = bump((uint32_t)(n > 0 ? (n + 7) / 8 : 1));
    if (!g.ptr) { g.len = 0; return g; }
    for (int64_t i = 0; i < n; i++) if (i < point ? gbit(a, i) : gbit(b, i)) g.ptr[i / 8] |= (uint8_t)(1u << (i % 8));
    return g;
}
int64_t rt_posit_from_i64(int64_t v) { return (int64_t)ftl_posit16_from_i32((int32_t)v); }
int64_t rt_posit_add(int64_t a, int64_t b) { return (int64_t)ftl_posit16_add((uint16_t)a, (uint16_t)b); }
int64_t rt_posit_as_i64(int64_t p) { int nar = 0; return (int64_t)ftl_posit16_to_i32((uint16_t)p, &nar); }
`
}

func linkObject(path string, loadAt uint64) ([]byte, map[string]int, error) {
	f, err := elf.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	type placed struct {
		sec  *elf.Section
		addr uint64
		off  int
	}
	var order []placed
	at := uint64(0)
	for _, s := range f.Sections {
		if s.Flags&elf.SHF_ALLOC == 0 || (s.Type != elf.SHT_PROGBITS && s.Type != elf.SHT_NOBITS) {
			continue
		}
		align := s.Addralign
		if align < 1 {
			align = 1
		}
		if at%align != 0 {
			at += align - at%align
		}
		order = append(order, placed{sec: s, addr: loadAt + at, off: int(at)})
		at += s.Size
	}
	img := make([]byte, at)
	secAt := map[*elf.Section]placed{}
	for _, p := range order {
		secAt[p.sec] = p
		if p.sec.Type == elf.SHT_PROGBITS && p.sec.Size > 0 {
			b, err := p.sec.Data()
			if err != nil {
				return nil, nil, err
			}
			copy(img[p.off:], b)
		}
	}
	syms, err := rawSymbols(f)
	if err != nil {
		return nil, nil, err
	}
	symAddr := map[elf.SectionIndex]uint64{}
	for i, s := range f.Sections {
		if p, ok := secAt[s]; ok {
			symAddr[elf.SectionIndex(i)] = p.addr
		}
	}
	addrOf := func(sym elf.Symbol) (uint64, bool) {
		if sym.Section == elf.SHN_UNDEF {
			return 0, false
		}
		base, ok := symAddr[sym.Section]
		if !ok {
			return 0, false
		}
		return base + sym.Value, true
	}
	for _, s := range f.Sections {
		if s.Type != elf.SHT_RELA {
			continue
		}
		target := f.Sections[s.Info]
		tp, ok := secAt[target]
		if !ok {
			continue
		}
		rs, err := s.Data()
		if err != nil {
			return nil, nil, err
		}
		for off := 0; off+24 <= len(rs); off += 24 {
			rOff := binary.LittleEndian.Uint64(rs[off:])
			info := binary.LittleEndian.Uint64(rs[off+8:])
			add := int64(binary.LittleEndian.Uint64(rs[off+16:]))
			typ := elf.R_X86_64(info & 0xffffffff)
			si := int(info >> 32)
			if si < 0 || si >= len(syms) {
				return nil, nil, fmt.Errorf("reloc symbol %d", si)
			}
			S, ok := addrOf(syms[si])
			if !ok {
				return nil, nil, fmt.Errorf("undefined %s", syms[si].Name)
			}
			P := tp.addr + rOff
			loc := tp.off + int(rOff)
			var val int64
			switch typ {
			case elf.R_X86_64_PC32, elf.R_X86_64_PLT32:
				val = int64(S) + add - int64(P)
				if loc < 0 || loc+4 > len(img) {
					return nil, nil, fmt.Errorf("pc32 out of range")
				}
				binary.LittleEndian.PutUint32(img[loc:], uint32(val))
			case elf.R_X86_64_32, elf.R_X86_64_32S:
				val = int64(S) + add
				binary.LittleEndian.PutUint32(img[loc:], uint32(val))
			case elf.R_X86_64_64:
				val = int64(S) + add
				binary.LittleEndian.PutUint64(img[loc:], uint64(val))
			default:
				return nil, nil, fmt.Errorf("reloc %s", typ)
			}
		}
	}
	outSym := map[string]int{}
	for _, s := range syms {
		if elf.ST_BIND(s.Info) == elf.STB_LOCAL || s.Name == "" {
			continue
		}
		a, ok := addrOf(s)
		if !ok {
			continue
		}
		outSym[s.Name] = int(a - loadAt)
	}
	return img, outSym, nil
}

func rawSymbols(f *elf.File) ([]elf.Symbol, error) {
	var symtab *elf.Section
	for _, s := range f.Sections {
		if s.Type == elf.SHT_SYMTAB {
			symtab = s
			break
		}
	}
	if symtab == nil {
		return nil, fmt.Errorf("no symtab")
	}
	b, err := symtab.Data()
	if err != nil {
		return nil, err
	}
	str, err := f.Sections[symtab.Link].Data()
	if err != nil {
		return nil, err
	}
	n := len(b) / 24
	out := make([]elf.Symbol, n)
	for i := 0; i < n; i++ {
		p := b[i*24:]
		nameOff := binary.LittleEndian.Uint32(p[0:])
		info := p[4]
		shndx := elf.SectionIndex(binary.LittleEndian.Uint16(p[6:]))
		val := binary.LittleEndian.Uint64(p[8:])
		sz := binary.LittleEndian.Uint64(p[16:])
		name := ""
		if int(nameOff) < len(str) {
			end := int(nameOff)
			for end < len(str) && str[end] != 0 {
				end++
			}
			name = string(str[nameOff:end])
		}
		out[i] = elf.Symbol{Name: name, Info: info, Section: shndx, Value: val, Size: sz}
	}
	return out, nil
}
