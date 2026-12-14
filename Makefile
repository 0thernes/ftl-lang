# FTL v0. Needs Go 1.22+ and gcc. The benchmark also needs rustc and Zig.
FTL := bin/ftl

.PHONY: all ftl test bench clean

all: ftl

ftl:
	mkdir -p bin
	cd compiler && go build -o ../$(FTL) ./cmd/ftl

test: ftl
	cd compiler && go test ./...
	./tests/run.sh

bench: ftl
	./bench/run.sh

clean:
	rm -rf bin bench/out
