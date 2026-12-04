package main

import (
	"math"
)

type Solution struct {
	presses []int
	total   int
}

// Solve finds the minimum button presses using Gaussian elimination
func solveMinimumPresses(A [][]int, b []int) *Solution {
	numEquations := len(A)
	numButtons := len(A[0])

	// Create augmented matrix [A|b]
	augmented := make([][]float64, numEquations)
	for i := range augmented {
		augmented[i] = make([]float64, numButtons+1)
		for j := 0; j < numButtons; j++ {
			augmented[i][j] = float64(A[i][j])
		}
		augmented[i][numButtons] = float64(b[i])
	}

	// Perform Gaussian elimination to reduced row echelon form (RREF)
	rref := gaussianElimination(augmented)

	// Identify pivot columns (basic variables) and free variables
	pivotCols := make([]int, numEquations)
	for i := range numEquations {
		pivotCols[i] = -1
	}

	row := 0
	for col := 0; col < numButtons && row < numEquations; col++ {
		if math.Abs(rref[row][col]-1.0) < 1e-9 {
			pivotCols[row] = col
			row++
		}
	}

	// Determine which variables are free
	isFree := make([]bool, numButtons)
	for i := range numButtons {
		isFree[i] = true
	}
	for _, col := range pivotCols {
		if col != -1 {
			isFree[col] = false
		}
	}

	// Find free variable indices
	freeVars := []int{}
	for i := range numButtons {
		if isFree[i] {
			freeVars = append(freeVars, i)
		}
	}

	// Calculate bounds for free variables
	maxTarget := 0
	for _, val := range b {
		if val > maxTarget {
			maxTarget = val
		}
	}

	// Search for optimal solution by trying different values of free variables
	bestSolution := (*Solution)(nil)

	// Generate all combinations of free variable values
	searchFreeVariables(rref, pivotCols, freeVars, numButtons, maxTarget, &bestSolution)

	return bestSolution
}

// gaussianElimination performs Gaussian elimination to RREF
func gaussianElimination(matrix [][]float64) [][]float64 {
	rows := len(matrix)
	cols := len(matrix[0])

	// Create a copy
	result := make([][]float64, rows)
	for i := range result {
		result[i] = make([]float64, cols)
		copy(result[i], matrix[i])
	}

	currentRow := 0

	for col := 0; col < cols-1 && currentRow < rows; col++ {
		// Find pivot
		pivotRow := currentRow
		maxVal := math.Abs(result[currentRow][col])

		for row := currentRow + 1; row < rows; row++ {
			if math.Abs(result[row][col]) > maxVal {
				maxVal = math.Abs(result[row][col])
				pivotRow = row
			}
		}

		// Skip if column is all zeros
		if maxVal < 1e-9 {
			continue
		}

		// Swap rows
		if pivotRow != currentRow {
			result[currentRow], result[pivotRow] = result[pivotRow], result[currentRow]
		}

		// Scale pivot row to make pivot = 1
		pivot := result[currentRow][col]
		for j := 0; j < cols; j++ {
			result[currentRow][j] /= pivot
		}

		// Eliminate column in all other rows
		for row := range rows {
			if row != currentRow {
				factor := result[row][col]
				for j := 0; j < cols; j++ {
					result[row][j] -= factor * result[currentRow][j]
				}
			}
		}

		currentRow++
	}

	return result
}

// searchFreeVariables tries different values for free variables
func searchFreeVariables(rref [][]float64, pivotCols []int, freeVars []int, numButtons, maxBound int, bestSolution **Solution) {
	numFree := len(freeVars)

	// Calculate reasonable bounds for free variables
	bounds := make([]int, numFree)
	for i := range bounds {
		bounds[i] = maxBound + 1 // Upper bound
	}

	// Recursive search through all combinations
	var search func(index int, freeValues []int)
	search = func(index int, freeValues []int) {
		if index == numFree {
			// Calculate all button presses based on free variable values
			presses := make([]int, numButtons)

			// Set free variables
			for i, freeVar := range freeVars {
				presses[freeVar] = freeValues[i]
			}

			// Calculate basic variables from RREF
			valid := true
			for row := range pivotCols {
				if pivotCols[row] == -1 {
					continue
				}

				// Calculate value for this basic variable
				val := rref[row][numButtons] // RHS
				for col := 0; col < numButtons; col++ {
					if col != pivotCols[row] {
						val -= rref[row][col] * float64(presses[col])
					}
				}

				// Check if it's a non-negative integer
				if val < -1e-9 || math.Abs(val-math.Round(val)) > 1e-9 {
					valid = false
					break
				}

				presses[pivotCols[row]] = int(math.Round(val))
			}

			if !valid {
				return
			}

			// Calculate total presses
			total := 0
			for _, p := range presses {
				total += p
			}

			// Update best solution
			if *bestSolution == nil || total < (*bestSolution).total {
				*bestSolution = &Solution{
					presses: append([]int(nil), presses...),
					total:   total,
				}
			}

			return
		}

		// Try different values for current free variable
		currentBest := math.MaxInt32
		if *bestSolution != nil {
			currentBest = (*bestSolution).total
		}

		for val := 0; val <= bounds[index] && val < currentBest; val++ {
			freeValues[index] = val
			search(index+1, freeValues)
		}
	}

	search(0, make([]int, numFree))
}
