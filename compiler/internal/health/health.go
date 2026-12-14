// Package health is a reimplementation of the repetition-count and
// adaptive-proportion tests from NIST SP 800-90B section 4. The cutoffs
// match ftl-substrate fsa_health_rct_cutoff and fsa_health_apt_cutoff.
// No Tsotchke source is copied.
package health

import "math"

// RCTCutoff is ceil(1 + 30/H) for H in (0, 8]. Outside that range the
// conservative cutoff used by the substrate is 31.
func RCTCutoff(h float64) uint32 {
	if !(h > 0) || h > 8 {
		return 31
	}
	return uint32(math.Ceil(1 + 30/h))
}

// APTCutoff is the substrate's normal approximation: ceil(mean + 6.9 sd + 0.5)
// with p = 2^(-H) over a window. The published SP 800-90B binomial cutoff is
// the same shape; 6.9 is the constant this stack uses, not a lab certificate.
func APTCutoff(h float64, window uint32) uint32 {
	if !(h > 0) || h > 8 || window == 0 {
		return 354
	}
	p := math.Pow(2, -h)
	mean := float64(window) * p
	sd := math.Sqrt(float64(window) * p * (1 - p))
	return uint32(math.Ceil(mean + 6.9*sd + 0.5))
}

// Tester is one stream. Feed returns 0, -2 on a repetition failure, or -3
// on an adaptive-proportion failure. The window is 512 bytes.
type Tester struct {
	RCTCut, APTCut uint32
	rctLast        byte
	rctCount       uint32
	rctInit        bool
	aptFirst       byte
	aptCount       uint32
	aptPos         uint32
}

// NewTester uses H = 4 bits/byte, the substrate's startup assumption.
func NewTester() *Tester {
	return &Tester{RCTCut: RCTCutoff(4), APTCut: APTCutoff(4, 512)}
}

// Feed walks raw bytes. A failure resets the repetition counter the same
// way fsa_health_feed does, and returns immediately.
func (t *Tester) Feed(s []byte) int {
	if t.RCTCut == 0 {
		t.RCTCut = RCTCutoff(4)
		t.APTCut = APTCutoff(4, 512)
	}
	for _, b := range s {
		if !t.rctInit {
			t.rctLast = b
			t.rctCount = 1
			t.rctInit = true
		} else if b == t.rctLast {
			t.rctCount++
			if t.rctCount >= t.RCTCut {
				t.rctCount = 1
				return -2
			}
		} else {
			t.rctLast = b
			t.rctCount = 1
		}
		if t.aptPos == 0 {
			t.aptFirst = b
			t.aptCount = 1
			t.aptPos = 1
		} else {
			if b == t.aptFirst {
				t.aptCount++
			}
			t.aptPos++
			if t.aptPos >= 512 {
				if t.aptCount >= t.APTCut {
					return -3
				}
				t.aptPos = 0
				t.aptCount = 0
			}
		}
	}
	return 0
}
