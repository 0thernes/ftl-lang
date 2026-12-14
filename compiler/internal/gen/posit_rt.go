package gen

// positPrelude is Posit<16,1> arithmetic: decode to an exact dyadic, operate,
// re-encode round-to-nearest ties-to-even. Adapted from 0thernes/ftl-substrate
// src/posit16.c. Every non-NaR value fits in float64 exactly.
// PositC is the freestanding Posit<16,1> implementation, also linked into the native ELF.
func PositC() string { return positPrelude }

const positPrelude = `
/* Posit<16,1>. Every non-NaR value is a dyadic rational and fits in float64 exactly.
   Arithmetic rounds once, to nearest, ties to even (LSB of the posit clears). */

static int clz64(uint64_t x) {
    if (x == 0) return 64;
    int n = 0;
    if ((x >> 32) == 0) { n += 32; x <<= 32; }
    if ((x >> 48) == 0) { n += 16; x <<= 16; }
    if ((x >> 56) == 0) { n += 8; x <<= 8; }
    if ((x >> 60) == 0) { n += 4; x <<= 4; }
    if ((x >> 62) == 0) { n += 2; x <<= 2; }
    if ((x >> 63) == 0) n += 1;
    return n;
}

int ftl_posit16_is_nar(uint16_t p) { return p == 0x8000u; }

int ftl_posit16_decode(uint16_t bits, int64_t *mag, int *exp2) {
    if (bits == 0) { *mag = 0; *exp2 = 0; return 0; }
    if (bits == 0x8000u) return -1;
    int sign = (bits >> 15) & 1;
    uint16_t p = sign ? (uint16_t)(0u - bits) : bits;
    int idx = 14;
    int rbit = (p >> 14) & 1;
    int run = 0;
    while (idx >= 0 && ((p >> idx) & 1) == rbit) {
        run++;
        idx--;
    }
    if (idx >= 0) idx--;
    int k = rbit ? (run - 1) : -run;
    int exb = 0;
    if (idx >= 0) {
        exb = (p >> idx) & 1;
        idx--;
    }
    int frac_bits = idx + 1;
    if (frac_bits < 0) frac_bits = 0;
    uint32_t frac = frac_bits ? (p & ((1u << frac_bits) - 1u)) : 0u;
    uint32_t sig = (1u << frac_bits) + frac;
    *mag = sign ? -(int64_t)sig : (int64_t)sig;
    *exp2 = 2 * k + exb - frac_bits;
    return 0;
}

double ftl_posit16_to_f64(uint16_t p) {
    int64_t mag;
    int e;
    if (ftl_posit16_decode(p, &mag, &e) != 0) return 0.0 / 0.0;
    return (double)mag * (e >= 0 ? (double)(1ull << e) : 1.0 / (double)(1ull << (-e)));
}

/* Encode a non-negative magnitude whose bit 0 has weight 2^exp_lo.
   hi:lo is a 128-bit integer. Sticky below bit 0 is passed in sticky0. */
static uint16_t encode_u128(int sign, uint64_t hi, uint64_t lo, int exp_lo, int sticky0) {
    if (hi == 0 && lo == 0) return 0;
    int msb;
    uint64_t aligned;
    int sticky = sticky0;
    if (hi) {
        int c = clz64(hi);
        msb = 127 - c;
        if (c == 0) {
            aligned = hi;
            if (lo) sticky = 1;
        } else {
            aligned = (hi << c) | (lo >> (64 - c));
            if ((lo << c) != 0) sticky = 1;
        }
    } else {
        int c = clz64(lo);
        msb = 63 - c;
        aligned = lo << c;
    }
    if (sticky) aligned |= 1ull;
    int e = exp_lo + msb;
    int k, exb;
    if (e >= 0) {
        k = e / 2;
        exb = e - 2 * k;
    } else {
        k = -((-e + 1) / 2);
        exb = e - 2 * k;
    }
    if (k > 14) return sign ? (uint16_t)0x8001u : (uint16_t)0x7FFFu;
    if (k < -14) {
        /* Closer to 0 than to minpos (2^-28) rounds to 0; above the midpoint, to minpos.
           The midpoint 2^-29 with a clear fraction ties to 0 (even). */
        if (e < -29 || (e == -29 && aligned == (1ull << 63))) return 0;
        return sign ? (uint16_t)0xFFFFu : (uint16_t)0x0001u;
    }
    int cursor = 14;
    uint32_t payload = 0;
    if (k >= 0) {
        int ones = k + 1;
        if (ones >= 15) {
            payload = 0x7FFFu;
            goto finish;
        }
        for (int i = 0; i < ones; i++) {
            payload |= 1u << cursor;
            cursor--;
        }
        cursor--;
    } else {
        int zeros = -k;
        cursor -= zeros;
        if (cursor >= 0) {
            payload |= 1u << cursor;
            cursor--;
        }
    }
    if (cursor >= 0) {
        if (exb) payload |= 1u << cursor;
        cursor--;
    }
    int room = cursor + 1;
    uint64_t frac = aligned << 1;
    if (room > 0) {
        uint64_t top = frac >> (64 - room);
        payload |= (uint32_t)top;
        frac <<= room;
    }
    int guard = (int)(frac >> 63);
    int st = (frac << 1) != 0;
    int lsb = payload & 1u;
    if (guard && (st || lsb)) {
        payload += 1u;
        if (payload >= 0x8000u) payload = 0x7FFFu;
    }
finish:;
    uint16_t bits = (uint16_t)(payload & 0x7FFFu);
    if (sign) bits = (uint16_t)(0u - bits);
    return bits;
}

uint16_t ftl_posit16_from_dyadic(int64_t mag, int exp2) {
    if (mag == 0) return 0;
    int sign = mag < 0;
    uint64_t u = sign ? (uint64_t)(-mag) : (uint64_t)mag;
    return encode_u128(sign, 0, u, exp2, 0);
}

uint16_t ftl_posit16_from_i32(int32_t v) { return ftl_posit16_from_dyadic(v, 0); }

int32_t ftl_posit16_to_i32(uint16_t p, int *nar) {
    int64_t mag;
    int e;
    if (ftl_posit16_decode(p, &mag, &e) != 0) {
        if (nar) *nar = 1;
        return 0;
    }
    if (nar) *nar = 0;
    if (mag == 0) return 0;
    if (e >= 0) {
        if (e >= 31) return mag < 0 ? (int32_t)0x80000000 : 0x7FFFFFFF;
        int64_t v = mag << e;
        if (v > 0x7FFFFFFFLL) return 0x7FFFFFFF;
        if (v < (int64_t)(int32_t)0x80000000) return (int32_t)0x80000000;
        return (int32_t)v;
    }
    if (-e >= 63) return 0;
    return (int32_t)(mag >> (-e));
}

static void u128_shl(uint64_t *hi, uint64_t *lo, int sh) {
    if (sh <= 0) return;
    if (sh >= 128) { *hi = 0; *lo = 0; return; }
    if (sh >= 64) {
        *hi = *lo << (sh - 64);
        *lo = 0;
        return;
    }
    *hi = (*hi << sh) | (*lo >> (64 - sh));
    *lo <<= sh;
}

static int u128_is_zero(uint64_t hi, uint64_t lo) { return hi == 0 && lo == 0; }

static void add_mag(uint64_t *hi, uint64_t *lo, uint64_t ahi, uint64_t alo, int sub) {
    if (!sub) {
        uint64_t l = *lo + alo;
        uint64_t c = l < *lo;
        *lo = l;
        *hi = *hi + ahi + c;
    } else {
        uint64_t l = *lo - alo;
        uint64_t b = *lo < alo;
        *lo = l;
        *hi = *hi - ahi - b;
    }
}

static void dyad_align(int64_t mag, int exp, int target, uint64_t *hi, uint64_t *lo) {
    *hi = 0;
    *lo = 0;
    if (mag == 0) return;
    uint64_t u = mag < 0 ? (uint64_t)(-mag) : (uint64_t)mag;
    int sh = exp - target;
    if (sh >= 128) return;
    *lo = u;
    u128_shl(hi, lo, sh);
}

uint16_t ftl_posit16_add(uint16_t a, uint16_t b) {
    if (a == 0x8000u || b == 0x8000u) return 0x8000u;
    int64_t ma, mb;
    int ea, eb;
    ftl_posit16_decode(a, &ma, &ea);
    ftl_posit16_decode(b, &mb, &eb);
    if (ma == 0) return b;
    if (mb == 0) return a;
    int target = ea < eb ? ea : eb;
    /* Cap a ridiculous shift: posit exponents span < 80, so 120 is safe. */
    if (ea - target > 120 || eb - target > 120) {
        return (ea > eb) ? a : b;
    }
    uint64_t ha, la, hb, lb;
    dyad_align(ma, ea, target, &ha, &la);
    dyad_align(mb, eb, target, &hb, &lb);
    int sa = ma < 0, sb = mb < 0;
    uint64_t ho, lo;
    int sign;
    if (sa == sb) {
        ho = ha; lo = la;
        add_mag(&ho, &lo, hb, lb, 0);
        sign = sa;
    } else {
        /* compare magnitudes */
        int cmp = (ha > hb) || (ha == hb && la >= lb);
        /* cmp 1 means |a| >= |b| */
        int ageb = (ha > hb) || (ha == hb && la >= lb);
        (void)cmp;
        if (ageb) {
            ho = ha; lo = la;
            add_mag(&ho, &lo, hb, lb, 1);
            sign = sa;
        } else {
            ho = hb; lo = lb;
            add_mag(&ho, &lo, ha, la, 1);
            sign = sb;
        }
    }
    if (u128_is_zero(ho, lo)) return 0;
    return encode_u128(sign, ho, lo, target, 0);
}

uint16_t ftl_posit16_sub(uint16_t a, uint16_t b) {
    if (b == 0x8000u) return 0x8000u;
    if (b == 0) return a;
    uint16_t nb = (uint16_t)(0u - b);
    return ftl_posit16_add(a, nb);
}

uint16_t ftl_posit16_mul(uint16_t a, uint16_t b) {
    if (a == 0x8000u || b == 0x8000u) return 0x8000u;
    int64_t ma, mb;
    int ea, eb;
    if (ftl_posit16_decode(a, &ma, &ea) || ftl_posit16_decode(b, &mb, &eb)) return 0x8000u;
    if (ma == 0 || mb == 0) return 0;
    int sign = (ma < 0) ^ (mb < 0);
    uint64_t ua = ma < 0 ? (uint64_t)(-ma) : (uint64_t)ma;
    uint64_t ub = mb < 0 ? (uint64_t)(-mb) : (uint64_t)mb;
    /* 14-bit x 14-bit fits in 32, but keep a full 64. */
    uint64_t prod = ua * ub;
    return encode_u128(sign, 0, prod, ea + eb, 0);
}
`
