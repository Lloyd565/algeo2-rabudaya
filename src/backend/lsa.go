package main

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

type LSARes struct {
	U            *mat.Dense
	SingularVals []float64
	VT           *mat.Dense
	K            int
}

func ProcLSA(A *mat.Dense, k int) (*LSARes, error) {
	rows, cols := A.Dims()

	if k <= 0 {
		return nil, fmt.Errorf("k harus positif")
	}
	if k > rows && k > cols {
		k = int(math.Min(float64(rows), float64(cols)))
	}

	U, singularVals, VT := SVD(A)

	if k > len(singularVals) {
		k = len(singularVals)
	}

	U_reduced := mat.NewDense(rows, k, nil)
	for i := 0; i < rows; i++ {
		for j := 0; j < k; j++ {
			U_reduced.Set(i, j, U.At(i, j))
		}
	}

	VT_reduced := mat.NewDense(k, cols, nil)
	for i := 0; i < k; i++ {
		for j := 0; j < cols; j++ {
			VT_reduced.Set(i, j, VT.At(i, j))
		}
	}

	singularVals_reduced := make([]float64, k)
	copy(singularVals_reduced, singularVals[:k])

	return &LSARes{
		U:            U_reduced,
		SingularVals: singularVals_reduced,
		VT:           VT_reduced,
		K:            k,
	}, nil
}

// A = U*Σ*V^T
func (lsa *LSARes) ReconstructMatrix() *mat.Dense {
	k := lsa.K
	Sigma := mat.NewDense(k, k, nil)
	for i := 0; i < k; i++ {
		Sigma.Set(i, i, lsa.SingularVals[i])
	}
	var USigma mat.Dense
	USigma.Mul(lsa.U, Sigma)
	var reconstructed mat.Dense
	reconstructed.Mul(&USigma, lsa.VT)

	return &reconstructed
}

func (lsa *LSARes) GetTermSimilarity(term1Idx, term2Idx int) float64 {
	rows, _ := lsa.U.Dims()
	if term1Idx < 0 || term1Idx >= rows || term2Idx < 0 || term2Idx >= rows {
		return 0.0
	}

	_, k := lsa.U.Dims()
	term1Data := make([]float64, k)
	term2Data := make([]float64, k)
	for i := 0; i < k; i++ {
		term1Data[i] = lsa.U.At(term1Idx, i)
		term2Data[i] = lsa.U.At(term2Idx, i)
	}
	term1Vec := mat.NewVecDense(k, term1Data)
	term2Vec := mat.NewVecDense(k, term2Data)

	dot := mat.Dot(term1Vec, term2Vec)
	norm1 := mat.Norm(term1Vec, 2)
	norm2 := mat.Norm(term2Vec, 2)

	if norm1 < 1e-10 || norm2 < 1e-10 {
		return 0.0
	}

	return dot / (norm1 * norm2)
}

func (lsa *LSARes) GetDocumentSimilarity(doc1Idx, doc2Idx int) float64 {
	_, cols := lsa.VT.Dims()
	if doc1Idx < 0 || doc1Idx >= cols || doc2Idx < 0 || doc2Idx >= cols {
		return 0.0
	}

	k, _ := lsa.VT.Dims()
	doc1Data := make([]float64, k)
	doc2Data := make([]float64, k)
	for i := 0; i < k; i++ {
		doc1Data[i] = lsa.VT.At(i, doc1Idx)
		doc2Data[i] = lsa.VT.At(i, doc2Idx)
	}
	doc1Vec := mat.NewVecDense(k, doc1Data)
	doc2Vec := mat.NewVecDense(k, doc2Data)

	dot := mat.Dot(doc1Vec, doc2Vec)
	norm1 := mat.Norm(doc1Vec, 2)
	norm2 := mat.Norm(doc2Vec, 2)

	if norm1 < 1e-10 || norm2 < 1e-10 {
		return 0.0
	}

	return dot / (norm1 * norm2)
}

func (lsa *LSARes) QueryDocuments(query *mat.VecDense, topK int) ([]int, []float64) {
	rows, _ := lsa.U.Dims()
	_, cols := lsa.VT.Dims()

	if query.Len() != rows {
		return nil, nil
	}

	var qLatent mat.VecDense
	qLatent.MulVec(lsa.U.T(), query)

	similarities := make([]float64, cols)
	k, _ := lsa.VT.Dims()
	for i := 0; i < cols; i++ {
		docData := make([]float64, k)
		for j := 0; j < k; j++ {
			docData[j] = lsa.VT.At(j, i)
		}
		docVec := mat.NewVecDense(k, docData)

		dot := mat.Dot(&qLatent, docVec)
		norm1 := mat.Norm(&qLatent, 2)
		norm2 := mat.Norm(docVec, 2)

		if norm1 > 1e-10 && norm2 > 1e-10 {
			similarities[i] = dot / (norm1 * norm2)
		} else {
			similarities[i] = 0.0
		}
	}
	indices := make([]int, cols)
	for i := 0; i < cols; i++ {
		indices[i] = i
	}
	for i := 0; i < cols-1; i++ {
		for j := i + 1; j < cols; j++ {
			if similarities[indices[i]] < similarities[indices[j]] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}

	if topK > cols {
		topK = cols
	}

	topIndices := indices[:topK]
	topSimilarities := make([]float64, topK)
	for i := 0; i < topK; i++ {
		topSimilarities[i] = similarities[topIndices[i]]
	}

	return topIndices, topSimilarities
}

func (lsa *LSARes) PrintLSAResult() {
	fmt.Printf("LSA Result (k=%d):\n", lsa.K)
	fmt.Printf("Singular Values: ")
	for i, sv := range lsa.SingularVals {
		if i < 10 {
			fmt.Printf("%.6f ", sv)
		}
	}
	if len(lsa.SingularVals) > 10 {
		fmt.Printf("... (total: %d)", len(lsa.SingularVals))
	}
	fmt.Println()

	rows, _ := lsa.U.Dims()
	_, cols := lsa.VT.Dims()
	fmt.Printf("U dimensions: %d x %d\n", rows, lsa.K)
	fmt.Printf("V^T dimensions: %d x %d\n", lsa.K, cols)
}
