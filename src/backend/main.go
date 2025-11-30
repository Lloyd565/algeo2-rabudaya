package main

import (
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gonum.org/v1/gonum/mat"
)

func main() {
	// Check if running in search test mode
	if len(os.Args) > 1 && os.Args[1] == "search" {
		RunSearchTest()
		return
	}

	fmt.Println("=== LSA (Latent Semantic Analysis) Test ===")
	fmt.Println()

	// 1. Baca semua file txt dari folder data/txt
	// Coba beberapa path yang mungkin
	dataDir := ""
	possiblePaths := []string{
		"../../data/txt",
		"../../../data/txt",
		"data/txt",
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			dataDir = path
			break
		}
	}

	if dataDir == "" {
		fmt.Println("Error: Folder data/txt tidak ditemukan!")
		fmt.Println("Pastikan folder data/txt ada di root project")
		return
	}

	files, err := readTextFiles(dataDir)
	if err != nil {
		fmt.Printf("Error membaca file: %v\n", err)
		return
	}

	if len(files) == 0 {
		fmt.Println("Tidak ada file txt ditemukan!")
		return
	}

	// OPSI: Batasi jumlah file untuk testing
	// Untuk memproses SEMUA dokumen, set maxFiles ke nilai besar atau hapus batasan ini
	maxFiles := 50      // Set ke 999999 atau hapus bagian ini untuk memproses semua file
	useAllFiles := true // Set ke true untuk memproses semua file (mengabaikan maxFiles)

	if !useAllFiles && len(files) > maxFiles {
		fmt.Printf("Membatasi pemrosesan ke %d file pertama dari %d total file\n", maxFiles, len(files))
		fmt.Printf("(Untuk memproses semua file, ubah useAllFiles = true di main.go)\n")
		files = files[:maxFiles]
	} else {
		fmt.Printf("Ditemukan %d file txt - akan memproses SEMUA file\n", len(files))
	}
	fmt.Println("Memproses file...")
	fmt.Println()

	// 2. Preprocessing: tokenisasi dan buat vocabulary
	documents := make([][]string, len(files))
	vocabulary := make(map[string]int)
	vocabIndex := 0

	for i, filePath := range files {
		content, err := ioutil.ReadFile(filePath)
		if err != nil {
			fmt.Printf("Error membaca file %s: %v\n", filePath, err)
			continue
		}

		// Preprocessing: tokenisasi, lowercase, remove punctuation
		tokens := preprocessText(string(content))
		documents[i] = tokens

		// Update vocabulary
		for _, token := range tokens {
			if _, exists := vocabulary[token]; !exists {
				vocabulary[token] = vocabIndex
				vocabIndex++
			}
		}

		// Progress indicator
		fmt.Printf("✓ File %d/%d diproses: %s\n", i+1, len(files), filepath.Base(filePath))
	}

	fmt.Printf("Vocabulary size: %d terms\n", len(vocabulary))
	fmt.Printf("Number of documents: %d\n", len(documents))
	fmt.Println()

	// 3. Buat term-document matrix (TF-IDF)
	fmt.Println("Membuat term-document matrix (TF-IDF)...")
	termDocMatrix := buildTFIDFMatrix(documents, vocabulary)
	rows, cols := termDocMatrix.Dims()
	fmt.Printf("✓ Matrix TF-IDF selesai: %d terms x %d documents\n", rows, cols)
	fmt.Println()

	// 4. Tentukan k (reduced dimensionality)
	k := int(math.Min(100.0, math.Min(float64(rows), float64(cols))))
	if k > len(documents) {
		k = len(documents)
	}
	fmt.Printf("Menggunakan k = %d untuk dimensionality reduction\n", k)
	fmt.Println()

	// 5. Jalankan LSA
	fmt.Println("Menjalankan LSA (SVD calculation)...")
	lsaResult, err := PerformLSA(termDocMatrix, k)
	if err != nil {
		fmt.Printf("Error menjalankan LSA: %v\n", err)
		return
	}
	fmt.Printf("✓ LSA selesai (k=%d)\n", k)
	fmt.Println()

	// 6. Tampilkan hasil
	fmt.Println("=== Hasil LSA ===")
	lsaResult.PrintLSAResult()
	fmt.Println()

	// 7. Tampilkan beberapa singular values terbesar
	fmt.Println("Top 10 Singular Values:")
	for i := 0; i < 10 && i < len(lsaResult.SingularVals); i++ {
		fmt.Printf("  σ%d = %.6f\n", i+1, lsaResult.SingularVals[i])
	}
	fmt.Println()

	// 8. Contoh: Hitung similarity antar documents
	fmt.Println("=== Document Similarity Examples ===")
	numExamples := int(math.Min(5, float64(len(documents))))
	for i := 0; i < numExamples-1; i++ {
		for j := i + 1; j < numExamples; j++ {
			similarity := lsaResult.GetDocumentSimilarity(i, j)
			fmt.Printf("Similarity antara document %d dan %d: %.4f\n", i+1, j+1, similarity)
		}
	}
	fmt.Println()

	// 9. Contoh: Query documents
	fmt.Println("=== Query Example ===")
	queryText := "the quick brown fox"
	fmt.Printf("Query: \"%s\"\n", queryText)

	// Preprocess query
	queryTokens := preprocessText(queryText)

	// Buat query vector
	queryVec := buildQueryVector(queryTokens, vocabulary, rows)

	// Query documents
	topDocs, similarities := lsaResult.QueryDocuments(queryVec, 5)

	fmt.Println("Top 5 most similar documents:")
	for idx, docIdx := range topDocs {
		if idx < len(similarities) {
			fileName := filepath.Base(files[docIdx])
			fmt.Printf("  %d. Document %d (%s) - Similarity: %.4f\n",
				idx+1, docIdx+1, fileName, similarities[idx])
		}
	}
	fmt.Println()

	// 10. Tampilkan beberapa terms dengan similarity tinggi
	fmt.Println("=== Term Similarity Examples ===")
	vocabList := make([]string, len(vocabulary))
	for term, idx := range vocabulary {
		vocabList[idx] = term
	}

	// Cari beberapa terms yang umum
	commonTerms := []string{"the", "and", "of", "to", "a", "in", "is", "it"}
	termIndices := make(map[string]int)
	for _, term := range commonTerms {
		if idx, exists := vocabulary[term]; exists {
			termIndices[term] = idx
		}
	}

	if len(termIndices) >= 2 {
		terms := make([]string, 0, len(termIndices))
		indices := make([]int, 0, len(termIndices))
		for term, idx := range termIndices {
			terms = append(terms, term)
			indices = append(indices, idx)
		}

		for i := 0; i < len(terms)-1; i++ {
			for j := i + 1; j < len(terms); j++ {
				similarity := lsaResult.GetTermSimilarity(indices[i], indices[j])
				fmt.Printf("Similarity antara \"%s\" dan \"%s\": %.4f\n",
					terms[i], terms[j], similarity)
			}
		}
	}
	fmt.Println()

	// 11. Simpan hasil LSA untuk digunakan nanti (searching & rekomendasi)
	fmt.Println("=== Menyimpan Hasil LSA ===")
	err = saveLSAResults(lsaResult, vocabulary, files, k)
	if err != nil {
		fmt.Printf("Peringatan: Gagal menyimpan hasil LSA: %v\n", err)
		fmt.Println("(Hasil LSA hanya tersedia di memory untuk sesi ini)")
	} else {
		fmt.Println("✓ Hasil LSA berhasil disimpan!")
		fmt.Println("  - Vocabulary dan file mapping tersimpan")
		fmt.Println("  - Matriks U, V^T, dan singular values tersimpan")
		fmt.Println("  - Siap digunakan untuk searching dan rekomendasi")
	}
	fmt.Println()

	fmt.Println("=== Selesai ===")
}

// readTextFiles membaca semua file .txt dari direktori
func readTextFiles(dir string) ([]string, error) {
	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(strings.ToLower(path), ".txt") {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}

// preprocessText melakukan preprocessing pada teks
func preprocessText(text string) []string {
	// Convert to lowercase
	text = strings.ToLower(text)

	// Remove special characters, keep only alphanumeric and spaces
	reg := regexp.MustCompile(`[^a-z0-9\s]+`)
	text = reg.ReplaceAllString(text, " ")

	// Split into tokens
	tokens := strings.Fields(text)

	// Filter: remove very short tokens (length < 2) and very long tokens
	filtered := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if len(token) >= 2 && len(token) <= 50 {
			filtered = append(filtered, token)
		}
	}

	return filtered
}

// buildTFIDFMatrix membuat term-document matrix dengan TF-IDF weighting
func buildTFIDFMatrix(documents [][]string, vocabulary map[string]int) *mat.Dense {
	numTerms := len(vocabulary)
	numDocs := len(documents)

	// Hitung TF (Term Frequency) untuk setiap document
	tfMatrix := make([][]float64, numTerms)
	for i := 0; i < numTerms; i++ {
		tfMatrix[i] = make([]float64, numDocs)
	}

	// Hitung DF (Document Frequency) untuk setiap term
	df := make([]int, numTerms)

	fmt.Printf("  Menghitung TF dan DF untuk %d dokumen...\n", numDocs)
	for docIdx, doc := range documents {
		termCount := make(map[int]int)
		for _, token := range doc {
			if termIdx, exists := vocabulary[token]; exists {
				termCount[termIdx]++
			}
		}

		// Update TF
		for termIdx, count := range termCount {
			tfMatrix[termIdx][docIdx] = float64(count)
			if count > 0 {
				df[termIdx]++
			}
		}

		// Progress indicator setiap 10 dokumen
		if (docIdx+1)%10 == 0 || docIdx == len(documents)-1 {
			fmt.Printf("  → TF/DF: %d/%d dokumen selesai\n", docIdx+1, numDocs)
		}
	}

	// Normalisasi TF dan hitung TF-IDF
	fmt.Printf("  Menghitung TF-IDF untuk %d terms x %d dokumen...\n", numTerms, numDocs)
	data := make([]float64, numTerms*numDocs)

	// Precompute maxTF untuk setiap dokumen (optimasi)
	maxTFPerDoc := make([]float64, numDocs)
	for j := 0; j < numDocs; j++ {
		maxTF := 0.0
		for k := 0; k < numTerms; k++ {
			if tfMatrix[k][j] > maxTF {
				maxTF = tfMatrix[k][j]
			}
		}
		maxTFPerDoc[j] = maxTF
	}

	// Precompute IDF untuk setiap term
	idfPerTerm := make([]float64, numTerms)
	for i := 0; i < numTerms; i++ {
		if df[i] > 0 {
			idfPerTerm[i] = math.Log(float64(numDocs) / float64(df[i]))
		} else {
			idfPerTerm[i] = 0.0
		}
	}

	// Hitung TF-IDF
	for i := 0; i < numTerms; i++ {
		for j := 0; j < numDocs; j++ {
			// TF normalization: TF dinormalisasi dengan maxTF per dokumen
			// Formula: TF_normalized = TF(term, doc) / max_TF(doc)
			// Ini mencegah dokumen panjang mendominasi
			tf := 0.0
			if maxTFPerDoc[j] > 0 {
				tf = tfMatrix[i][j] / maxTFPerDoc[j]
			}

			// TF-IDF = TF_normalized × IDF
			// IDF = log(total_docs / docs_containing_term)
			data[i*numDocs+j] = tf * idfPerTerm[i]
		}

		// Progress indicator setiap 1000 terms atau setiap 10%
		if (i+1)%1000 == 0 || (i+1) == numTerms || (i+1)*100/numTerms%10 == 0 {
			progress := float64(i+1) * 100.0 / float64(numTerms)
			fmt.Printf("  → TF-IDF: %.1f%% (%d/%d terms)\n", progress, i+1, numTerms)
		}
	}

	return mat.NewDense(numTerms, numDocs, data)
}

// buildQueryVector membuat query vector dari tokens
func buildQueryVector(queryTokens []string, vocabulary map[string]int, numTerms int) *mat.VecDense {
	queryVec := mat.NewVecDense(numTerms, nil)

	// Hitung term frequency untuk query
	termCount := make(map[int]int)
	for _, token := range queryTokens {
		if termIdx, exists := vocabulary[token]; exists {
			termCount[termIdx]++
		}
	}

	// Set values (simple TF, bisa ditingkatkan dengan TF-IDF)
	maxCount := 0
	for _, count := range termCount {
		if count > maxCount {
			maxCount = count
		}
	}

	for termIdx, count := range termCount {
		if maxCount > 0 {
			queryVec.SetVec(termIdx, float64(count)/float64(maxCount))
		}
	}

	return queryVec
}

// LSAData menyimpan semua data yang diperlukan untuk searching dan rekomendasi
type LSAData struct {
	Vocabulary   map[string]int `json:"vocabulary"`
	FileMapping  []string       `json:"file_mapping"` // Index -> filename
	SingularVals []float64      `json:"singular_vals"`
	K            int            `json:"k"`
	UData        [][]float64    `json:"u_data"`  // U matrix as 2D array
	VTData       [][]float64    `json:"vt_data"` // V^T matrix as 2D array
}

// saveLSAResults menyimpan hasil LSA ke file untuk digunakan nanti
func saveLSAResults(lsaResult *LSARes, vocabulary map[string]int, files []string, k int) error {
	// Buat struktur data
	lsaData := LSAData{
		Vocabulary:   vocabulary,
		FileMapping:  make([]string, len(files)),
		SingularVals: lsaResult.SingularVals,
		K:            k,
	}

	// Copy file mapping (hanya nama file, bukan full path)
	for i, filePath := range files {
		lsaData.FileMapping[i] = filepath.Base(filePath)
	}

	// Convert U matrix to 2D array
	rows, _ := lsaResult.U.Dims()
	lsaData.UData = make([][]float64, rows)
	for i := 0; i < rows; i++ {
		lsaData.UData[i] = make([]float64, k)
		for j := 0; j < k; j++ {
			lsaData.UData[i][j] = lsaResult.U.At(i, j)
		}
	}

	// Convert V^T matrix to 2D array
	kRows, cols := lsaResult.VT.Dims()
	lsaData.VTData = make([][]float64, kRows)
	for i := 0; i < kRows; i++ {
		lsaData.VTData[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			lsaData.VTData[i][j] = lsaResult.VT.At(i, j)
		}
	}

	// Simpan sebagai JSON (human-readable)
	jsonData, err := json.MarshalIndent(lsaData, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling JSON: %v", err)
	}

	jsonFile := "lsa_results.json"
	err = ioutil.WriteFile(jsonFile, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("error writing JSON file: %v", err)
	}

	// Simpan juga sebagai binary (lebih efisien untuk loading)
	binaryFile := "lsa_results.gob"
	file, err := os.Create(binaryFile)
	if err != nil {
		return fmt.Errorf("error creating binary file: %v", err)
	}
	defer file.Close()

	encoder := gob.NewEncoder(file)
	err = encoder.Encode(lsaData)
	if err != nil {
		return fmt.Errorf("error encoding binary data: %v", err)
	}

	fmt.Printf("  → Disimpan ke: %s (JSON, human-readable)\n", jsonFile)
	fmt.Printf("  → Disimpan ke: %s (Binary, untuk loading cepat)\n", binaryFile)

	return nil
}

// LoadLSAResults memuat hasil LSA dari file
func LoadLSAResults(binaryFile string) (*LSARes, map[string]int, []string, error) {
	file, err := os.Open(binaryFile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	var lsaData LSAData
	decoder := gob.NewDecoder(file)
	err = decoder.Decode(&lsaData)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("error decoding data: %v", err)
	}

	// Reconstruct LSA Result
	rows := len(lsaData.UData)
	cols := len(lsaData.FileMapping)
	k := lsaData.K

	// Reconstruct U matrix
	uData := make([]float64, 0, rows*k)
	for i := 0; i < rows; i++ {
		uData = append(uData, lsaData.UData[i]...)
	}
	U := mat.NewDense(rows, k, uData)

	// Reconstruct V^T matrix
	vtData := make([]float64, 0, k*cols)
	for i := 0; i < k; i++ {
		vtData = append(vtData, lsaData.VTData[i]...)
	}
	VT := mat.NewDense(k, cols, vtData)

	lsaResult := &LSARes{
		U:            U,
		SingularVals: lsaData.SingularVals,
		VT:           VT,
		K:            k,
	}

	return lsaResult, lsaData.Vocabulary, lsaData.FileMapping, nil
}
