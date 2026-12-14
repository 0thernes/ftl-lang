package gen

// regionPrelude is a bump arena, a narrow-only capability store, and an
// atomic checkpoint. Design after tsotchke/eshkol (arenas, capability_policy,
// model_io_atomic) at aae4153. No Eshkol code is copied. Checkpoints fsync
// the file and, on POSIX, the parent directory. Eshkol's protocol skips fsync.
const regionPrelude = `
#include <errno.h>
#if defined(_WIN32)
#include <io.h>
#else
#include <unistd.h>
#include <fcntl.h>
#endif

typedef struct {
    uint8_t *base;
    int64_t cap;
    int64_t used;
    int bounded;
} FtlRegion;

static FtlRegion ftl_regions[32];
static int ftl_region_sp;

static void ftl_region_fail(const char *msg) {
    fprintf(stderr, "ftl: %s\n", msg);
    abort();
}

static void ftl_region_enter(int64_t budget) {
    if (ftl_region_sp >= 32) ftl_region_fail("region nest limit");
    if (budget < 0) ftl_region_fail("negative region budget");
    FtlRegion *r = &ftl_regions[ftl_region_sp++];
    r->bounded = budget > 0;
    r->cap = budget > 0 ? budget : (1 << 20);
    r->used = 0;
    r->base = (uint8_t *)malloc((size_t)r->cap);
    if (!r->base) ftl_region_fail("out of memory");
}

static void *ftl_region_alloc(int64_t n, size_t sz) {
    if (ftl_region_sp <= 0) ftl_region_fail("region alloc outside a region");
    if (n < 0) ftl_region_fail("negative length");
    if (sz == 0) sz = 1;
    if (n > 0 && (uint64_t)n > UINT64_MAX / (uint64_t)sz) ftl_region_fail("region size overflow");
    int64_t bytes = n * (int64_t)sz;
    FtlRegion *r = &ftl_regions[ftl_region_sp - 1];
    int64_t align = (r->used + 7) & ~(int64_t)7;
    if (align > r->cap || bytes > r->cap - align) {
        if (r->bounded) ftl_region_fail("region budget exceeded");
        int64_t ncap = r->cap > 0 ? r->cap * 2 : (1 << 20);
        while (ncap - align < bytes) {
            if (ncap > (INT64_MAX / 2)) ftl_region_fail("region size overflow");
            ncap *= 2;
        }
        uint8_t *nb = (uint8_t *)realloc(r->base, (size_t)ncap);
        if (!nb) ftl_region_fail("out of memory");
        r->base = nb;
        r->cap = ncap;
    }
    void *p = r->base + align;
    memset(p, 0, (size_t)bytes);
    r->used = align + bytes;
    return p;
}

static void ftl_region_leave(void) {
    if (ftl_region_sp <= 0) ftl_region_fail("region leave without enter");
    ftl_region_sp--;
    free(ftl_regions[ftl_region_sp].base);
    ftl_regions[ftl_region_sp].base = 0;
    ftl_regions[ftl_region_sp].used = 0;
    ftl_regions[ftl_region_sp].cap = 0;
}

static int64_t ftl_region_left(void) {
    if (ftl_region_sp <= 0) return -1;
    FtlRegion *r = &ftl_regions[ftl_region_sp - 1];
    if (r->used >= r->cap) return 0;
    return r->cap - r->used;
}

static int64_t ftl_region_fit(int64_t bytes) {
    if (bytes < 0) return 0;
    if (ftl_region_sp <= 0) return 1;
    return bytes <= ftl_region_left();
}

static int64_t ftl_cap_ceiling_v;
static int64_t ftl_cap_left_v;
static int ftl_cap_is_open;

static void ftl_cap_open(int64_t n) {
    if (n < 0) ftl_region_fail("capability denied: negative");
    if (!ftl_cap_is_open) {
        ftl_cap_ceiling_v = n;
        ftl_cap_left_v = n;
        ftl_cap_is_open = 1;
        return;
    }
    if (n > ftl_cap_ceiling_v) ftl_region_fail("capability denied: cannot widen");
    ftl_cap_ceiling_v = n;
    if (ftl_cap_left_v > n) ftl_cap_left_v = n;
}

static void ftl_cap_narrow(int64_t n) {
    if (!ftl_cap_is_open) ftl_region_fail("capability not open");
    if (n < 0 || n > ftl_cap_ceiling_v) ftl_region_fail("capability denied: cannot widen");
    ftl_cap_ceiling_v = n;
    if (ftl_cap_left_v > n) ftl_cap_left_v = n;
}

static void ftl_cap_spend(int64_t n) {
    if (!ftl_cap_is_open) ftl_region_fail("capability not open");
    if (n < 0 || ftl_cap_left_v < n) ftl_region_fail("capability denied: budget");
    ftl_cap_left_v -= n;
}

static int64_t ftl_cap_left(void) { return ftl_cap_is_open ? ftl_cap_left_v : -1; }
static int64_t ftl_cap_ceiling(void) { return ftl_cap_is_open ? ftl_cap_ceiling_v : -1; }

static int ftl_fsync_fd(int fd) {
#if defined(_WIN32)
    return _commit(fd);
#else
    return fsync(fd);
#endif
}

static void ftl_fsync_dir(const char *path) {
#if !defined(_WIN32)
    char dir[4096];
    const char *slash = strrchr(path, '/');
    if (!slash) {
        snprintf(dir, sizeof dir, ".");
    } else if (slash == path) {
        snprintf(dir, sizeof dir, "/");
    } else {
        size_t n = (size_t)(slash - path);
        if (n >= sizeof dir) n = sizeof dir - 1;
        memcpy(dir, path, n);
        dir[n] = 0;
    }
    int d = open(dir, O_RDONLY);
    if (d >= 0) {
        fsync(d);
        close(d);
    }
#else
    (void)path;
#endif
}

static char *ftl_cstr_dup(FtlStr s) {
    char *p = (char *)malloc((size_t)s.len + 1);
    if (!p) ftl_region_fail("out of memory");
    if (s.len) memcpy(p, s.ptr, (size_t)s.len);
    p[s.len] = 0;
    return p;
}

/* Temp file, fsync, rename, fsync the directory. FTL_CKPT_FAIL injects
   write, fsync, rename, or dirsync and leaves the destination untouched
   when the failure is before rename. */
static void ftl_checkpoint(FtlStr path, FtlStr data) {
    char *dest = ftl_cstr_dup(path);
    size_t dl = strlen(dest);
    char *tmp = (char *)malloc(dl + 5);
    if (!tmp) ftl_region_fail("out of memory");
    memcpy(tmp, dest, dl);
    memcpy(tmp + dl, ".tmp", 5);
    const char *fail = getenv("FTL_CKPT_FAIL");
    FILE *f = fopen(tmp, "wb");
    if (!f) ftl_region_fail("checkpoint open failed");
    if (fail && strcmp(fail, "write") == 0) {
        fclose(f);
        remove(tmp);
        ftl_region_fail("checkpoint write failed");
    }
    if (data.len && fwrite(data.ptr, 1, (size_t)data.len, f) != (size_t)data.len) {
        fclose(f);
        remove(tmp);
        ftl_region_fail("checkpoint write failed");
    }
    if (fflush(f) != 0) {
        fclose(f);
        remove(tmp);
        ftl_region_fail("checkpoint write failed");
    }
    int fd = fileno(f);
    if ((fail && strcmp(fail, "fsync") == 0) || ftl_fsync_fd(fd) != 0) {
        fclose(f);
        remove(tmp);
        ftl_region_fail("checkpoint fsync failed");
    }
    if (fclose(f) != 0) {
        remove(tmp);
        ftl_region_fail("checkpoint write failed");
    }
    if (fail && strcmp(fail, "rename") == 0) {
        remove(tmp);
        ftl_region_fail("checkpoint rename failed");
    }
    if (rename(tmp, dest) != 0) {
        remove(tmp);
        ftl_region_fail("checkpoint rename failed");
    }
    if (fail && strcmp(fail, "dirsync") == 0) {
        ftl_region_fail("checkpoint directory fsync failed");
    }
    ftl_fsync_dir(dest);
    free(tmp);
    free(dest);
}
`
