package main

import (
	"math/rand"
	"time"
)

// Sim is the intersection simulation. One Step() = 1 second.
type Sim struct {
	Roads     [4][]int // each road is a queue, we store arrival tick of every vehicle
	Phase     int      // 0 = NS, 1 = EW
	State     string   // "green" or "yellow"
	TimeLeft  int
	Tick      int
	LastGreen [2]int // last tick when the phase was green

	Prob [4]float64    // arrival probability per second for every road
	rngs [4]*rand.Rand // every road has its own random generator (seeded)
	Ctrl Controller

	// numbers for results
	Departed   int
	TotalWait  int
	MaxWait    int
	QueueSum   float64
	DecisionNs int64
	Decisions  int
}

func NewSim(ctrl Controller, seed int64, prob [4]float64) *Sim {
	s := &Sim{Ctrl: ctrl, Prob: prob, Phase: 1, State: "yellow", TimeLeft: 0}
	for i := 0; i < 4; i++ {
		// same seed -> same cars every time
		s.rngs[i] = rand.New(rand.NewSource(seed*10 + int64(i)))
	}
	return s
}

// RedFor tells how many seconds a phase has not been green
func (s *Sim) RedFor(phase int) int {
	if s.State == "green" && s.Phase == phase {
		return 0
	}
	return s.Tick - s.LastGreen[phase]
}

func (s *Sim) Step() {
	// 1. new vehicles arrive
	for i := 0; i < 4; i++ {
		if s.rngs[i].Float64() < s.Prob[i] {
			s.Roads[i] = append(s.Roads[i], s.Tick)
		}
	}

	// 2. signal change
	if s.TimeLeft <= 0 {
		if s.State == "green" {
			s.State = "yellow"
			s.TimeLeft = Yellow
		} else {
			start := time.Now()
			phase, green := s.Ctrl.Decide(s)
			s.DecisionNs += time.Since(start).Nanoseconds()
			s.Decisions++

			s.Phase = phase
			s.State = "green"
			s.TimeLeft = green
		}
	}

	if s.State == "green" {
		s.LastGreen[s.Phase] = s.Tick
	}

	// 3. vehicles leave (0.5 vehicle/sec -> one vehicle every 2 sec)
	if s.State == "green" && s.Tick%2 == 0 {
		var roads [2]int
		if s.Phase == 0 {
			roads = [2]int{0, 1}
		} else {
			roads = [2]int{2, 3}
		}
		for _, r := range roads {
			if len(s.Roads[r]) > 0 {
				wait := s.Tick - s.Roads[r][0]
				s.Roads[r] = s.Roads[r][1:]
				s.Departed++
				s.TotalWait += wait
				if wait > s.MaxWait {
					s.MaxWait = wait
				}
			}
		}
	}

	// 4. save numbers for average queue
	total := 0
	for i := 0; i < 4; i++ {
		total += len(s.Roads[i])
	}
	s.QueueSum += float64(total) / 4.0

	s.TimeLeft--
	s.Tick++
}

// Result of one full run
type Result struct {
	AvgWait    float64 `json:"avgWait"`
	AvgQueue   float64 `json:"avgQueue"`
	Throughput int     `json:"throughput"`
	MaxWait    int     `json:"maxWait"`
	ResponseUs float64 `json:"responseUs"`
}

// RunFull runs the simulation for some ticks and gives the result
func RunFull(ctrl Controller, seed int64, prob [4]float64, ticks int) Result {
	s := NewSim(ctrl, seed, prob)
	for i := 0; i < ticks; i++ {
		s.Step()
	}
	r := Result{MaxWait: s.MaxWait}
	if s.Departed > 0 {
		r.AvgWait = float64(s.TotalWait) / float64(s.Departed)
	}
	r.AvgQueue = s.QueueSum / float64(ticks)
	r.Throughput = s.Departed * 3600 / ticks
	if s.Decisions > 0 {
		r.ResponseUs = float64(s.DecisionNs) / float64(s.Decisions) / 1000.0
	}
	return r
}
