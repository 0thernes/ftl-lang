// Package alife is the Tier-1 numeric bottom of the v3 clean-slate framework.
// It is the layer under libm and under any JIT: a keyed Philox stream, a
// compensated FP64 ledger, a fixed SoA arena, and an integer multirate clock.
// CPU microcode is vendor-signed and is not a target. Rowhammer and ROP are not implemented.
package alife

import "fmt"

// Domain separates world noise from creature-internal noise (ERR-05 / M002).
const (
	DomainWorldExog = 1
	DomainEntityInt = 2
)

// Key is the Philox address. Draws are a pure function of this tuple, so
// deleting a unit in one organ cannot renumber another organ's stream.
type Key struct {
	Ver     uint32
	Seed    uint32
	Domain  uint32
	Entity  uint32
	Organ   uint32
	Tick    uint32
	Purpose uint32
	Idx     uint32
}

// Draw is one Philox4x32-10 output word (the first of the block).
// Packing is version 1, the same address as fsa_philox_u32: key is
// (seed, ver ^ domain*0x9E3779B9 ^ purpose*0x85EBCA6B) and the counter is
// (entity, organ, tick, idx). Ver 0 means version 1, which is what the
// substrate hardcodes.
func Draw(k Key) uint32 {
	ver := k.Ver
	if ver == 0 {
		ver = 1
	}
	key1 := ver ^ (k.Domain * 0x9E3779B9) ^ (k.Purpose * 0x85EBCA6B)
	ctr := [4]uint32{k.Entity, k.Organ, k.Tick, k.Idx}
	out := philox4x32_10(k.Seed, key1, ctr)
	return out[0]
}

const (
	philoxM0 = 0xD2511F53
	philoxM1 = 0xCD9E8D57
	philoxW0 = 0x9E3779B9
	philoxW1 = 0xBB67AE85
)

func mulhilo(a, b uint32) (hi, lo uint32) {
	p := uint64(a) * uint64(b)
	return uint32(p >> 32), uint32(p)
}

func philoxRound(r [4]uint32, k0, k1 uint32) [4]uint32 {
	hi0, lo0 := mulhilo(philoxM0, r[0])
	hi1, lo1 := mulhilo(philoxM1, r[2])
	return [4]uint32{hi1 ^ r[1] ^ k0, lo1, hi0 ^ r[3] ^ k1, lo0}
}

func philox4x32_10(k0, k1 uint32, ctr [4]uint32) [4]uint32 {
	r := ctr
	for i := 0; i < 10; i++ {
		r = philoxRound(r, k0, k1)
		k0 += philoxW0
		k1 += philoxW1
	}
	return r
}

// Pools is the 11-slot enthalpy ledger. Heat and numerical damping only grow.
type Pools struct {
	Patch, Gut, Blood, Stores, ATP, Tissue float64
	Kinetic, Elastic, Detritus             float64
	HeatPhys, DissNum                      float64
	Export, SolarIn, ImportIn              float64
	cSum, cIn                              float64 // Kahan-Neumaier compensation
}

// Sum is the compensated total of the 11 standing pools.
func (p *Pools) Sum() float64 {
	s := [11]float64{
		p.Patch, p.Gut, p.Blood, p.Stores, p.ATP, p.Tissue,
		p.Kinetic, p.Elastic, p.Detritus, p.HeatPhys, p.DissNum,
	}
	sum := 0.0
	c := 0.0
	for _, x := range s {
		sum, c = neumaier(sum, c, x)
	}
	return sum + c
}

func neumaier(sum, c, x float64) (float64, float64) {
	t := sum + x
	if abs(sum) >= abs(x) {
		c += (sum - t) + x
	} else {
		c += (x - t) + sum
	}
	return t, c
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// Residual is |stock + export - (E0 + solar + import)| / (E0 + solar).
// E0 is the caller's initial stock. The gate in the spec is < 1e-12.
func (p *Pools) Residual(e0 float64) float64 {
	stock := p.Sum()
	left := stock + p.Export
	right := e0 + p.SolarIn + p.ImportIn
	den := e0 + p.SolarIn
	if den == 0 {
		den = 1
	}
	d := left - right
	if d < 0 {
		d = -d
	}
	return d / den
}

// Transfer moves enthalpy from one pool to another. It does not touch the sinks.
func (p *Pools) Transfer(src, dst *float64, x float64) error {
	if x < 0 {
		return fmt.Errorf("transfer amount must be >= 0")
	}
	if *src < x {
		return fmt.Errorf("pool underflow")
	}
	*src -= x
	*dst += x
	return nil
}

// Dissipate books irreversible numerical damping. A negative step below -1e-15 faults.
func (p *Pools) Dissipate(de float64) error {
	if de < -1e-15 {
		return fmt.Errorf("second law: numerical damping decreased by %g", de)
	}
	p.DissNum += de
	return nil
}

// Heat books physical heat. Heat does not convert back to ATP.
func (p *Pools) Heat(de float64) error {
	if de < 0 {
		return fmt.Errorf("second law: heat decreased")
	}
	p.HeatPhys += de
	if p.ATP < 0 {
		return fmt.Errorf("negative ATP")
	}
	return nil
}

// Clock is the integer base tick. Gear periods are 0.5 ms, 5 ms, 50 ms, 1 s, 60 s.
type Clock struct{ Tick uint64 }

var gearEvery = [5]uint64{1, 10, 100, 2000, 120000}

// Due reports which gears fire on this tick. Gear 0 is every base step.
func (c Clock) Due(gear int) bool {
	if gear < 0 || gear >= len(gearEvery) {
		return false
	}
	return c.Tick%gearEvery[gear] == 0
}

// Arena is a fixed struct-of-arrays buffer. Tick must not allocate.
type Arena struct {
	Units  []float64
	allocs int
}

// NewArena allocates once. Later Tick calls must leave Allocs unchanged.
func NewArena(n int) *Arena {
	return &Arena{Units: make([]float64, n)}
}

// Allocs is the number of heap allocations counted after the warmup mark.
func (a *Arena) Allocs() int { return a.allocs }

// MarkWarmup zeros the allocation counter. The spec's 10,000 ticks are after warmup.
func (a *Arena) MarkWarmup() { a.allocs = 0 }

// Tick touches the arena in place.
func (a *Arena) Tick(i int, v float64) {
	a.Units[i%len(a.Units)] = v
}

// NoteAlloc records an allocation that a tick is not allowed to perform.
func (a *Arena) NoteAlloc() { a.allocs++ }

// Qubits checks the coherent-register cap. Q=10 is 2*(2^Q) float64 values, 16 KiB.
func Qubits(q int) (float64s int, bytes int, err error) {
	if q < 0 || q > 10 {
		return 0, 0, fmt.Errorf("Q must be an integer in 0..10, got %d", q)
	}
	n := 2 * (1 << q)
	return n, n * 8, nil
}
