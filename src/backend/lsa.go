package main

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"

	"gonum.org/v1/gonum/mat"
)

// Persiapan data dokumen

// Stopwords
var stopwords = map[string]bool{
	// Indonesia
	"yang": true, "di": true, "dan": true, "atau": true, "dari": true, "pada": true, "dengan": true, "untuk": true, "adalah": true, "ini": true,
	"itu": true, "akan": true, "telah": true, "sudah": true, "juga": true, "dalam": true, "ke": true, "oleh": true, "sebagai": true, "bahwa": true,
	"jika": true, "karena": true, "maka": true, "namun": true, "tetapi": true, "serta": true, "sehingga": true, "agar": true,
	"merupakan": true, "dapat": true, "bisa": true, "harus": true, "perlu": true, "sedang": true,
	"belum": true, "tidak": true, "bukan": true, "tanpa": true, "antara": true, "diantara": true,
	"seperti": true, "sama": true, "lebih": true, "paling": true, "sangat": true, "amat": true, "terlalu": true,
	// Inggris
	"a": true, "an": true, "the": true, "is": true, "are": true, "was": true, "were": true, "be": true, "been": true, "being": true,
	"have": true, "has": true, "had": true, "do": true, "does": true, "did": true, "will": true, "would": true, "shall": true, "should": true,
	"may": true, "might": true, "must": true, "can": true, "could": true, "this": true, "that": true, "these": true, "those": true,
	"i": true, "you": true, "he": true, "she": true, "it": true, "we": true, "they": true, "me": true, "him": true, "her": true, "us": true, "them": true,
	"my": true, "your": true, "his": true, "its": true, "our": true, "their": true, "mine": true, "yours": true, "hers": true, "ours": true, "theirs": true,
	"and": true, "or": true, "but": true, "if": true, "because": true, "as": true, "while": true, "when": true, "where": true, "why": true, "how": true,
	"in": true, "on": true, "at": true, "by": true, "for": true, "with": true, "from": true, "to": true, "of": true, "about": true, "into": true, "onto": true,
	"up": true, "down": true, "out": true, "off": true, "over": true, "under": true, "above": true, "below": true, "between": true, "among": true,
}

// Tokenisasi
func Tokenize(text string) []string {
	re := regexp.MustCompile(`[\s\p{P}]+`)
	tokens := re.Split(text, -1)

	result := make([]string, 0, len(tokens))
	for _, token := range tokens {
		token = strings.TrimSpace(token)
		if token != "" {
			result = append(result, token)
		}
	}
	return result
}

// Normalisasi
func Normalize(tokens []string) []string {
	normalized := make([]string, 0, len(tokens))
	for _, token := range tokens {
		token = strings.ToLower(token)
		var builder strings.Builder
		for _, r := range token {
			if unicode.IsLetter(r) {
				builder.WriteRune(r)
			}
		}
		normalizedToken := builder.String()
		if len(normalizedToken) > 0 {
			normalized = append(normalized, normalizedToken)
		}
	}

	return normalized
}

func RmStopWords(tokens []string) []string {
	filtered := make([]string, 0, len(tokens))

	for _, token := range tokens {
		if !stopwords[token] {
			filtered = append(filtered, token)
		}
	}
	return filtered
}

func ProcessDocument(text string) []string {
	tokens := Tokenize(text)
	tokens = Normalize(tokens)
	tokens = RmStopWords(tokens)
	return tokens
}

// matrix term-document

type TermDocumentMatrix struct {
	Matrix    *mat.Dense     // Matriks term-document
	Terms     []string       // term
	Documents []string       // dokumen
	TermIndex map[string]int 
}

func BuildTermDocumentMatrix(documents []string) (*TermDocumentMatrix, error) {
	if len(documents) == 0 {
		return nil, fmt.Errorf("tidak ada dokumen yang diberikan")
	}
	processedDocs := make([][]string, len(documents))
	for i, doc := range documents {
		processedDocs[i] = ProcessDocument(doc)
	}
	termSet := make(map[string]bool)
	for _, tokens := range processedDocs {
		for _, token := range tokens {
			termSet[token] = true
		}
	}
	terms := make([]string, 0, len(termSet))
	for term := range termSet {
		terms = append(terms, term)
	}
	for i := 0; i < len(terms)-1; i++ {
		for j := i + 1; j < len(terms); j++ {
			if terms[i] > terms[j] {
				terms[i], terms[j] = terms[j], terms[i]
			}
		}
	}

	termIndex := make(map[string]int)
	for i, term := range terms {
		termIndex[term] = i
	}

	numTerms := len(terms)
	numDocs := len(documents)

	matrixData := make([]float64, numTerms*numDocs)

	for docIdx, tokens := range processedDocs {
		freq := make(map[string]int)
		for _, token := range tokens {
			freq[token]++
		}

		for termIdx, term := range terms {
			count := freq[term]
			matrixData[termIdx*numDocs+docIdx] = float64(count)
		}
	}

	matrix := mat.NewDense(numTerms, numDocs, matrixData)

	return &TermDocumentMatrix{
		Matrix:    matrix,
		Terms:     terms,
		Documents: documents,
		TermIndex: termIndex,
	}, nil
}

func (tdm *TermDocumentMatrix) PrintTermDocumentMatrix() {
	numTerms, numDocs := tdm.Matrix.Dims()

	fmt.Println("\n=== Matriks Term-Document ===")
	fmt.Printf("%-20s", "Term / Dokumen")
	for i := 0; i < numDocs; i++ {
		fmt.Printf("  Dokumen %-3d", i+1)
	}
	fmt.Println()

	for i := 0; i < numTerms; i++ {
		fmt.Printf("%-20s", tdm.Terms[i])
		for j := 0; j < numDocs; j++ {
			fmt.Printf("  %10.0f", tdm.Matrix.At(i, j))
		}
		fmt.Println()
	}
	fmt.Println()
}

// Pembobotan TF-IDF

func CalculateTF(A *mat.Dense) *mat.Dense {
	rows, cols := A.Dims()
	tfData := make([]float64, rows*cols)

	for j := 0; j < cols; j++ {
		var totalFreq float64
		for i := 0; i < rows; i++ {
			totalFreq += A.At(i, j)
		}

		if totalFreq > 0 {
			for i := 0; i < rows; i++ {
				tfData[i*cols+j] = A.At(i, j) / totalFreq
			}
		} else {
			for i := 0; i < rows; i++ {
				tfData[i*cols+j] = 0.0
			}
		}
	}

	return mat.NewDense(rows, cols, tfData)
}

func CalculateIDF(A *mat.Dense) []float64 {
	rows, cols := A.Dims()
	idf := make([]float64, rows)
	n := float64(cols)
	for i := 0; i < rows; i++ {
		df := 0
		for j := 0; j < cols; j++ {
			if A.At(i, j) > 0 {
				df++
			}
		}

		//IDF_i = log10(n/(1+df_i))
		if df > 0 {
			idf[i] = math.Log10(n / (1.0 + float64(df)))
		} else {
			idf[i] = 0.0
		}
	}

	return idf
}

func CalculateTFIDF(A *mat.Dense) *mat.Dense {
	tf := CalculateTF(A)
	idf := CalculateIDF(A)

	rows, cols := tf.Dims()
	tfidfData := make([]float64, rows*cols)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			tfidfData[i*cols+j] = idf[i] * tf.At(i, j)
		}
	}

	return mat.NewDense(rows, cols, tfidfData)
}

func (tdm *TermDocumentMatrix) GetTFIDFMatrix() *mat.Dense {
	return CalculateTFIDF(tdm.Matrix)
}

func (tdm *TermDocumentMatrix) PrintTFIDFMatrix() {
	tfidf := tdm.GetTFIDFMatrix()
	numTerms, numDocs := tfidf.Dims()
	fmt.Println("\n=== Matriks TF-IDF ===")
	fmt.Printf("%-20s", "Term / Dokumen")
	for i := 0; i < numDocs; i++ {
		fmt.Printf("  Dokumen %-3d", i+1)
	}
	fmt.Println()

	for i := 0; i < numTerms; i++ {
		fmt.Printf("%-20s", tdm.Terms[i])
		for j := 0; j < numDocs; j++ {
			fmt.Printf("  %10.6f", tfidf.At(i, j))
		}
		fmt.Println()
	}
	fmt.Println()
}

// LSA dengan SVD

type LSAResult struct {
	U                    *mat.Dense // Left singular vectors (m x k)
	SingularVals         []float64  // Singular values (k terbesar)
	VT                   *mat.Dense // Right singular vectors transpose (k x n)
	K                    int        // Dimensionality reduction factor
	DocumentEmbeddings   *mat.Dense // Document embeddings dalam latent space (n x k)
	NormalizedEmbeddings *mat.Dense // Normalized document embeddings (n x k)
}

func PerformLSA(A *mat.Dense, k int) (*LSAResult, error) {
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

	Vk := mat.NewDense(cols, k, nil)
	Vk.Copy(VT_reduced.T())

	SigmaK := mat.NewDense(k, k, nil)
	for i := 0; i < k; i++ {
		SigmaK.Set(i, i, singularVals_reduced[i])
	}

	var D mat.Dense
	D.Mul(Vk, SigmaK)  // D = V * Σ (cols x k)

	normalizedD := mat.NewDense(cols, k, nil)
	for i := 0; i < cols; i++ {
		docData := make([]float64, k)
		for j := 0; j < k; j++ {
			docData[j] = D.At(i, j)
		}
		docVec := mat.NewVecDense(k, docData)

		norm := mat.Norm(docVec, 2)
		if norm > 1e-10 {
			docVec.ScaleVec(1.0/norm, docVec)
			for j := 0; j < k; j++ {
				normalizedD.Set(i, j, docVec.AtVec(j))
			}
		} else {
			for j := 0; j < k; j++ {
				normalizedD.Set(i, j, 0.0)
			}
		}
	}

	return &LSAResult{
		U:                    U_reduced,
		SingularVals:         singularVals_reduced,
		VT:                   VT_reduced,
		K:                    k,
		DocumentEmbeddings:   &D,
		NormalizedEmbeddings: normalizedD,
	}, nil
}

func (lsa *LSAResult) ReconstructMatrix() *mat.Dense {
	k := lsa.K

	SigmaK := mat.NewDense(k, k, nil)
	for i := 0; i < k; i++ {
		SigmaK.Set(i, i, lsa.SingularVals[i])
	}

	var USigma mat.Dense
	USigma.Mul(lsa.U, SigmaK)

	var reconstructed mat.Dense
	reconstructed.Mul(&USigma, lsa.VT)

	return &reconstructed
}

func CosineSimilarity(a, b *mat.VecDense) float64 {
	if a.Len() != b.Len() {
		return 0.0
	}

	dot := mat.Dot(a, b)

	normA := mat.Norm(a, 2)
	normB := mat.Norm(b, 2)

	if normA < 1e-10 || normB < 1e-10 {
		return 0.0
	}

	return dot / (normA * normB)
}

func (lsa *LSAResult) CalculateSimilarities(queryDocIdx int) ([]float64, error) {
	rows, _ := lsa.NormalizedEmbeddings.Dims()

	if queryDocIdx < 0 || queryDocIdx >= rows {
		return nil, fmt.Errorf("queryDocIdx di luar range: %d (total dokumen: %d)", queryDocIdx, rows)
	}

	queryData := make([]float64, lsa.K)
	for j := 0; j < lsa.K; j++ {
		queryData[j] = lsa.NormalizedEmbeddings.At(queryDocIdx, j)
	}
	queryVec := mat.NewVecDense(lsa.K, queryData)

	similarities := make([]float64, rows)
	for i := 0; i < rows; i++ {
		docData := make([]float64, lsa.K)
		for j := 0; j < lsa.K; j++ {
			docData[j] = lsa.NormalizedEmbeddings.At(i, j)
		}
		docVec := mat.NewVecDense(lsa.K, docData)

		similarities[i] = CosineSimilarity(queryVec, docVec)
	}

	return similarities, nil
}

func (lsa *LSAResult) FindSimilarDocuments(queryDocIdx int, topK int) ([]int, []float64, error) {
	similarities, err := lsa.CalculateSimilarities(queryDocIdx)
	if err != nil {
		return nil, nil, err
	}
	indices := make([]int, len(similarities))
	for i := range indices {
		indices[i] = i
	}

	// Sort indices similarity
	for i := 0; i < len(indices)-1; i++ {
		for j := i + 1; j < len(indices); j++ {
			if similarities[indices[i]] < similarities[indices[j]] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}

	// Ambil topK (exclude query document sendiri)
	resultIndices := make([]int, 0, topK)
	resultScores := make([]float64, 0, topK)

	count := 0
	for _, idx := range indices {
		if idx == queryDocIdx {
			continue
		}
		resultIndices = append(resultIndices, idx)
		resultScores = append(resultScores, similarities[idx])
		count++
		if count >= topK {
			break
		}
	}

	return resultIndices, resultScores, nil
}

// debug
func (lsa *LSAResult) PrintLSAResult() {
	fmt.Printf("\n=== LSA Result (k=%d) ===\n", lsa.K)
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

	docRows, docCols := lsa.DocumentEmbeddings.Dims()
	fmt.Printf("Document Embeddings dimensions: %d x %d\n", docRows, docCols)
	fmt.Println()
}
