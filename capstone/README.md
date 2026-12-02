# Traffic Signal Management System (Simulation)
ENSP465 Capstone - simple version

## How to run
1. Install Go (https://go.dev/dl/)
2. Open this folder in VS Code
3. Open terminal and run:  go run .
4. Open http://localhost:8080 in browser

## Run tests
go test ./...

## Files
- main.go          : web server + API (start, stop, state, compare)
- simulation.go    : intersection simulation (1 tick = 1 second, seeded random)
- controllers.go   : fixed-time and adaptive controller (Pi = 0.7Qi + 0.3Wi)
- static/index.html: dashboard
- simulation_test.go: tests
