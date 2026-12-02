package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// the live simulation shown on the dashboard
var (
	live    *Sim
	mode    = "none"
	running = false
	mu      sync.Mutex // protects live, because handlers and the loop both use it
)

// three demand scenarios (arrival probability for N, S, E, W)
var scenarios = map[string][4]float64{
	"balanced":   {0.15, 0.15, 0.15, 0.15},
	"unbalanced": {0.25, 0.25, 0.06, 0.06},
	"heavy":      {0.24, 0.24, 0.24, 0.24},
}

func getController(m string) Controller {
	if m == "adaptive" {
		return AdaptiveController{}
	}
	return FixedController{}
}

// simulation loop runs in a goroutine, 10 ticks per real second
func simulationLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	for range ticker.C {
		mu.Lock()
		if running && live != nil {
			live.Step()
		}
		mu.Unlock()
	}
}

func startHandler(w http.ResponseWriter, r *http.Request) {
	m := r.URL.Query().Get("mode")
	sc := r.URL.Query().Get("scenario")
	prob, ok := scenarios[sc]
	if !ok {
		prob = scenarios["unbalanced"]
	}
	mu.Lock()
	live = NewSim(getController(m), 1, prob)
	mode = getController(m).Name()
	running = true
	mu.Unlock()
	fmt.Fprint(w, `{"status":"started"}`)
}

func stopHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	running = false
	mu.Unlock()
	fmt.Fprint(w, `{"status":"stopped"}`)
}

func stateHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	names := []string{"North", "South", "East", "West"}
	roads := []map[string]interface{}{}
	if live != nil {
		for i := 0; i < 4; i++ {
			q := len(live.Roads[i])
			roads = append(roads, map[string]interface{}{
				"name":  names[i],
				"queue": q,
				"alert": float64(q)/Qmax >= 0.8, // congestion alert
			})
		}
	}
	data := map[string]interface{}{
		"mode":    mode,
		"running": running,
		"roads":   roads,
	}
	if live != nil {
		data["tick"] = live.Tick
		data["phase"] = live.Phase
		data["state"] = live.State
		data["timeLeft"] = live.TimeLeft
		data["departed"] = live.Departed
		if live.Departed > 0 {
			data["avgWait"] = float64(live.TotalWait) / float64(live.Departed)
		} else {
			data["avgWait"] = 0
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// compare runs both controllers on the same seeds (10 seeds, 3600 ticks)
func compareHandler(w http.ResponseWriter, r *http.Request) {
	type Row struct {
		Scenario   string  `json:"scenario"`
		Controller string  `json:"controller"`
		AvgWait    float64 `json:"avgWait"`
		AvgQueue   float64 `json:"avgQueue"`
		Throughput float64 `json:"throughput"`
		MaxWait    float64 `json:"maxWait"`
		ResponseUs float64 `json:"responseUs"`
	}
	rows := []Row{}

	for _, sc := range []string{"balanced", "unbalanced", "heavy"} {
		for _, c := range []Controller{FixedController{}, AdaptiveController{}} {
			var sum Result
			var thr, mx float64
			for seed := int64(1); seed <= 10; seed++ {
				res := RunFull(c, seed, scenarios[sc], 3600)
				sum.AvgWait += res.AvgWait
				sum.AvgQueue += res.AvgQueue
				sum.ResponseUs += res.ResponseUs
				thr += float64(res.Throughput)
				mx += float64(res.MaxWait)
			}
			rows = append(rows, Row{sc, c.Name(), sum.AvgWait / 10, sum.AvgQueue / 10, thr / 10, mx / 10, sum.ResponseUs / 10})
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rows)
}

func main() {
	go simulationLoop()

	http.HandleFunc("/api/start", startHandler)
	http.HandleFunc("/api/stop", stopHandler)
	http.HandleFunc("/api/state", stateHandler)
	http.HandleFunc("/api/compare", compareHandler)
	http.Handle("/", http.FileServer(http.Dir("static")))

	fmt.Println("Server started. Open http://localhost:8080 in your browser")
	http.ListenAndServe(":8080", nil)
}
