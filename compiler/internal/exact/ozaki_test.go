package exact

import "testing"

func TestDotMatchesOracle(t *testing.T) {
	a := []int64{3, -5, 8, 1, -2, 9}
	b := []int64{4, 7, -1, 6, 3, -8}
	got := Dot(a, b)
	want := Direct(a, b)
	if got.Cmp(want) != 0 {
		t.Fatalf("crt %s direct %s", got, want)
	}
}

func TestModuliCoprime(t *testing.T) {
	for i := range Moduli {
		for j := i + 1; j < len(Moduli); j++ {
			if gcd(Moduli[i], Moduli[j]) != 1 {
				t.Fatalf("%d and %d share a factor", Moduli[i], Moduli[j])
			}
		}
	}
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}
