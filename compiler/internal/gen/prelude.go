package gen

const prelude = `#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <stdbool.h>
#include <string.h>
#include <time.h>
#include <math.h>
#include <pthread.h>

typedef struct { const char *ptr; int64_t len; } FtlStr;
typedef struct { int64_t *ptr; int64_t len; } FtlSlice_int;
typedef struct { int32_t *ptr; int64_t len; } FtlSlice_i32;
typedef struct { bool *ptr; int64_t len; } FtlSlice_bool;
typedef struct { FtlStr *ptr; int64_t len; } FtlSlice_str;
typedef int32_t FtlV4 __attribute__((vector_size(16)));
typedef struct { void *fn; void *env; } FtlClo;

static FtlSlice_str ftl_argv_slice;

static void ftl_oob(void) {
    fprintf(stderr, "ftl: index out of bounds\n");
    abort();
}

static inline int64_t ftl_check(int64_t len, int64_t i) {
    if ((uint64_t)i >= (uint64_t)len) ftl_oob();
    return i;
}

static int64_t ftl_len(int64_t n) {
    if (n < 0) {
        fprintf(stderr, "ftl: negative length\n");
        abort();
    }
    return n;
}

static void *ftl_alloc(int64_t n, size_t sz) {
    int64_t c = n > 0 ? n : 1;
    void *p = calloc((size_t)c, sz);
    if (!p) {
        fprintf(stderr, "ftl: out of memory\n");
        abort();
    }
    return p;
}

static int64_t ftl_clock_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

static int64_t ftl_keep(int64_t x) {
    __asm__ __volatile__("" : "+r"(x));
    return x;
}

static void ftl_println_int(int64_t v) { printf("%lld\n", (long long)v); }
static void ftl_println_i32(int32_t v) { printf("%d\n", (int)v); }
static void ftl_println_u64(uint64_t v) { printf("%llu\n", (unsigned long long)v); }
static void ftl_println_f64(double v) { printf("%.17g\n", v); }
static void ftl_print_u64(uint64_t v) { printf("%llu", (unsigned long long)v); }
static void ftl_print_f64(double v) { printf("%.17g", v); }
static void ftl_println_bool(bool v) { puts(v ? "true" : "false"); }
static void ftl_println_str(FtlStr s) { fwrite(s.ptr, 1, (size_t)s.len, stdout); fputc('\n', stdout); }
static void ftl_print_int(int64_t v) { printf("%lld", (long long)v); }
static void ftl_print_i32(int32_t v) { printf("%d", (int)v); }
static void ftl_print_bool(bool v) { fputs(v ? "true" : "false", stdout); }
static void ftl_print_str(FtlStr s) { fwrite(s.ptr, 1, (size_t)s.len, stdout); }

static int64_t ftl_parse_int(FtlStr s) {
    char *tmp = (char *)malloc((size_t)s.len + 1);
    if (!tmp) abort();
    memcpy(tmp, s.ptr, (size_t)s.len);
    tmp[s.len] = 0;
    char *end = NULL;
    long long v = strtoll(tmp, &end, 10);
    free(tmp);
    return (int64_t)v;
}

static FtlStr ftl_read_file(FtlStr path) {
    char *tmp = (char *)malloc((size_t)path.len + 1);
    if (!tmp) abort();
    memcpy(tmp, path.ptr, (size_t)path.len);
    tmp[path.len] = 0;
    FILE *f = fopen(tmp, "rb");
    free(tmp);
    if (!f) {
        fprintf(stderr, "ftl: could not open file\n");
        abort();
    }
    if (fseek(f, 0, SEEK_END) != 0) abort();
    long sz = ftell(f);
    if (sz < 0) abort();
    rewind(f);
    char *buf = (char *)malloc((size_t)sz + 1);
    if (!buf) abort();
    size_t n = fread(buf, 1, (size_t)sz, f);
    buf[n] = 0;
    fclose(f);
    FtlStr s = { buf, (int64_t)n };
    return s;
}

static FtlSlice_str ftl_split_lines(FtlStr s) {
    int64_t count = 0;
    int64_t i = 0;
    while (i < s.len) {
        int64_t start = i;
        while (i < s.len && s.ptr[i] != '\n') i++;
        int64_t len = i - start;
        if (len > 0 && s.ptr[start + len - 1] == '\r') len--;
        if (len > 0) count++;
        if (i < s.len && s.ptr[i] == '\n') i++;
    }
    FtlStr *arr = (FtlStr *)ftl_alloc(count, sizeof(FtlStr));
    int64_t k = 0;
    i = 0;
    while (i < s.len) {
        int64_t start = i;
        while (i < s.len && s.ptr[i] != '\n') i++;
        int64_t len = i - start;
        if (len > 0 && s.ptr[start + len - 1] == '\r') len--;
        if (len > 0) {
            arr[k].ptr = s.ptr + start;
            arr[k].len = len;
            k++;
        }
        if (i < s.len && s.ptr[i] == '\n') i++;
    }
    FtlSlice_str out = { arr, count };
    return out;
}

static FtlSlice_str ftl_args(void) { return ftl_argv_slice; }

static void ftl_report(FtlSlice_int samples, int64_t n, int64_t checksum) {
    if (n <= 0) {
        fprintf(stderr, "ftl: no benchmark runs\n");
        abort();
    }
    double sum = 0.0;
    double min = (double)samples.ptr[0] / 1000000.0;
    double max = min;
    for (int64_t i = 0; i < n; i++) {
        double ms = (double)samples.ptr[i] / 1000000.0;
        sum += ms;
        if (ms < min) min = ms;
        if (ms > max) max = ms;
    }
    double mean = sum / (double)n;
    double ss = 0.0;
    for (int64_t i = 0; i < n; i++) {
        double d = (double)samples.ptr[i] / 1000000.0 - mean;
        ss += d * d;
    }
    double std = sqrt(ss / (double)n);
    printf("%.6f,%.6f,%.6f,%.6f,%lld,%lld\n", mean, std, min, max, (long long)n, (long long)checksum);
}

static uint64_t ftl_rotl(uint64_t x, uint64_t n, int bits) {
    n &= (uint64_t)(bits - 1);
    if (n == 0) return x;
    return (x << n) | (x >> ((unsigned)bits - (unsigned)n));
}
static uint64_t ftl_rotr(uint64_t x, uint64_t n, int bits) {
    n &= (uint64_t)(bits - 1);
    if (n == 0) return x;
    return (x >> n) | (x << ((unsigned)bits - (unsigned)n));
}
static int64_t ftl_sat_add(int64_t a, int64_t b, int64_t lo, int64_t hi) {
    if (b > 0 && a > hi - b) return hi;
    if (b < 0 && a < lo - b) return lo;
    return a + b;
}
static void ftl_fail(FtlStr s) {
    fwrite(s.ptr, 1, (size_t)s.len, stderr);
    fputc('\n', stderr);
    exit(1);
}
static char *ftl_cstr(FtlStr s);
static FtlStr ftl_env(FtlStr name) {
    char *tmp = ftl_cstr(name);
    char *v = getenv(tmp);
    free(tmp);
    if (!v) { FtlStr e = {"", 0}; return e; }
    FtlStr s = { v, (int64_t)strlen(v) };
    return s;
}
static char *ftl_cstr(FtlStr s) {
    char *p = (char *)malloc((size_t)s.len + 1);
    if (!p) abort();
    memcpy(p, s.ptr, (size_t)s.len);
    p[s.len] = 0;
    return p;
}
static FtlStr ftl_str_concat(FtlStr a, FtlStr b) {
    char *p = (char *)malloc((size_t)a.len + (size_t)b.len + 1);
    if (!p) abort();
    memcpy(p, a.ptr, (size_t)a.len);
    memcpy(p + a.len, b.ptr, (size_t)b.len);
    p[a.len + b.len] = 0;
    FtlStr s = { p, a.len + b.len };
    return s;
}
static int32_t ftl_lane4(FtlV4 v, int64_t i) {
    int32_t a[4];
    memcpy(a, &v, sizeof a);
    if ((uint64_t)i >= 4) ftl_oob();
    return a[i];
}

typedef struct FtlMapNode { FtlStr key; int64_t val; struct FtlMapNode *next; } FtlMapNode;
static void *ftl_map_new(void) { return calloc(1, sizeof(FtlMapNode)); }
static int ftl_keyeq(FtlStr a, FtlStr b) {
    return a.len == b.len && memcmp(a.ptr, b.ptr, (size_t)a.len) == 0;
}
static void ftl_map_set(void *m, FtlStr key, int64_t val) {
    FtlMapNode *h = (FtlMapNode *)m;
    for (FtlMapNode *n = h->next; n; n = n->next) {
        if (ftl_keyeq(n->key, key)) { n->val = val; return; }
    }
    FtlMapNode *n = (FtlMapNode *)calloc(1, sizeof *n);
    n->key = key; n->val = val; n->next = h->next; h->next = n;
}
static int64_t ftl_map_get(void *m, FtlStr key) {
    for (FtlMapNode *n = ((FtlMapNode *)m)->next; n; n = n->next)
        if (ftl_keyeq(n->key, key)) return n->val;
    return 0;
}
static bool ftl_map_has(void *m, FtlStr key) {
    for (FtlMapNode *n = ((FtlMapNode *)m)->next; n; n = n->next)
        if (ftl_keyeq(n->key, key)) return true;
    return false;
}

static void *ftl_tramp(void *p) { ((void (*)(void))p)(); return 0; }
static int64_t ftl_thread_spawn(void (*fn)(void)) {
    pthread_t *t = (pthread_t *)malloc(sizeof *t);
    if (pthread_create(t, 0, ftl_tramp, (void *)fn) != 0) abort();
    return (int64_t)(uintptr_t)t;
}
static void ftl_thread_join(int64_t id) {
    pthread_t *t = (pthread_t *)(uintptr_t)id;
    pthread_join(*t, 0);
    free(t);
}

typedef struct { pthread_mutex_t mu; pthread_cond_t cv; int64_t *q; int64_t n, cap; } FtlChan;
static int64_t ftl_chan_new(void) {
    FtlChan *c = (FtlChan *)calloc(1, sizeof *c);
    pthread_mutex_init(&c->mu, 0);
    pthread_cond_init(&c->cv, 0);
    c->cap = 64;
    c->q = (int64_t *)calloc((size_t)c->cap, sizeof(int64_t));
    return (int64_t)(uintptr_t)c;
}
static void ftl_chan_send(int64_t id, int64_t v) {
    FtlChan *c = (FtlChan *)(uintptr_t)id;
    pthread_mutex_lock(&c->mu);
    if (c->n == c->cap) {
        c->cap *= 2;
        c->q = (int64_t *)realloc(c->q, (size_t)c->cap * sizeof(int64_t));
    }
    c->q[c->n++] = v;
    pthread_cond_signal(&c->cv);
    pthread_mutex_unlock(&c->mu);
}
static int64_t ftl_chan_recv(int64_t id) {
    FtlChan *c = (FtlChan *)(uintptr_t)id;
    pthread_mutex_lock(&c->mu);
    while (c->n == 0) pthread_cond_wait(&c->cv, &c->mu);
    int64_t v = c->q[0];
    memmove(c->q, c->q + 1, (size_t)(c->n - 1) * sizeof(int64_t));
    c->n--;
    pthread_mutex_unlock(&c->mu);
    return v;
}
`
