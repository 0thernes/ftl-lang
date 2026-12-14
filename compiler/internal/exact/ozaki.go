// Package exact reconstructs an integer dot product from residues.
// The shape follows Ozaki scheme II (multi-modulus exact GEMM): reduce,
// accumulate modulo several coprime integers, then invert with the Chinese
// Remainder Theorem. Design after tsotchke/eshkol ozaki_scheme.c at aae4153.
// No code is copied. The modulus pool here is our own.
package exact

import "math/big"

// Moduli are pairwise coprime. Their product is the range of an exact result.
var Moduli = []int64{251, 241, 239, 233, 229, 227, 223, 211}

// Dot returns the exact sum of a[i]*b[i]. The mathematical result must lie in
// (-P/2, P/2) where P is the product of Moduli, or the reconstruction is wrong.
func Dot(a, b []int64) *big.Int {
	if len(a) != len(b) {
		panic("exact.Dot: length mismatch")
	}
	res := make([]*big.Int, len(Moduli))
	mods := make([]*big.Int, len(Moduli))
	for i, m := range Moduli {
		mods[i] = big.NewInt(m)
		acc := big.NewInt(0)
		mm := big.NewInt(m)
		for k := range a {
			ak := big.NewInt(a[k])
			bk := big.NewInt(b[k])
			ak.Mod(ak, mm)
			bk.Mod(bk, mm)
			term := new(big.Int).Mul(ak, bk)
			term.Mod(term, mm)
			acc.Add(acc, term)
			acc.Mod(acc, mm)
		}
		res[i] = acc
	}
	return crt(res, mods)
}

func crt(res, mods []*big.Int) *big.Int {
	P := big.NewInt(1)
	for _, m := range mods {
		P.Mul(P, m)
	}
	x := big.NewInt(0)
	for i := range res {
		Pi := new(big.Int).Div(P, mods[i])
		inv := new(big.Int).ModInverse(Pi, mods[i])
		term := new(big.Int).Mul(res[i], Pi)
		term.Mul(term, inv)
		x.Add(x, term)
	}
	x.Mod(x, P)
	half := new(big.Int).Rsh(P, 1)
	if x.Cmp(half) > 0 {
		x.Sub(x, P)
	}
	return x
}

// Direct is the same dot in big integers, the test oracle.
func Direct(a, b []int64) *big.Int {
	s := big.NewInt(0)
	for i := range a {
		t := new(big.Int).Mul(big.NewInt(a[i]), big.NewInt(b[i]))
		s.Add(s, t)
	}
	return s
}
