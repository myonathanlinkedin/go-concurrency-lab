package main

// Task represents a unit of work with an associated amount of computational effort.
type Task struct {
	Work float64 // abstract work units; must be non‑negative
}

// Config holds the constraints for the parallel execution.
type Config struct {
	Deadline        float64 // maximum allowed execution time (same units as Work)
	EnergyBudget    float64 // maximum allowed energy consumption
	EnergyPerWorker float64 // energy consumption rate per worker per unit time
}
