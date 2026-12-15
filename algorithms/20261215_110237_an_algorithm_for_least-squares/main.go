package main

import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	// deterministic random seed for reproducibility
	rng := rand.New(rand.NewSource(42))

	// true parameters for synthetic model y = a * exp(b * x)
	trueA := 2.5
	trueB := -1.3
	model := func(p []float64, x float64) float64 {
		return p[0] * math.Exp(p[1]*x)
	}

	// generate data
	n := 50
	xData := make([]float64, n)
	yData := make([]float64, n)
	for i := 0; i < n; i++ {
		x := float64(i) * 0.1
		noise := rng.NormFloat64() * 0.05 // small Gaussian noise
		y := trueA*math.Exp(trueB*x) + noise
		xData[i] = x
		yData[i] = y
	}
	_ = rng // silence unused warning if rng not used later

	// initial guess
	init := []float64{1.0, 0.0}

	cfg := SolverConfig{
		MaxIter: 200,
		Tol:     1e-8,
		Lambda:  1e-3,
	}

	est, err := Solve(xData, yData, init, model, cfg)
	if err != nil {
		panic(fmt.Sprintf("solver failed: %v", err))
	}

	// assertions: parameters should be close to true values within tolerance
	if math.Abs(est[0]-trueA) > 0.1 {
		panic(fmt.Sprintf("parameter a out of tolerance: got %v want %v", est[0], trueA))
	}
	if math.Abs(est[1]-trueB) > 0.1 {
		panic(fmt.Sprintf("parameter b out of tolerance: got %v want %v", est[1], trueB))
	}

	fmt.Printf("Estimated parameters: a=%.6f (true %.6f), b=%.6f (true %.6f)\n", est[0], trueA, est[1], trueB)
	fmt.Println("All assertions passed.")
}
