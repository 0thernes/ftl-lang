package gen

const prelude = `#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include <stdbool.h>
#include <string.h>
#include <time.h>
#include <math.h>

typedef struct { const char *ptr; int64_t len; } FtlStr;
typedef struct { int64_t *ptr; int64_t len; } FtlSlice_int;
typedef struct { int32_t *ptr; int64_t len; } FtlSlice_i32;
typedef struct { bool *ptr; int64_t len; } FtlSlice_bool;
typedef struct { FtlStr *ptr; int64_t len; } FtlSlice_str;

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
`
