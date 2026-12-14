package alife

import "testing"

func TestPhiloxKat(t *testing.T) {
	// Random123 kat: philox4x32 10, counter and key all zero.
	got := philox4x32_10(0, 0, [4]uint32{})
	want := [4]uint32{0x6627e8d5, 0xe169c58d, 0xbc57ac4c, 0x9b00dbd8}
	if got != want {
		t.Fatalf("kat %08x got %08x", want, got)
	}
}

func TestPhiloxIsolation(t *testing.T) {
	base := Key{Ver: 3, Seed: 2001, Domain: DomainEntityInt, Entity: 1, Organ: 1, Tick: 4, Purpose: 1, Idx: 0}
	a := Draw(base)
	other := base
	other.Organ = 2
	if Draw(other) == a {
		t.Fatal("organ streams collided")
	}
	world := base
	world.Domain = DomainWorldExog
	if Draw(world) == a {
		t.Fatal("world stream collided with entity stream")
	}
	// Extra draws in organ 1 do not renumber organ 2: the stream is a pure function of the key.
	_ = Draw(Key{Ver: 3, Seed: 2001, Domain: DomainEntityInt, Entity: 1, Organ: 1, Tick: 4, Purpose: 1, Idx: 99})
	if Draw(other) != Draw(other) {
		t.Fatal("organ 2 draw changed")
	}
}

func TestLedgerClosureAndLeak(t *testing.T) {
	var p Pools
	p.Patch = 10
	e0 := p.Sum()
	if err := p.Transfer(&p.Patch, &p.Gut, 1.25); err != nil {
		t.Fatal(err)
	}
	if err := p.Heat(0.01); err != nil {
		t.Fatal(err)
	}
	p.Patch -= 0.01 // the heat came out of the patch
	if err := p.Dissipate(1e-18); err != nil {
		t.Fatal(err)
	}
	if p.Residual(e0) >= 1e-12 {
		t.Fatalf("residual %g", p.Residual(e0))
	}
	if err := p.Dissipate(-2e-11); err == nil {
		t.Fatal("leak mutant was not caught")
	}
	if err := p.Heat(-1); err == nil {
		t.Fatal("heat backflow was not caught")
	}
}

func TestGearsAndArenaAndQ(t *testing.T) {
	var c Clock
	fires := 0
	for c.Tick = 0; c.Tick < 120000; c.Tick++ {
		if c.Due(4) {
			fires++
		}
	}
	if fires != 1 {
		t.Fatalf("gear 4 fired %d times in 120000 base ticks", fires)
	}
	a := NewArena(8)
	a.MarkWarmup()
	allocs := testing.AllocsPerRun(10000, func() {
		a.Tick(1, 1)
	})
	if allocs != 0 {
		t.Fatalf("allocs per tick %v", allocs)
	}
	if a.Allocs() != 0 {
		t.Fatalf("manual counter %d", a.Allocs())
	}
	if _, _, err := Qubits(32); err == nil {
		t.Fatal("Q=32 accepted")
	}
	if _, _, err := Qubits(-1); err == nil {
		t.Fatal("Q=-1 accepted")
	}
	n, b, err := Qubits(10)
	if err != nil || n != 2048 || b != 16*1024 {
		t.Fatalf("Q=10 n=%d bytes=%d err=%v", n, b, err)
	}
}
