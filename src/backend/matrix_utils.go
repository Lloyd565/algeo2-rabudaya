package backend

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

type Matrix [][]float64

func MatrixToDense(m Matrix) *mat.Dense {
	if len(m) == 0 {
		return mat.NewDense(0, 0, nil)
	}
	rows := len(m)
	cols := len(m[0])
	data := make([]float64, 0, rows*cols)
	for i := 0; i < rows; i++ {
		data = append(data, m[i]...)
	}
	return mat.NewDense(rows, cols, data)
}

func DenseToMatrix(d *mat.Dense) Matrix {
	rows, cols := d.Dims()
	result := make(Matrix, rows)
	for i := 0; i < rows; i++ {
		result[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			result[i][j] = d.At(i, j)
		}
	}
	return result
}

// Mengembalikan eigenvalue dominan dan eigenvector yang sesuai
func PowerIteration(A *mat.Dense, maxIter int, tolerance float64) (float64, *mat.VecDense) {
	rows, cols := A.Dims()
	if rows != cols {
		panic("PowerIteration: matrix harus square")
	}

	v := mat.NewVecDense(rows, nil)
	for i := 0; i < rows; i++ {
		v.SetVec(i, 1.0/float64(rows))
	}

	var lambda float64
	prevLambda := 0.0

	for iter := 0; iter < maxIter; iter++ {
		var Av mat.VecDense
		Av.MulVec(A, v)

		norm := mat.Norm(&Av, 2)
		if norm < 1e-10 {
			break
		}
		Av.ScaleVec(1.0/norm, &Av)

		var numerator, denominator mat.VecDense
		numerator.MulVec(A, &Av)
		denominator.MulVec(&Av, &Av)
		lambda = mat.Dot(&numerator, &Av) / mat.Dot(&denominator, &Av)

		if math.Abs(lambda-prevLambda) < tolerance {
			break
		}

		v = &Av
		prevLambda = lambda
	}

	return lambda, v
}

func QRDecomposition(A *mat.Dense) (*mat.Dense, *mat.Dense) {
	rows, cols := A.Dims()
	Q := mat.NewDense(rows, cols, nil)
	R := mat.NewDense(cols, cols, nil)

	Q.Copy(A)

	for j := 0; j < cols; j++ {
		colQData := make([]float64, rows)
		for i := 0; i < rows; i++ {
			colQData[i] = Q.At(i, j)
		}
		colQ := mat.NewVecDense(rows, colQData)
		norm := mat.Norm(colQ, 2)

		if norm > 1e-10 {
			colQ.ScaleVec(1.0/norm, colQ)
			for i := 0; i < rows; i++ {
				Q.Set(i, j, colQ.AtVec(i))
			}
			R.Set(j, j, norm)
		} else {
			R.Set(j, j, 0)
		}

		// Orthogonalisasi
		for k := j + 1; k < cols; k++ {
			// Extract columns
			colKData := make([]float64, rows)
			colJData := make([]float64, rows)
			for i := 0; i < rows; i++ {
				colKData[i] = Q.At(i, k)
				colJData[i] = Q.At(i, j)
			}
			colK := mat.NewVecDense(rows, colKData)
			colJ := mat.NewVecDense(rows, colJData)

			dot := mat.Dot(colK, colJ)
			R.Set(j, k, dot)

			// colK = colK - dot * colJ
			var temp mat.VecDense
			temp.ScaleVec(dot, colJ)
			colK.SubVec(colK, &temp)

			for i := 0; i < rows; i++ {
				Q.Set(i, k, colK.AtVec(i))
			}
		}
	}

	return Q, R
}

func QRAlgorithm(A *mat.Dense, maxIter int, tolerance float64) []float64 {
	rows, cols := A.Dims()
	if rows != cols {
		panic("QRAlgorithm: matrix harus square")
	}

	Ak := mat.NewDense(rows, cols, nil)
	Ak.Copy(A)

	for iter := 0; iter < maxIter; iter++ {
		Q, R := QRDecomposition(Ak)
		Ak.Mul(R, Q)

		converged := true
		for i := 0; i < rows-1; i++ {
			if math.Abs(Ak.At(i+1, i)) > tolerance {
				converged = false
				break
			}
		}
		if converged {
			break
		}
	}

	eigenvalues := make([]float64, rows)
	for i := 0; i < rows; i++ {
		eigenvalues[i] = Ak.At(i, i)
	}

	return eigenvalues
}

func ComputeEigenvectors(A *mat.Dense, eigenvalues []float64, tolerance float64) []*mat.VecDense {
	rows, _ := A.Dims()
	eigenvectors := make([]*mat.VecDense, len(eigenvalues))

	for idx, lambda := range eigenvalues {
		// (A - λI)v = 0
		AI := mat.NewDense(rows, rows, nil)
		AI.Copy(A)
		for i := 0; i < rows; i++ {
			AI.Set(i, i, AI.At(i, i)-lambda)
		}
		var eigenvec *mat.VecDense

		v := mat.NewVecDense(rows, nil)
		for i := 0; i < rows; i++ {
			v.SetVec(i, 1.0)
		}
		v.ScaleVec(1.0/mat.Norm(v, 2), v)
		for iter := 0; iter < 100; iter++ {
			var w mat.VecDense
			var Av mat.VecDense
			Av.MulVec(AI, v)

			norm := mat.Norm(&Av, 2)
			if norm < tolerance {
				break
			}
			alpha := 0.1
			w.ScaleVec(alpha, &Av)
			v.SubVec(v, &w)
			v.ScaleVec(1.0/mat.Norm(v, 2), v)
		}

		eigenvec = v
		eigenvectors[idx] = eigenvec
	}

	return eigenvectors
}

func SVD(A *mat.Dense) (*mat.Dense, []float64, *mat.Dense) {
	rows, cols := A.Dims()

	// A^T*A
	var ATA mat.Dense
	ATA.Mul(A.T(), A)

	eigenvalues := QRAlgorithm(&ATA, 1000, 1e-10)

	singularValues := make([]float64, 0, len(eigenvalues))
	for _, ev := range eigenvalues {
		if ev > 1e-10 {
			singularValues = append(singularValues, math.Sqrt(ev))
		}
	}

	for i := 0; i < len(singularValues)-1; i++ {
		for j := i + 1; j < len(singularValues); j++ {
			if singularValues[i] < singularValues[j] {
				singularValues[i], singularValues[j] = singularValues[j], singularValues[i]
			}
		}
	}

	k := len(singularValues)
	if k > cols {
		k = cols
	}
	if k > rows {
		k = rows
	}

	V := mat.NewDense(cols, k, nil)
	for i := 0; i < k; i++ {
		lambda := singularValues[i] * singularValues[i]
		ATAI := mat.NewDense(cols, cols, nil)
		ATAI.Copy(&ATA)
		for j := 0; j < cols; j++ {
			ATAI.Set(j, j, ATAI.At(j, j)-lambda)
		}

		v := mat.NewVecDense(cols, nil)
		for j := 0; j < cols; j++ {
			v.SetVec(j, 1.0)
		}
		v.ScaleVec(1.0/mat.Norm(v, 2), v)

		for iter := 0; iter < 200; iter++ {
			var Av mat.VecDense
			Av.MulVec(ATAI, v)
			norm := mat.Norm(&Av, 2)
			if norm < 1e-10 {
				break
			}
			alpha := 0.01
			var temp mat.VecDense
			temp.ScaleVec(alpha, &Av)
			v.SubVec(v, &temp)
			v.ScaleVec(1.0/mat.Norm(v, 2), v)
		}

		V.SetCol(i, v.RawVector().Data)
	}

	U := mat.NewDense(rows, k, nil)
	for i := 0; i < k; i++ {
		if singularValues[i] > 1e-10 {
			vColData := make([]float64, cols)
			for j := 0; j < cols; j++ {
				vColData[j] = V.At(j, i)
			}
			vCol := mat.NewVecDense(cols, vColData)

			var uCol mat.VecDense
			uCol.MulVec(A, vCol)
			uCol.ScaleVec(1.0/singularValues[i], &uCol)

			for j := 0; j < rows; j++ {
				U.Set(j, i, uCol.AtVec(j))
			}
		}
	}

	VT := mat.NewDense(k, cols, nil)
	VT.Copy(V.T())

	return U, singularValues, VT
}

// helper
func PrintMatrix(name string, m *mat.Dense) {
	fmt.Printf("%s:\n", name)
	rows, cols := m.Dims()
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			fmt.Printf("%.6f\t", m.At(i, j))
		}
		fmt.Println()
	}
}

func PrintVector(name string, v *mat.VecDense) {
	fmt.Printf("%s: ", name)
	for i := 0; i < v.Len(); i++ {
		fmt.Printf("%.6f ", v.AtVec(i))
	}
	fmt.Println()
}
