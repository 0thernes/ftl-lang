package gen

import (
	"fmt"

	"github.com/0thernes/ftl/internal/ast"
)

// lifePrelude is trit, Q16.16, genome, Philox, energy, entropy, and the
// substrate verb stub. Philox packing matches ftl-substrate fsa_philox_u32.
// The verb table is the stable ABI in include/ftl_substrate.h. The weak
// dispatch returns status 1 (absent) until ftl-substrate defines the symbol.
const lifePrelude = `
typedef struct { uint8_t *ptr; int64_t len; } FtlGenome;
typedef struct { int64_t status; int64_t result; } FtlSubResult;

static int8_t ftl_trit_clamp(int64_t x) {
    if (x > 1) return 1;
    if (x < -1) return -1;
    return (int8_t)x;
}
static int8_t ftl_trit_add(int8_t a, int8_t b) { return ftl_trit_clamp((int64_t)a + (int64_t)b); }
static int8_t ftl_trit_sub(int8_t a, int8_t b) { return ftl_trit_clamp((int64_t)a - (int64_t)b); }
static int8_t ftl_trit_mul(int8_t a, int8_t b) { return ftl_trit_clamp((int64_t)a * (int64_t)b); }
static int8_t ftl_trit_neg(int8_t a) { return ftl_trit_clamp(-(int64_t)a); }
static void ftl_println_trit(int8_t v) { printf("%d\n", (int)v); }
static void ftl_println_q16(int32_t q) { printf("%.6f\n", (double)q / 65536.0); }
static void ftl_println_posit(uint16_t p) { printf("%.17g\n", ftl_posit16_to_f64(p)); }
static void ftl_println_genome(FtlGenome g) { printf("genome(%lld)\n", (long long)g.len); }
static uint16_t ftl_posit16_neg(uint16_t p) {
    if (p == 0 || p == 0x8000u) return p;
    return (uint16_t)(0u - p);
}
static int ftl_posit16_cmp(uint16_t a, uint16_t b) {
    if (a == 0x8000u && b == 0x8000u) return 0;
    if (a == 0x8000u) return -1;
    if (b == 0x8000u) return 1;
    double x = ftl_posit16_to_f64(a), y = ftl_posit16_to_f64(b);
    if (x < y) return -1;
    if (x > y) return 1;
    return 0;
}
static uint16_t ftl_posit16_from_f64(double x) {
    if (x != x) return 0x8000u;
    if (x == 0.0) return 0;
    int sign = x < 0;
    if (sign) x = -x;
    int exp = 0;
    while (x >= 2.0 && exp < 60) { x *= 0.5; exp++; }
    while (x < 1.0 && exp > -60) { x *= 2.0; exp--; }
    uint64_t mag = (uint64_t)(x * (double)(1LL << 20) + 0.5);
    int64_t sm = sign ? -(int64_t)mag : (int64_t)mag;
    return ftl_posit16_from_dyadic(sm, exp - 20);
}
static int64_t ftl_posit16_as_i64(uint16_t p) {
    int nar = 0;
    return (int64_t)ftl_posit16_to_i32(p, &nar);
}
static uint16_t ftl_posit16_div(uint16_t a, uint16_t b) {
    if (a == 0x8000u || b == 0x8000u || b == 0) return 0x8000u;
    return ftl_posit16_from_f64(ftl_posit16_to_f64(a) / ftl_posit16_to_f64(b));
}

static int32_t ftl_q_sat(int64_t s) {
    if (s > 2147483647LL) return 2147483647;
    if (s < -2147483647LL - 1) return (int32_t)(-2147483647 - 1);
    return (int32_t)s;
}
static int32_t ftl_qadd(int32_t a, int32_t b) { return ftl_q_sat((int64_t)a + (int64_t)b); }
static int32_t ftl_qsub(int32_t a, int32_t b) { return ftl_q_sat((int64_t)a - (int64_t)b); }
static int32_t ftl_qmul(int32_t a, int32_t b) {
    int64_t p = (int64_t)a * (int64_t)b;
    if (p >= 0) p += 1LL << 15;
    else p -= 1LL << 15;
    return ftl_q_sat(p >> 16);
}
static int32_t ftl_qneg(int32_t a) { return ftl_q_sat(-(int64_t)a); }
static int32_t ftl_q16_from_i64(int64_t v) { return ftl_q_sat(v << 16); }
static int32_t ftl_q16_from_f64(double x) {
    if (x != x) return 0;
    return ftl_q_sat((int64_t)(x * 65536.0 + (x >= 0 ? 0.5 : -0.5)));
}
static int64_t ftl_q16_to_i64(int32_t q) { return (int64_t)q >> 16; }
static int32_t ftl_qdiv(int32_t a, int32_t b) {
    if (b == 0) return 0;
    return ftl_qmul(a, ftl_q16_from_f64(65536.0 / ((double)b / 65536.0)));
}

static uint32_t ftl_philox_round(uint32_t *c0, uint32_t *c1, uint32_t *c2, uint32_t *c3, uint32_t *k0, uint32_t *k1) {
    uint64_t p0 = (uint64_t)0xD2511F53u * *c0;
    uint64_t p1 = (uint64_t)0xCD9E8D57u * *c2;
    uint32_t hi0 = (uint32_t)(p0 >> 32), lo0 = (uint32_t)p0;
    uint32_t hi1 = (uint32_t)(p1 >> 32), lo1 = (uint32_t)p1;
    uint32_t n0 = hi1 ^ *c1 ^ *k0;
    uint32_t n1 = lo1;
    uint32_t n2 = hi0 ^ *c3 ^ *k1;
    uint32_t n3 = lo0;
    *c0 = n0; *c1 = n1; *c2 = n2; *c3 = n3;
    *k0 += 0x9E3779B9u;
    *k1 += 0xBB67AE85u;
    return n0;
}
static uint32_t ftl_philox_u32(uint32_t seed, uint32_t domain, uint32_t entity, uint32_t organ,
                               uint32_t tick, uint32_t purpose, uint32_t idx) {
    uint32_t k0 = seed;
    uint32_t k1 = 1u ^ (domain * 0x9E3779B9u) ^ (purpose * 0x85EBCA6Bu);
    uint32_t c0 = entity, c1 = organ, c2 = tick, c3 = idx;
    uint32_t out = 0;
    for (int r = 0; r < 10; r++) out = ftl_philox_round(&c0, &c1, &c2, &c3, &k0, &k1);
    (void)out;
    return c0;
}

static FtlGenome ftl_genome_from_str(FtlStr s) {
    FtlGenome g;
    g.len = s.len;
    int64_t nbytes = s.len > 0 ? (s.len + 7) / 8 : 1;
    g.ptr = (uint8_t *)calloc((size_t)nbytes, 1);
    if (!g.ptr) ftl_region_fail("out of memory");
    for (int64_t i = 0; i < s.len; i++) {
        char ch = s.ptr[i];
        if (ch != '0' && ch != '1') ftl_region_fail("genome bits must be 0 or 1");
        if (ch == '1') g.ptr[i / 8] |= (uint8_t)(1u << (i % 8));
    }
    return g;
}
static int64_t ftl_genome_bit(FtlGenome g, int64_t i) {
    if (i < 0 || i >= g.len || !g.ptr) return 0;
    return (g.ptr[i / 8] >> (i % 8)) & 1;
}
static FtlGenome ftl_mutate(FtlGenome g, int64_t i) {
    if (i < 0 || i >= g.len || !g.ptr) return g;
    g.ptr[i / 8] ^= (uint8_t)(1u << (i % 8));
    return g;
}
static int ftl_bit(FtlGenome g, int64_t i) {
    if (i < 0 || i >= g.len || !g.ptr) return 0;
    return (g.ptr[i / 8] >> (i % 8)) & 1;
}
static FtlGenome ftl_crossover(FtlGenome a, FtlGenome b, int64_t point) {
    int64_t n = a.len > b.len ? a.len : b.len;
    if (point < 0) point = 0;
    if (point > n) point = n;
    FtlGenome g;
    g.len = n;
    int64_t nbytes = n > 0 ? (n + 7) / 8 : 1;
    g.ptr = (uint8_t *)calloc((size_t)nbytes, 1);
    if (!g.ptr) ftl_region_fail("out of memory");
    for (int64_t i = 0; i < n; i++) {
        int bit = i < point ? ftl_bit(a, i) : ftl_bit(b, i);
        if (bit) g.ptr[i / 8] |= (uint8_t)(1u << (i % 8));
    }
    return g;
}

static int64_t ftl_energy_left = INT64_MAX;
static void ftl_energy_charge(int64_t n) {
    if (n < 0) ftl_region_fail("negative energy");
    if (ftl_energy_left < n) ftl_region_fail("energy exhausted");
    ftl_energy_left -= n;
}
static void ftl_energy_limit(int64_t n) {
    if (n < 0) ftl_region_fail("negative energy");
    if (ftl_cap_is_open && n > ftl_cap_ceiling_v) ftl_region_fail("capability denied: cannot widen");
    ftl_energy_left = n;
}
static int64_t ftl_energy_read(void) { return ftl_energy_left; }

static int64_t ftl_entropy(void) {
    uint32_t x = 0;
#if defined(_WIN32)
    HMODULE lib = LoadLibraryA("bcrypt.dll");
    if (!lib) ftl_region_fail("entropy source unavailable");
    typedef long (*gen_fn)(void *, unsigned char *, unsigned long, unsigned long);
    gen_fn gen = (gen_fn)GetProcAddress(lib, "BCryptGenRandom");
    if (!gen || gen(0, (unsigned char *)&x, 4, 0x00000002u) != 0) ftl_region_fail("entropy source unavailable");
    FreeLibrary(lib);
#else
    FILE *f = fopen("/dev/urandom", "rb");
    if (!f || fread(&x, 1, 4, f) != 4) ftl_region_fail("entropy source unavailable");
    if (f) fclose(f);
#endif
    FILE *j = fopen("ftl-entropy.journal", "ab");
    if (!j) ftl_region_fail("entropy journal unavailable");
    fprintf(j, "%08x\n", x);
    fclose(j);
    return (int64_t)x;
}

__attribute__((weak))
int64_t ftl_substrate_dispatch(int32_t verb, int32_t argc,
                               int64_t a0, int64_t a1, int64_t a2, int64_t a3,
                               int64_t *result) {
    (void)verb; (void)argc; (void)a0; (void)a1; (void)a2; (void)a3;
    if (result) *result = 0;
    return 1; /* absent */
}
static FtlSubResult ftl_substrate_call(int64_t verb, int64_t a0, int64_t a1, int64_t a2, int64_t a3) {
    FtlSubResult r;
    r.result = 0;
    r.status = ftl_substrate_dispatch((int32_t)verb, 4, a0, a1, a2, a3, &r.result);
	return r;
}
`

func (g *gen) typeName(e ast.Expr) string {
	tv, ok := g.info.Exprs[e]
	if !ok || tv.T == nil {
		return ""
	}
	return tv.T.String()
}

func (g *gen) lifeBinary(e *ast.Binary, l, r string) string {
	switch g.typeName(e.L) {
	case "trit":
		switch e.Op {
		case "+":
			return fmt.Sprintf("ftl_trit_add(%s, %s)", l, r)
		case "-":
			return fmt.Sprintf("ftl_trit_sub(%s, %s)", l, r)
		case "*":
			return fmt.Sprintf("ftl_trit_mul(%s, %s)", l, r)
		default:
			return fmt.Sprintf("((int)(%s) %s (int)(%s))", l, e.Op, r)
		}
	case "posit16":
		switch e.Op {
		case "+":
			return fmt.Sprintf("ftl_posit16_add(%s, %s)", l, r)
		case "-":
			return fmt.Sprintf("ftl_posit16_sub(%s, %s)", l, r)
		case "*":
			return fmt.Sprintf("ftl_posit16_mul(%s, %s)", l, r)
		case "/":
			return fmt.Sprintf("ftl_posit16_div(%s, %s)", l, r)
		default:
			return fmt.Sprintf("(ftl_posit16_cmp(%s, %s) %s 0)", l, r, e.Op)
		}
	case "q16":
		switch e.Op {
		case "+":
			return fmt.Sprintf("ftl_qadd(%s, %s)", l, r)
		case "-":
			return fmt.Sprintf("ftl_qsub(%s, %s)", l, r)
		case "*":
			return fmt.Sprintf("ftl_qmul(%s, %s)", l, r)
		case "/":
			return fmt.Sprintf("ftl_qdiv(%s, %s)", l, r)
		default:
			return fmt.Sprintf("(%s %s %s)", l, e.Op, r)
		}
	}
	return ""
}

func (g *gen) cast(e *ast.Cast) string {
	x := g.expr(e.X)
	to := g.typ(e).String()
	from := g.typeName(e.X)
	switch to {
	case "trit":
		return fmt.Sprintf("ftl_trit_clamp((int64_t)(%s))", x)
	case "posit16":
		if from == "f32" || from == "f64" || from == "untyped float" {
			return fmt.Sprintf("ftl_posit16_from_f64((double)(%s))", x)
		}
		return fmt.Sprintf("ftl_posit16_from_i32((int32_t)(%s))", x)
	case "q16":
		if from == "f32" || from == "f64" || from == "untyped float" {
			return fmt.Sprintf("ftl_q16_from_f64((double)(%s))", x)
		}
		return fmt.Sprintf("ftl_q16_from_i64((int64_t)(%s))", x)
	case "int", "i64":
		switch from {
		case "posit16":
			return fmt.Sprintf("ftl_posit16_as_i64(%s)", x)
		case "q16":
			return fmt.Sprintf("ftl_q16_to_i64(%s)", x)
		case "trit":
			return fmt.Sprintf("(int64_t)(%s)", x)
		}
	}
	return fmt.Sprintf("((%s)(%s))", g.ctype(g.typ(e)), x)
}
