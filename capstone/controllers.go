package main

// ---- Settings (same as Table 6 in our Phase 1 report) ----
const (
	Qmax   = 20.0  // queue length where Qi becomes 1
	Wmax   = 120.0 // waiting time where Wi becomes 1
	Gmin   = 10    // minimum green time
	Gmax   = 60    // maximum green time
	Yellow = 3     // yellow time
	Rmax   = 90    // if a phase was red this long, it must get green
	Gfixed = 35    // green time of fixed controller
)

// Phases: 0 = North-South, 1 = East-West
// Roads:  0 = North, 1 = South, 2 = East, 3 = West

// Controller is an interface, both controllers have a Decide method
type Controller interface {
	Decide(s *Sim) (phase int, green int)
	Name() string
}

// ---------- Fixed time controller ----------
type FixedController struct{}

func (f FixedController) Name() string { return "fixed" }

func (f FixedController) Decide(s *Sim) (int, int) {
	// just switch to the other phase every time with the same green
	return 1 - s.Phase, Gfixed
}

// ---------- Adaptive controller ----------
type AdaptiveController struct{}

func (a AdaptiveController) Name() string { return "adaptive" }

func (a AdaptiveController) Decide(s *Sim) (int, int) {
	var p [4]float64

	for i := 0; i < 4; i++ {
		// normalise queue and waiting time between 0 and 1
		q := float64(len(s.Roads[i])) / Qmax
		if q > 1 {
			q = 1
		}
		w := 0.0
		if len(s.Roads[i]) > 0 {
			w = float64(s.Tick-s.Roads[i][0]) / Wmax // oldest vehicle
		}
		if w > 1 {
			w = 1
		}
		// priority score formula Pi = 0.7*Qi + 0.3*Wi
		p[i] = 0.7*q + 0.3*w
	}

	pNS := p[0] + p[1]
	pEW := p[2] + p[3]

	selected := 0
	pSel := pNS
	if pEW > pNS {
		selected = 1
		pSel = pEW
	}

	// fairness: if a phase was red for too long, give it green
	if s.RedFor(0) >= Rmax && s.RedFor(0) >= s.RedFor(1) {
		selected = 0
		pSel = pNS
	} else if s.RedFor(1) >= Rmax {
		selected = 1
		pSel = pEW
	}

	share := 0.5
	if pNS+pEW > 0 {
		share = pSel / (pNS + pEW)
	}

	g := Gmin + int(float64(Gmax-Gmin)*share)
	if g < Gmin {
		g = Gmin
	}
	if g > Gmax {
		g = Gmax
	}
	return selected, g
}
