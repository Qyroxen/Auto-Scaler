package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

type Metric struct {
	CPU      float64
	Memory   float64
	Requests int
	Replicas int
}

func main() {
	current := 3
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil {
			current = v
		}
	}
	cpu := 45.0
	if len(os.Args) > 2 {
		if v, err := strconv.ParseFloat(os.Args[2], 64); err == nil {
			cpu = v
		}
	}
	m := Metric{CPU: cpu, Memory: 60.0, Requests: 150, Replicas: current}
	desired := calcDesired(m)
	fmt.Printf("Auto-Scaler Decision:\n")
	fmt.Printf("  Current replicas: %d\n", m.Replicas)
	fmt.Printf("  CPU utilization:  %.1f%%\n", m.CPU)
	fmt.Printf("  Memory:           %.1f%%\n", m.Memory)
	fmt.Printf("  Requests/sec:     %d\n", m.Requests)
	fmt.Printf("  Desired replicas: %d\n", desired)
	if desired > current {
		fmt.Printf("  Action: SCALE UP (+%d)\n", desired-current)
	} else if desired < current {
		fmt.Printf("  Action: SCALE DOWN (-%d)\n", current-desired)
	} else {
		fmt.Printf("  Action: NO CHANGE\n")
	}
}

func calcDesired(m Metric) int {
	cpuScore := m.CPU / 60.0
	memScore := m.Memory / 70.0
	reqScore := math.Min(float64(m.Requests)/100.0, 3.0)
	avg := (cpuScore + memScore + reqScore) / 3.0
	desired := int(math.Ceil(float64(m.Replicas) * avg))
	if desired < 1 {
		desired = 1
	}
	if desired > 20 {
		desired = 20
	}
	return desired
}