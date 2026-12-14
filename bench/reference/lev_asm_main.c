/* Times the hand-written assembly row kernel. Same pairs, same checksum. */
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

void lev_row(int *prev, int *curr, const char *s, int m, int ch, int row);

static int dist(const char *s1, const char *s2) {
	int mt = (int)strlen(s1), nt = (int)strlen(s2);
	const char *a = mt <= nt ? s1 : s2;
	const char *b = mt <= nt ? s2 : s1;
	int m = mt <= nt ? mt : nt;
	int n = mt <= nt ? nt : mt;
	int rowa[m + 1];
	int rowb[m + 1];
	int *prev = rowa, *curr = rowb;
	for (int i = 0; i <= m; i++) prev[i] = i;
	for (int i = 1; i <= n; i++) {
		lev_row(prev, curr, a, m, (unsigned char)b[i - 1], i);
		int *t = prev; prev = curr; curr = t;
	}
	return prev[m];
}

static long distances(char **w, int n) {
	long sum = 0;
	for (int i = 0; i < n; i++)
		for (int j = i + 1; j < n; j++)
			sum += dist(w[i], w[j]);
	return sum;
}

static long long now_ns(void) {
	struct timespec ts;
	clock_gettime(CLOCK_MONOTONIC, &ts);
	return (long long)ts.tv_sec * 1000000000LL + ts.tv_nsec;
}

int main(int argc, char **argv) {
	int run_ms = atoi(argv[1]), warmup = atoi(argv[2]);
	FILE *f = fopen(argv[3], "rb");
	fseek(f, 0, SEEK_END);
	long sz = ftell(f);
	rewind(f);
	char *buf = malloc((size_t)sz + 1);
	size_t nread = fread(buf, 1, (size_t)sz, f);
	buf[nread] = 0;
	fclose(f);
	char **words = malloc(4096 * sizeof(char *));
	int nw = 0;
	char *save = NULL;
	for (char *w = strtok_r(buf, "\n", &save); w; w = strtok_r(NULL, "\n", &save)) {
		size_t L = strlen(w);
		if (L && w[L - 1] == '\r') w[--L] = 0;
		if (L) words[nw++] = w;
	}
	long long budget = (long long)warmup * 1000000LL, total = 0;
	while (total < budget) {
		long long t0 = now_ns();
		long s = distances(words, nw);
		total += now_ns() - t0;
		if (s == -1) printf("0");
	}
	budget = (long long)run_ms * 1000000LL;
	total = 0;
	int runs = 0;
	long long samples[4096];
	long last = 0;
	while (total < budget && runs < 4096) {
		long long t0 = now_ns();
		last = distances(words, nw);
		long long dt = now_ns() - t0;
		total += dt;
		samples[runs++] = dt;
	}
	double sum = 0, min = samples[0] / 1e6, max = min;
	for (int i = 0; i < runs; i++) {
		double ms = samples[i] / 1e6;
		sum += ms;
		if (ms < min) min = ms;
		if (ms > max) max = ms;
	}
	double mean = sum / runs, ss = 0;
	for (int i = 0; i < runs; i++) {
		double d = samples[i] / 1e6 - mean;
		ss += d * d;
	}
	printf("%.6f,%.6f,%.6f,%.6f,%d,%ld\n", mean, sqrt(ss / runs), min, max, runs, last);
	return 0;
}
