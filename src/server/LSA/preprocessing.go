package lsa

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"gonum.org/v1/gonum/mat"
)

// DocumentMetadata menyimpan metadata untuk setiap dokumen
type DocumentMetadata struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Cover string `json:"cover"`
	Txt   string `json:"txt"`
}

// PreprocessedLSAData menyimpan semua hasil preprocessing LSA
// Struktur ini bisa disimpan ke file untuk digunakan saat runtime
type PreprocessedLSAData struct {
	// Metadata dokumen
	Documents []DocumentMetadata `json:"documents"`

	// Term-Document Matrix metadata
	Terms     []string       `json:"terms"`
	TermIndex map[string]int `json:"term_index"`

	// LSA Result
	K            int       `json:"k"`
	SingularVals []float64 `json:"singular_vals"`
	IDF          []float64 `json:"idf"`

	// Matrix data (disimpan sebagai flat array untuk JSON)
	// Format: [row1col1, row1col2, ..., row1colN, row2col1, ...]
	UData                    []float64 `json:"u_data"`
	VTData                   []float64 `json:"vt_data"`
	DocumentEmbeddingsData   []float64 `json:"document_embeddings_data"`
	NormalizedEmbeddingsData []float64 `json:"normalized_embeddings_data"`

	// Dimensions
	NumTerms  int    `json:"num_terms"`
	NumDocs   int    `json:"num_docs"`
	UDims     [2]int `json:"u_dims"`
	VTDims    [2]int `json:"vt_dims"`
	EmbedDims [2]int `json:"embed_dims"`
}

// LSAModel menyimpan model LSA yang sudah di-preprocess
// Model ini digunakan untuk query similarity saat runtime
type LSAModel struct {
	Data                 *PreprocessedLSAData
	U                    *mat.Dense
	VT                   *mat.Dense
	DocumentEmbeddings   *mat.Dense
	NormalizedEmbeddings *mat.Dense
	mu                   sync.RWMutex // Untuk thread-safe access
}

// LoadDataset membaca dataset dari mapper.json dan file txt
// basePath adalah path ke folder data (misalnya "../../data")
func LoadDataset(basePath string) ([]DocumentMetadata, []string, error) {
	// Baca mapper.json
	mapperPath := filepath.Join(basePath, "mapper.json")
	mapperData, err := os.ReadFile(mapperPath)
	if err != nil {
		return nil, nil, fmt.Errorf("gagal membaca mapper.json: %v", err)
	}

	// Parse JSON
	var mapper map[string]DocumentMetadata
	if err := json.Unmarshal(mapperData, &mapper); err != nil {
		return nil, nil, fmt.Errorf("gagal parse mapper.json: %v", err)
	}

	// Convert map ke slice dengan urutan yang konsisten
	ids := make([]string, 0, len(mapper))
	for id := range mapper {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	documents := make([]DocumentMetadata, 0, len(ids))
	texts := make([]string, 0, len(ids))

	// Baca setiap file txt
	for _, id := range ids {
		doc := mapper[id]
		doc.ID = id

		// Baca file txt
		txtPath := filepath.Join(basePath, doc.Txt)
		text, err := os.ReadFile(txtPath)
		if err != nil {
			// Skip dokumen jika file tidak ditemukan
			fmt.Printf("Warning: tidak dapat membaca file %s: %v\n", txtPath, err)
			continue
		}

		documents = append(documents, doc)
		texts = append(texts, string(text))
	}

	return documents, texts, nil
}

// PreprocessDataset melakukan preprocessing lengkap untuk LSA
// Langkah-langkah:
// 1. Build Term-Document Matrix
// 2. Hitung TF-IDF
// 3. Lakukan LSA dengan SVD
// 4. Simpan hasil preprocessing
func PreprocessDataset(documents []DocumentMetadata, texts []string, k int, basePath string) (*PreprocessedLSAData, error) {
	if len(documents) != len(texts) {
		return nil, fmt.Errorf("jumlah dokumen dan teks tidak sama")
	}

	if len(texts) == 0 {
		return nil, fmt.Errorf("tidak ada dokumen untuk diproses")
	}

	fmt.Printf("Memulai preprocessing %d dokumen...\n", len(texts))

	// 1. Build Term-Document Matrix
	fmt.Println("1. Membangun Term-Document Matrix...")
	tdm, err := BuildTermDocumentMatrix(texts)
	if err != nil {
		return nil, fmt.Errorf("gagal membangun term-document matrix: %v", err)
	}
	fmt.Printf("   ✓ Term-Document Matrix: %d terms x %d documents\n", len(tdm.Terms), len(documents))

	// 2. Hitung TF-IDF
	fmt.Println("2. Menghitung TF-IDF...")
	idf := CalculateIDF(tdm.Matrix)
	tfidf := tdm.GetTFIDFMatrix()
	fmt.Printf("   ✓ TF-IDF Matrix: %d terms x %d documents\n", len(tdm.Terms), len(documents))

	// 3. Lakukan LSA
	fmt.Printf("3. Melakukan LSA dengan k=%d...\n", k)
	lsa, err := PerformLSA(tfidf, k)
	if err != nil {
		return nil, fmt.Errorf("gagal melakukan LSA: %v", err)
	}
	fmt.Printf("   ✓ LSA selesai\n")

	// 4. Konversi ke PreprocessedLSAData
	fmt.Println("4. Menyimpan hasil preprocessing...")
	preprocessed := &PreprocessedLSAData{
		Documents:    documents,
		Terms:        tdm.Terms,
		TermIndex:    tdm.TermIndex,
		K:            lsa.K,
		SingularVals: lsa.SingularVals,
		IDF:          idf,
		NumTerms:     len(tdm.Terms),
		NumDocs:      len(documents),
	}

	// Convert matrices ke flat arrays
	uRows, uCols := lsa.U.Dims()
	preprocessed.UDims = [2]int{uRows, uCols}
	preprocessed.UData = make([]float64, uRows*uCols)
	for i := 0; i < uRows; i++ {
		for j := 0; j < uCols; j++ {
			preprocessed.UData[i*uCols+j] = lsa.U.At(i, j)
		}
	}

	vtRows, vtCols := lsa.VT.Dims()
	preprocessed.VTDims = [2]int{vtRows, vtCols}
	preprocessed.VTData = make([]float64, vtRows*vtCols)
	for i := 0; i < vtRows; i++ {
		for j := 0; j < vtCols; j++ {
			preprocessed.VTData[i*vtCols+j] = lsa.VT.At(i, j)
		}
	}

	embedRows, embedCols := lsa.NormalizedEmbeddings.Dims()
	preprocessed.EmbedDims = [2]int{embedRows, embedCols}
	preprocessed.DocumentEmbeddingsData = make([]float64, embedRows*embedCols)
	preprocessed.NormalizedEmbeddingsData = make([]float64, embedRows*embedCols)

	for i := 0; i < embedRows; i++ {
		for j := 0; j < embedCols; j++ {
			preprocessed.DocumentEmbeddingsData[i*embedCols+j] = lsa.DocumentEmbeddings.At(i, j)
			preprocessed.NormalizedEmbeddingsData[i*embedCols+j] = lsa.NormalizedEmbeddings.At(i, j)
		}
	}

	fmt.Println("   ✓ Preprocessing selesai!")
	return preprocessed, nil
}

// SavePreprocessedData menyimpan hasil preprocessing ke file JSON
func SavePreprocessedData(data *PreprocessedLSAData, filePath string) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal mengkonversi ke JSON: %v", err)
	}

	if err := os.WriteFile(filePath, jsonData, 0644); err != nil {
		return fmt.Errorf("gagal menyimpan file: %v", err)
	}

	fmt.Printf("Hasil preprocessing disimpan ke: %s\n", filePath)
	return nil
}

// LoadPreprocessedData memuat hasil preprocessing dari file JSON
func LoadPreprocessedData(filePath string) (*PreprocessedLSAData, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca file: %v", err)
	}

	var preprocessed PreprocessedLSAData
	if err := json.Unmarshal(data, &preprocessed); err != nil {
		return nil, fmt.Errorf("gagal parse JSON: %v", err)
	}

	return &preprocessed, nil
}

// NewLSAModel membuat LSAModel dari PreprocessedLSAData
// Model ini siap digunakan untuk query similarity
func NewLSAModel(data *PreprocessedLSAData) (*LSAModel, error) {
	// Reconstruct matrices dari flat arrays
	U := mat.NewDense(data.UDims[0], data.UDims[1], data.UData)
	VT := mat.NewDense(data.VTDims[0], data.VTDims[1], data.VTData)
	DocumentEmbeddings := mat.NewDense(data.EmbedDims[0], data.EmbedDims[1], data.DocumentEmbeddingsData)
	NormalizedEmbeddings := mat.NewDense(data.EmbedDims[0], data.EmbedDims[1], data.NormalizedEmbeddingsData)

	return &LSAModel{
		Data:                 data,
		U:                    U,
		VT:                   VT,
		DocumentEmbeddings:   DocumentEmbeddings,
		NormalizedEmbeddings: NormalizedEmbeddings,
	}, nil
}

// FindSimilarDocuments mencari dokumen-dokumen paling similar dengan query document
// Thread-safe method
func (model *LSAModel) FindSimilarDocuments(queryDocIdx int, topK int) ([]int, []float64, error) {
	model.mu.RLock()
	defer model.mu.RUnlock()

	rows, _ := model.NormalizedEmbeddings.Dims()
	if queryDocIdx < 0 || queryDocIdx >= rows {
		return nil, nil, fmt.Errorf("queryDocIdx di luar range: %d (total dokumen: %d)", queryDocIdx, rows)
	}

	// Extract query document embedding
	queryData := make([]float64, model.Data.K)
	for j := 0; j < model.Data.K; j++ {
		queryData[j] = model.NormalizedEmbeddings.At(queryDocIdx, j)
	}
	queryVec := mat.NewVecDense(model.Data.K, queryData)

	// Hitung similarity dengan setiap dokumen
	similarities := make([]float64, rows)
	for i := 0; i < rows; i++ {
		// Extract document i embedding
		docData := make([]float64, model.Data.K)
		for j := 0; j < model.Data.K; j++ {
			docData[j] = model.NormalizedEmbeddings.At(i, j)
		}
		docVec := mat.NewVecDense(model.Data.K, docData)

		// Hitung cosine similarity
		similarities[i] = CosineSimilarity(queryVec, docVec)
	}

	// Buat slice indices untuk sorting
	indices := make([]int, len(similarities))
	for i := range indices {
		indices[i] = i
	}

	// Sort indices berdasarkan similarity (descending)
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
		// Skip query document sendiri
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

// GetDocumentByIndex mendapatkan metadata dokumen berdasarkan index
func (model *LSAModel) GetDocumentByIndex(idx int) (*DocumentMetadata, error) {
	model.mu.RLock()
	defer model.mu.RUnlock()

	if idx < 0 || idx >= len(model.Data.Documents) {
		return nil, fmt.Errorf("index di luar range: %d", idx)
	}

	return &model.Data.Documents[idx], nil
}

// GetDocumentByID mendapatkan metadata dokumen berdasarkan ID
func (model *LSAModel) GetDocumentByID(id string) (*DocumentMetadata, int, error) {
	model.mu.RLock()
	defer model.mu.RUnlock()

	for i, doc := range model.Data.Documents {
		if doc.ID == id {
			return &doc, i, nil
		}
	}

	return nil, -1, fmt.Errorf("dokumen dengan ID %s tidak ditemukan", id)
}

// InitializeLSAModel melakukan inisialisasi model LSA
// Jika file preprocessing sudah ada, load dari file
// Jika belum, lakukan preprocessing dan simpan hasilnya
func InitializeLSAModel(dataPath string, preprocessedPath string, k int) (*LSAModel, error) {
	// Cek apakah file preprocessing sudah ada
	if _, err := os.Stat(preprocessedPath); err == nil {
		fmt.Printf("File preprocessing ditemukan: %s\n", preprocessedPath)
		fmt.Println("Memuat hasil preprocessing...")

		data, err := LoadPreprocessedData(preprocessedPath)
		if err != nil {
			return nil, fmt.Errorf("gagal memuat preprocessing: %v", err)
		}

		model, err := NewLSAModel(data)
		if err != nil {
			return nil, fmt.Errorf("gagal membuat model: %v", err)
		}

		fmt.Printf("Model LSA berhasil dimuat: %d dokumen, %d terms, k=%d\n",
			len(data.Documents), data.NumTerms, data.K)
		return model, nil
	}

	// Jika file tidak ada, lakukan preprocessing
	fmt.Println("File preprocessing tidak ditemukan. Memulai preprocessing...")

	documents, texts, err := LoadDataset(dataPath)
	if err != nil {
		return nil, fmt.Errorf("gagal memuat dataset: %v", err)
	}

	preprocessed, err := PreprocessDataset(documents, texts, k, dataPath)
	if err != nil {
		return nil, fmt.Errorf("gagal preprocessing: %v", err)
	}

	// Simpan hasil preprocessing
	if err := SavePreprocessedData(preprocessed, preprocessedPath); err != nil {
		fmt.Printf("Warning: gagal menyimpan preprocessing: %v\n", err)
	}

	model, err := NewLSAModel(preprocessed)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat model: %v", err)
	}

	fmt.Printf("Model LSA berhasil dibuat: %d dokumen, %d terms, k=%d\n",
		len(preprocessed.Documents), preprocessed.NumTerms, preprocessed.K)
	return model, nil
}

func (model *LSAModel) FindSimilarDocumentsByContent(text string, topK int) ([]int, []float64, error) {
	model.mu.RLock()
	defer model.mu.RUnlock()

	tokens := ProcessDocument(text)
	
	q := mat.NewVecDense(model.Data.NumTerms, nil)
	
	termCounts := make(map[int]float64)
	totalTerms := 0.0
	
	
	for _, token := range tokens {
		if idx, ok := model.Data.TermIndex[token]; ok {
			termCounts[idx]++
			totalTerms++
		}
	}

	if totalTerms > 0 {
		for idx, count := range termCounts {
			tf := count / totalTerms
			var idfVal float64
			if idx < len(model.Data.IDF) {
				idfVal = model.Data.IDF[idx]
			}
			q.SetVec(idx, tf*idfVal)
		}
	} else {
		return []int{}, []float64{}, nil 
	}

	
	k := model.Data.K
	projected := mat.NewVecDense(k, nil)

	temp := mat.NewVecDense(k, nil)
	for j := 0; j < k; j++ {
		sum := 0.0
		for i := 0; i < model.Data.NumTerms; i++ {
			if val := q.AtVec(i); val > 0 {
				sum += val * model.U.At(i, j)
			}
		}
		temp.SetVec(j, sum)
	}

	for j := 0; j < k; j++ {
		sigma := model.Data.SingularVals[j]
		if sigma > 1e-10 {
			projected.SetVec(j, temp.AtVec(j) / sigma)
		} else {
			projected.SetVec(j, 0)
		}
	}
	
	_, cols := model.VT.Dims() 
	similarities := make([]float64, cols)
	
	for i := 0; i < cols; i++ {
		docData := make([]float64, model.Data.K)
		for j := 0; j < model.Data.K; j++ {
			docData[j] = model.VT.At(j, i)
		}
		docVec := mat.NewVecDense(model.Data.K, docData)
		similarities[i] = CosineSimilarity(projected, docVec)
	}
	indices := make([]int, len(similarities))
	for i := range indices {
		indices[i] = i
	}

	for i := 0; i < len(indices)-1; i++ {
		for j := i + 1; j < len(indices); j++ {
			if similarities[indices[i]] < similarities[indices[j]] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}

	// Return topK
	resultIndices := make([]int, 0, topK)
	resultScores := make([]float64, 0, topK)

	count := 0
	for _, idx := range indices {
		resultIndices = append(resultIndices, idx)
		resultScores = append(resultScores, similarities[idx])
		count++
		if count >= topK {
			break
		}
	}

	return resultIndices, resultScores, nil
}
