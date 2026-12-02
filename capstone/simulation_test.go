package main

import "testing"

// same seed should give same result
func TestSameSeedSameResult(t *testing.T) {
	a := RunFull(FixedController{}, 5, scenarios["balanced"], 1000)
	b := RunFull(FixedController{}, 5, scenarios["balanced"], 1000)
	if a.Throughput != b.Throughput || a.MaxWait != b.MaxWait {
		t.Error("results are different for same seed")
	}
}

// green time of adaptive controller must be between Gmin and Gmax
func TestGreenInRange(t *testing.T) {
	s := NewSim(AdaptiveController{}, 1, scenarios["heavy"])
	for i := 0; i < 3600; i++ {
		s.Step()
		if s.State == "green" && s.TimeLeft > Gmax {
			t.Error("green time more than Gmax")
		}
	}
	_, g := AdaptiveController{}.Decide(s)
	if g < Gmin || g > Gmax {
		t.Error("green time out of range:", g)
	}
}
