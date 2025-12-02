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

// PowerIteration versi lebih hemat alokasi & operasi.
// - 1x MulVec per iterasi
// - v dan w dialokasikan sekali saja
func PowerIteration(A *mat.Dense, maxIter int, tolerance float64) (float64, *mat.VecDense) {
	rows, cols := A.Dims()
	if rows != cols {
		panic("PowerIteration: matrix harus square")
	}

	// v awal: uniform
	v := mat.NewVecDense(rows, nil)
	for i := 0; i < rows; i++ {
		v.SetVec(i, 1.0/float64(rows))
	}
	// normalisasi
	normV := mat.Norm(v, 2)
	if normV > 1e-12 {
		v.ScaleVec(1.0/normV, v)
	}

	// buffer kerja
	w := mat.NewVecDense(rows, nil)

	prevLambda := 0.0
	var lambda float64

	for iter := 0; iter < maxIter; iter++ {
		// w = A * v
		w.MulVec(A, v)

		// Rayleigh quotient approx: lambda = v^T w
		lambda = mat.Dot(v, w)

		// normalisasi w
		normW := mat.Norm(w, 2)
		if normW < 1e-12 {
			break
		}
		w.ScaleVec(1.0/normW, w)

		// cek konvergensi eigenvalue
		if math.Abs(lambda-prevLambda) < tolerance {
			break
		}

		// tukar referensi v dan w (agar tidak alokasi baru)
		v, w = w, v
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
		v := make([]float64, rows)
		for i := 0; i < rows; i++ {
			v[i] = Q.At(i, j)
		}

		for i := 0; i < j; i++ {
			qi := Q.ColView(i)
			ri := mat.Dot(qi, mat.NewVecDense(rows, v))
			R.Set(i, j, ri)

			var scaled mat.VecDense
			scaled.ScaleVec(ri, qi)

			for r := 0; r < rows; r++ {
				v[r] -= scaled.AtVec(r)
			}
		}

		norm := 0.0
		for i := 0; i < rows; i++ {
			norm += v[i] * v[i]
		}
		norm = math.Sqrt(norm)

		R.Set(j, j, norm)
		for i := 0; i < rows; i++ {
			Q.Set(i, j, v[i]/norm)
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

	// B = A^T * A (n x n), simetris
	var B mat.Dense
	B.Mul(A.T(), A)

	// k = min(m, n)
	k := cols
	if rows < cols {
		k = rows
	}

	// Matrix untuk menampung V (right singular vectors) dan singular values
	V := mat.NewDense(cols, k, nil)
	singularValues := make([]float64, k)

	// Salin B ke Bt untuk keperluan deflation
	var Bt mat.Dense
	Bt.CloneFrom(&B)

	// buffer deflasi v v^T
	var vvT mat.Dense

	// Parameter power iteration yang lebih ringan untuk LSA
	const (
		powerMaxIter   = 200
		powerTolerance = 1e-6
	)

	for i := 0; i < k; i++ {
		// Cari eigenvalue dan eigenvector dominan dari Bt
		lambda, v := PowerIteration(&Bt, powerMaxIter, powerTolerance)

		if lambda <= 1e-12 {
			// Tidak ada eigenvalue signifikan lagi
			for j := i; j < k; j++ {
				singularValues[j] = 0
			}
			break
		}

		sigma := math.Sqrt(lambda)
		singularValues[i] = sigma

		// Normalisasi v (PowerIteration harusnya sudah norm=1, tapi kita pastikan)
		vNorm := mat.Norm(v, 2)
		if vNorm > 1e-12 {
			v.ScaleVec(1.0/vNorm, v)
		}

		// Simpan v sebagai kolom ke-i dari V
		for j := 0; j < cols; j++ {
			V.Set(j, i, v.AtVec(j))
		}

		// Deflation: Hapus komponen eigenvector dari Bt
		// Bt = Bt - lambda * v * v^T
		vvT.Outer(1.0, v, v) // vvT = v * v^T
		vvT.Scale(lambda, &vvT)
		Bt.Sub(&Bt, &vvT)
	}

	// Hitung U dari A dan V, U = A V Σ^{-1}
	U := mat.NewDense(rows, k, nil)

	// buffer kolom V
	vCol := mat.NewVecDense(cols, nil)

	for i := 0; i < k; i++ {
		if singularValues[i] <= 1e-12 {
			continue
		}

		// ambil kolom i dari V ke vCol
		for j := 0; j < cols; j++ {
			vCol.SetVec(j, V.At(j, i))
		}

		var uCol mat.VecDense
		uCol.MulVec(A, vCol) // A * v_i

		// u_i = (A * v_i) / sigma_i
		sigma := singularValues[i]
		if sigma > 1e-12 {
			uCol.ScaleVec(1.0/sigma, &uCol)
		} else {
			uCol.ScaleVec(0.0, &uCol)
		}

		// Simpan uCol sebagai kolom ke-i dari U
		for r := 0; r < rows; r++ {
			U.Set(r, i, uCol.AtVec(r))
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
