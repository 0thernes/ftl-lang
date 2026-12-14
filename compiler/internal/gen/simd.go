package gen

// simdPrelude is a signed int8 dot. AVX2 and AVX-512 paths widen to int16
// and madd; they are selected at runtime. AVX-512 here is not AVX-512 VNNI:
// this GCC has no signed vpdpbssd for 512-bit, and a Core Ultra 9 275HX has
// no AVX-512 at all. Design is local. No Blood or Eshkol code.
const simdPrelude = `
#if defined(_WIN32)
#include <windows.h>
#else
#include <unistd.h>
#endif
typedef struct { int8_t *ptr; int64_t len; } FtlSlice_i8;

static int64_t ftl_dot_scalar(const int8_t *a, const int8_t *b, int64_t n) {
    int64_t s = 0;
    for (int64_t i = 0; i < n; i++) s += (int64_t)a[i] * (int64_t)b[i];
    return s;
}

#if defined(__x86_64__) || defined(_M_X64)
#include <immintrin.h>
__attribute__((target("avx2")))
static int64_t ftl_hsum256(__m256i p) {
    __m128i s = _mm_add_epi32(_mm256_castsi256_si128(p), _mm256_extracti128_si256(p, 1));
    s = _mm_hadd_epi32(s, s);
    s = _mm_hadd_epi32(s, s);
    return _mm_cvtsi128_si32(s);
}
__attribute__((target("avx2")))
static int64_t ftl_dot_avx2(const int8_t *a, const int8_t *b, int64_t n) {
    int64_t i = 0, sum = 0;
    for (; i + 32 <= n; i += 32) {
        __m256i va = _mm256_loadu_si256((const __m256i *)(a + i));
        __m256i vb = _mm256_loadu_si256((const __m256i *)(b + i));
        __m256i lo = _mm256_madd_epi16(_mm256_cvtepi8_epi16(_mm256_castsi256_si128(va)),
                                       _mm256_cvtepi8_epi16(_mm256_castsi256_si128(vb)));
        __m256i hi = _mm256_madd_epi16(_mm256_cvtepi8_epi16(_mm256_extracti128_si256(va, 1)),
                                       _mm256_cvtepi8_epi16(_mm256_extracti128_si256(vb, 1)));
        sum += ftl_hsum256(_mm256_add_epi32(lo, hi));
    }
    for (; i < n; i++) sum += (int64_t)a[i] * (int64_t)b[i];
    return sum;
}
__attribute__((target("avx512f,avx512bw")))
static int64_t ftl_dot_avx512(const int8_t *a, const int8_t *b, int64_t n) {
    int64_t i = 0, sum = 0;
    for (; i + 32 <= n; i += 32) {
        __m256i va = _mm256_loadu_si256((const __m256i *)(a + i));
        __m256i vb = _mm256_loadu_si256((const __m256i *)(b + i));
        __m512i p = _mm512_madd_epi16(_mm512_cvtepi8_epi16(va), _mm512_cvtepi8_epi16(vb));
        __m256i lo = _mm512_castsi512_si256(p);
        __m256i hi = _mm512_extracti64x4_epi64(p, 1);
        sum += ftl_hsum256(_mm256_add_epi32(lo, hi));
    }
    for (; i < n; i++) sum += (int64_t)a[i] * (int64_t)b[i];
    return sum;
}
/* AVX2 is the main path. AVX-512 is optional and is not selected here:
   a Core Ultra 9 275HX has AVX2 and no AVX-512. */
static int ftl_dot_isa(void) {
    __builtin_cpu_init();
    if (__builtin_cpu_supports("avx2")) return 2;
    return 1;
}
static int64_t ftl_dot_raw(const int8_t *a, const int8_t *b, int64_t n) {
    if (ftl_dot_isa() == 2) return ftl_dot_avx2(a, b, n);
    return ftl_dot_scalar(a, b, n);
}
/* AVX-VNNI vpdpbusd is unsigned*signed. Bias a by +128 and subtract 128*sum(b). */
__attribute__((target("avx2,avxvnni")))
static int64_t ftl_dot_vnni(const int8_t *a, const int8_t *b, int64_t n) {
    int64_t i = 0, s = 0, sumb = 0;
    __m256i acc = _mm256_setzero_si256();
    int pending = 0;
    for (; i + 32 <= n; i += 32) {
        uint8_t au[32];
        for (int k = 0; k < 32; k++) {
            au[k] = (uint8_t)((int)a[i + k] + 128);
            sumb += b[i + k];
        }
        __m256i va = _mm256_loadu_si256((const __m256i *)au);
        __m256i vb = _mm256_loadu_si256((const __m256i *)(b + i));
        acc = _mm256_dpbusd_avx_epi32(acc, va, vb);
        pending++;
        if (pending == 64) {
            int32_t tmp[8];
            _mm256_storeu_si256((__m256i *)tmp, acc);
            for (int k = 0; k < 8; k++) s += tmp[k];
            acc = _mm256_setzero_si256();
            pending = 0;
        }
    }
    if (pending) {
        int32_t tmp[8];
        _mm256_storeu_si256((__m256i *)tmp, acc);
        for (int k = 0; k < 8; k++) s += tmp[k];
    }
    for (; i < n; i++) {
        s += (int64_t)((int)a[i] + 128) * (int64_t)b[i];
        sumb += b[i];
    }
    return s - 128 * sumb;
}
/* Ozaki-style exact dot: residues modulo coprime integers, then CRT.
   Slower than AVX2. Used when the caller asks for isa 5. The result matches
   the scalar sum while it stays inside the modulus product. */
static int64_t ftl_dot_ozaki(const int8_t *a, const int8_t *b, int64_t n) {
    static const int64_t M[8] = {251, 241, 239, 233, 229, 227, 223, 211};
    int64_t res[8];
    for (int i = 0; i < 8; i++) {
        int64_t acc = 0, m = M[i];
        for (int64_t k = 0; k < n; k++) {
            int64_t ak = (int64_t)a[k] % m; if (ak < 0) ak += m;
            int64_t bk = (int64_t)b[k] % m; if (bk < 0) bk += m;
            acc = (acc + ak * bk) % m;
        }
        res[i] = acc;
    }
    __int128 P = 1;
    for (int i = 0; i < 8; i++) P *= M[i];
    __int128 x = 0;
    for (int i = 0; i < 8; i++) {
        __int128 Pi = P / M[i];
        __int128 inv = 0, base = Pi % M[i], acc = 1;
        int64_t e = M[i] - 2;
        while (e) {
            if (e & 1) acc = (acc * base) % M[i];
            base = (base * base) % M[i];
            e >>= 1;
        }
        inv = acc;
        x += (__int128)res[i] * Pi * inv;
    }
    x %= P;
    if (x > P / 2) x -= P;
    return (int64_t)x;
}
static int64_t ftl_dot_raw_isa(const int8_t *a, const int8_t *b, int64_t n, int isa) {
    __builtin_cpu_init();
    if (isa == 5) return ftl_dot_ozaki(a, b, n);
    if (isa == 4 && __builtin_cpu_supports("avxvnni")) return ftl_dot_vnni(a, b, n);
    if (isa == 3 && __builtin_cpu_supports("avx512f") && __builtin_cpu_supports("avx512bw")) {
        return ftl_dot_avx512(a, b, n);
    }
    return ftl_dot_raw(a, b, n);
}
#else
static int ftl_dot_isa(void) { return 1; }
static int64_t ftl_dot_raw(const int8_t *a, const int8_t *b, int64_t n) {
    return ftl_dot_scalar(a, b, n);
}
static int64_t ftl_dot_raw_isa(const int8_t *a, const int8_t *b, int64_t n, int isa) {
    (void)isa;
    return ftl_dot_scalar(a, b, n);
}
#endif

static int64_t ftl_dot_i8(FtlSlice_i8 a, FtlSlice_i8 b) {
    int64_t n = a.len < b.len ? a.len : b.len;
    if (n <= 0) return 0;
    return ftl_dot_raw(a.ptr, b.ptr, n);
}
static int64_t ftl_dot_i8_isa(FtlSlice_i8 a, FtlSlice_i8 b, int64_t isa) {
    int64_t n = a.len < b.len ? a.len : b.len;
    if (n <= 0) return 0;
    return ftl_dot_raw_isa(a.ptr, b.ptr, n, (int)isa);
}

typedef struct { const int8_t *a, *b; int64_t lo, hi, sum; } FtlDotJob;
static void *ftl_dot_worker(void *vp) {
    FtlDotJob *j = (FtlDotJob *)vp;
    j->sum = ftl_dot_raw(j->a + j->lo, j->b + j->lo, j->hi - j->lo);
    return 0;
}
static int64_t ftl_dot_i8_threads(FtlSlice_i8 a, FtlSlice_i8 b, int64_t threads) {
    int64_t n = a.len < b.len ? a.len : b.len;
    if (n <= 0) return 0;
    if (threads < 1) threads = 1;
    if (threads > 64) threads = 64;
    if (threads > n) threads = n;
    if (threads == 1) return ftl_dot_raw(a.ptr, b.ptr, n);
    FtlDotJob jobs[64];
    pthread_t th[64];
    int64_t chunk = n / threads;
    for (int64_t t = 0; t < threads; t++) {
        jobs[t].a = a.ptr;
        jobs[t].b = b.ptr;
        jobs[t].lo = t * chunk;
        jobs[t].hi = (t == threads - 1) ? n : (t + 1) * chunk;
        if (pthread_create(&th[t], 0, ftl_dot_worker, &jobs[t]) != 0) {
            fprintf(stderr, "ftl: thread create failed\n");
            abort();
        }
    }
    int64_t s = 0;
    for (int64_t t = 0; t < threads; t++) {
        pthread_join(th[t], 0);
        s += jobs[t].sum;
    }
    return s;
}

static int64_t ftl_cpu_count(void) {
#if defined(_WIN32)
    SYSTEM_INFO si;
    GetSystemInfo(&si);
    if (si.dwNumberOfProcessors < 1) return 1;
    return (int64_t)si.dwNumberOfProcessors;
#else
    long n = sysconf(_SC_NPROCESSORS_ONLN);
    if (n < 1) return 1;
    return (int64_t)n;
#endif
}
`
