package main

import (
	"fmt"
	"math"
)

// ModelFunc computes the model value for given parameters and independent variable x.
type ModelFunc func(params []float64, x float64) float64

// SolverConfig holds configuration for the nonlinear least‑squares solver.
type SolverConfig struct {
	MaxIter int
	Tol     float64 // tolerance on parameter update norm
	Lambda  float64 // initial damping factor for Levenberg‑Marquardt
}

// Solve performs Levenberg‑Marquardt optimization to fit the model to data.
// Returns the estimated parameters or an error if convergence fails.
func Solve(xData, yData []float64, initParams []float64, model ModelFunc, cfg SolverConfig) ([]float64, error) {
	if len(xData) != len(yData) {
		return nil, fmt.Errorf("data length mismatch")
	}
	n := len(xData)
	m := len(initParams)

	// copy initial parameters
	params := make([]float64, m)
	copy(params, initParams)

	lambda := cfg.Lambda
	if lambda <= 0 {
		lambda = 1e-3
	}
	maxIter := cfg.MaxIter
	if maxIter <= 0 {
		maxIter = 100
	}
	tol := cfg.Tol
	if tol <= 0 {
		tol = 1e-9
	}

	for iter := 0; iter < maxIter; iter++ {
		// compute residuals r_i = y_i - f(x_i, params)
		r := make([]float64, n)
		for i := 0; i < n; i++ {
			r[i] = yData[i] - model(params, xData[i])
		}

		// compute Jacobian J_{i,j} = -∂f/∂p_j evaluated at (x_i, params)
		J := make([][]float64, n)
		for i := 0; i < n; i++ {
			J[i] = make([]float64, m)
			for j := 0; j < m; j++ {
				// central finite difference
				h := 1e-8
				if params[j] != 0 {
					h = 1e-8 * math.Abs(params[j])
				}
				orig := params[j]
				params[j] = orig + h
				fph := model(params, xData[i])
				params[j] = orig - h
				fmh := model(params, xData[i])
				params[j] = orig
				deriv := (fph - fmh) / (2 * h)
				J[i][j] = -deriv
			}
		}

		// Compute J^T * J and J^T * r
		JtJ := make([][]float64, m)
		for i := 0; i < m; i++ {
			JtJ[i] = make([]float64, m)
		}
		Jtr := make([]float64, m)

		for i := 0; i < n; i++ {
			for a := 0; a < m; a++ {
				Jtr[a] += J[i][a] * r[i]
				for b := 0; b < m; b++ {
					JtJ[a][b] += J[i][a] * J[i][b]
				}
			}
		}

		// Add damping term lambda*I to JtJ
		for i := 0; i < m; i++ {
			JtJ[i][i] += lambda
		}

		// Solve (J^T J + λI) Δ = J^T r
		delta, err := solveLinearSystem(JtJ, Jtr)
		if err != nil {
			return nil, fmt.Errorf("linear solve failed: %v", err)
		}

		// Compute new parameters and evaluate new residual norm
		newParams := make([]float64, m)
		for i := 0; i < m; i++ {
			newParams[i] = params[i] + delta[i]
		}
		newR := make([]float64, n)
		for i := 0; i < n; i++ {
			newR[i] = yData[i] - model(newParams, xData[i])
		}
		oldNorm := vecNorm(r)
		newNorm := vecNorm(newR)

		// Decide to accept or reject step
		if newNorm < oldNorm {
			// accept
			params = newParams
			lambda *= 0.8
			if math.Abs(oldNorm-newNorm) < tol {
				return params, nil
			}
		} else {
			// reject
			lambda *= 2.0
		}
	}
	return params, fmt.Errorf("maximum iterations reached without convergence")
}

// vecNorm returns Euclidean norm of a vector.
func vecNorm(v []float64) float64 {
	sum := 0.0
	for _, x := range v {
		sum += x * x
	}
	return math.Sqrt(sum)
}

// solveLinearSystem solves Ax = b using Gaussian elimination with partial pivoting.
// A is modified in‑place. Returns error if matrix is singular.
func solveLinearSystem(A [][]float64, b []float64) ([]float64, error) {
	n := len(A)
	if n == 0 || len(b) != n {
		return nil, fmt.Errorf("dimension mismatch")
	}
	// Augment A with b
	aug := make([][]float64, n)
	for i := 0; i < n; i++ {
		aug[i] = make([]float64, n+1)
		copy(aug[i], A[i])
		aug[i][n] = b[i]
	}

	// Forward elimination
	for i := 0; i < n; i++ {
		// Pivot
		maxRow := i
		maxVal := math.Abs(aug[i][i])
		for k := i + 1; k < n; k++ {
			if v := math.Abs(aug[k][i]); v > maxVal {
				maxVal = v
				maxRow = k
			}
		}
		if maxVal < 1e-12 {
			return nil, fmt.Errorf("singular matrix")
		}
		if maxRow != i {
			aug[i], aug[maxRow] = aug[maxRow], aug[i]
		}
		// Eliminate below
		for k := i + 1; k < n; k++ {
			factor := aug[k][i] / aug[i][i]
			for j := i; j <= n; j++ {
				aug[k][j] -= factor * aug[i][j]
			}
		}
	}

	// Back substitution
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := aug[i][n]
		for j := i + 1; j < n; j++ {
			sum -= aug[i][j] * x[j]
		}
		x[i] = sum / aug[i][i]
	}
	return x, nil
}
