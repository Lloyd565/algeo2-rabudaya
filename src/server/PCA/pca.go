package pca

import (
	"eigen-pustaka/utils"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io/ioutil"
	"math"
	"os"
	"path/filepath"
	"sort"

	"gonum.org/v1/gonum/mat"
)

// PCAResult menyimpan
type PCAResult struct {
	Uk            *mat.Dense
	Mean          *mat.VecDense
	SingularVals  []float64
	K             int
	Height, Width int
	FileMapping   []string // File mapping: index -> filename
	Coefficients  []*mat.VecDense
}

// Konversi gambar RGBA ke grayscale
func ImageToGrayscale(img image.Image) [][]float64 {
	bounds := img.Bounds()
	height := bounds.Dy()
	width := bounds.Dx()

	grayscale := make([][]float64, height)
	for i := 0; i < height; i++ {
		grayscale[i] = make([]float64, width)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
			// RGBA 16 bit, kita ubah ke RGB 8 bit
			r8 := float64(r >> 8)
			g8 := float64(g >> 8)
			b8 := float64(b >> 8)
			intensity := 0.2126*r8 + 0.7152*g8 + 0.0722*b8
			grayscale[y][x] = intensity
		}
	}
	return grayscale
}

// Konversi matriks gambar grayscale menjadi vektor kolom
func ImageToVector(grayscale [][]float64) *mat.VecDense {
	if len(grayscale) == 0 {
		return mat.NewVecDense(0, nil)
	}
	height := len(grayscale)
	width := len(grayscale[0])
	vectorSize := height * width
	data := make([]float64, vectorSize)
	idx := 0
	for j := 0; j < width; j++ {
		for i := 0; i < height; i++ {
			data[idx] = grayscale[i][j]
			idx++
		}
	}
	return mat.NewVecDense(vectorSize, data)
}

// Hitung rata-rata vektor
func CalculateMean(vectors []*mat.VecDense) *mat.VecDense {
	if len(vectors) == 0 {
		return mat.NewVecDense(0, nil)
	}
	N := len(vectors)
	dim := vectors[0].Len()
	mean := mat.NewVecDense(dim, nil)
	for _, vec := range vectors {
		mean.AddVec(mean, vec)
	}
	mean.ScaleVec(1.0/float64(N), mean)
	return mean
}

// Normalisasi vektor
func NormalizeVectors(vectors []*mat.VecDense, mean *mat.VecDense) []*mat.VecDense {
	normalized := make([]*mat.VecDense, len(vectors))
	for i, vec := range vectors {
		n := vec.Len()
		out := mat.NewVecDense(n, nil)
		var sq float64
		for j := 0; j < n; j++ {
			diff := vec.AtVec(j) - mean.AtVec(j)
			sq += diff * diff
		}
		stdVal := math.Sqrt(sq / float64(n))
		if stdVal < 1e-12 {
			stdVal = 1e-12
		}
		// Normalisasi: (x - mean[j]) / std
		for j := 0; j < n; j++ {
			out.SetVec(j, (vec.AtVec(j)-mean.AtVec(j))/stdVal)
		}
		normalized[i] = out
	}
	return normalized
}

func ProcPCA(vectors []*mat.VecDense, k int, height, width int) (*PCAResult, error) {
	if len(vectors) == 0 {
		return nil, fmt.Errorf("no vectors provided")
	}
	N := len(vectors)
	dim := vectors[0].Len()

	// 1. Hitung mean
	mean := CalculateMean(vectors)
	// 2. Normalisasi
	normalized := NormalizeVectors(vectors, mean)
	// 3. Buat matriks X
	X := mat.NewDense(dim, N, nil)
	for i := 0; i < N; i++ {
		X.SetCol(i, normalized[i].RawVector().Data)
	}
	// 4. SVD
	U, singularVals, _ := utils.SVD(X)
	// 5. Pilih k principal components teratas (kolom-kolom dari U)
	if k <= 0 {
		k = int(math.Min(100.0, math.Min(float64(dim), float64(N))))
	}
	if k > len(singularVals) {
		k = len(singularVals)
	}
	if k > dim {
		k = dim
	}
	if k > N {
		k = N
	}
	// Ekstrak k kolom pertama dari U
	Uk := mat.NewDense(dim, k, nil)
	for i := 0; i < dim; i++ {
		for j := 0; j < k; j++ {
			Uk.Set(i, j, U.At(i, j))
		}
	}
	// 6. Hitung koefisien
	coefficients := make([]*mat.VecDense, N)
	UkT := Uk.T()
	for i := 0; i < N; i++ {
		var ci mat.VecDense
		ci.MulVec(UkT, normalized[i])
		// Buat copy karena ci adalah local variable
		ciCopy := mat.NewVecDense(ci.Len(), nil)
		ciCopy.CopyVec(&ci)
		coefficients[i] = ciCopy
	}

	return &PCAResult{
		Uk:           Uk,
		Mean:         mean,
		SingularVals: singularVals[:k],
		K:            k,
		Height:       height,
		Width:        width,
		Coefficients: coefficients,
	}, nil
}

func LoadImage(filePath string) (image.Image, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("error decoding image: %v", err)
	}
	return img, nil
}

func LoadImageDataset(dirPath string) ([]*mat.VecDense, []string, int, int, error) {
	var vectors []*mat.VecDense
	var filePaths []string
	var height, width int

	files, err := ioutil.ReadDir(dirPath)
	if err != nil {
		return nil, nil, 0, 0, fmt.Errorf("error reading directory: %v", err)
	}
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		ext := filepath.Ext(file.Name())
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".bmp" && ext != ".gif" {
			continue
		}
		filePath := filepath.Join(dirPath, file.Name())
		img, err := LoadImage(filePath)
		if err != nil {
			fmt.Printf("Warning: Error loading image %s: %v\n", filePath, err)
			continue
		}
		grayscale := ImageToGrayscale(img)
		if height == 0 && width == 0 {
			height = len(grayscale)
			if height > 0 {
				width = len(grayscale[0])
			}
		}
		vector := ImageToVector(grayscale)
		vectors = append(vectors, vector)
		filePaths = append(filePaths, filePath)
		fmt.Printf("Loaded image %d: %s (%d x %d)\n", len(vectors), file.Name(), height, width)
	}
	if len(vectors) == 0 {
		return nil, nil, 0, 0, fmt.Errorf("no valid images found in directory")
	}
	return vectors, filePaths, height, width, nil
}

func (pca *PCAResult) QueryImageFile(queryImagePath string, topK int) ([]int, []float64, error) {
	img, err := LoadImage(queryImagePath)
	if err != nil {
		return nil, nil, fmt.Errorf("error loading query image: %v", err)
	}
	grayscale := ImageToGrayscale(img)
	if len(grayscale) != pca.Height || (len(grayscale) > 0 && len(grayscale[0]) != pca.Width) {
		return nil, nil, fmt.Errorf("query image dimensions (%d x %d) don't match dataset dimensions (%d x %d)",
			len(grayscale), len(grayscale[0]), pca.Height, pca.Width)
	}
	queryVector := ImageToVector(grayscale)
	indices, distances := pca.QueryImage(queryVector, topK)
	return indices, distances, nil
}

func NormalizeSingleVector(vec *mat.VecDense, mean *mat.VecDense) *mat.VecDense {
	n := vec.Len()
	out := mat.NewVecDense(n, nil)
	var sq float64
	for j := 0; j < n; j++ {
		diff := vec.AtVec(j) - mean.AtVec(j)
		sq += diff * diff
	}
	stdVal := math.Sqrt(sq / float64(n))
	if stdVal < 1e-12 {
		stdVal = 1e-12
	}
	for j := 0; j < n; j++ {
		out.SetVec(j, (vec.AtVec(j)-mean.AtVec(j))/stdVal)
	}
	return out
}

func (pca *PCAResult) QueryImage(queryVector *mat.VecDense, topK int) ([]int, []float64) {
	normalizedQuery := NormalizeSingleVector(queryVector, pca.Mean)
	UkT := pca.Uk.T()
	var cq mat.VecDense
	cq.MulVec(UkT, normalizedQuery)

	distances := make([]float64, len(pca.Coefficients))
	for i, ci := range pca.Coefficients {
		// di = ||cq - ci||2
		var diff mat.VecDense
		diff.SubVec(&cq, ci)
		distances[i] = mat.Norm(&diff, 2)
	}
	type distPair struct {
		idx      int
		distance float64
	}
	pairs := make([]distPair, len(distances))
	for i, d := range distances {
		pairs[i] = distPair{idx: i, distance: d}
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].distance < pairs[j].distance
	})
	if topK > len(pairs) {
		topK = len(pairs)
	}
	indices := make([]int, topK)
	topDistances := make([]float64, topK)
	for i := 0; i < topK; i++ {
		indices[i] = pairs[i].idx
		topDistances[i] = pairs[i].distance
	}
	return indices, topDistances
}

func (pca *PCAResult) PrintPCAResult() {
	fmt.Printf("PCA Result (k=%d):\n", pca.K)
	fmt.Printf("Image dimensions: %d x %d\n", pca.Height, pca.Width)
	fmt.Printf("Vector dimensions: %d\n", pca.Mean.Len())
	fmt.Printf("Number of images: %d\n", len(pca.Coefficients))
	fmt.Printf("Top 10 Singular Values: ")
	for i, sv := range pca.SingularVals {
		if i < 10 {
			fmt.Printf("%.6f ", sv)
		}
	}
	if len(pca.SingularVals) > 10 {
		fmt.Printf("... (total: %d)", len(pca.SingularVals))
	}
	fmt.Println()
	rows, cols := pca.Uk.Dims()
	fmt.Printf("U_k dimensions: %d x %d\n", rows, cols)
}

// TAMBAHAN BUAT PREPROCESSING
type PCAData struct {
	FileMapping      []string    `json:"file_mapping"`
	SingularVals     []float64   `json:"singular_vals"`
	K                int         `json:"k"`
	Height           int         `json:"height"`
	Width            int         `json:"width"`
	UkData           [][]float64 `json:"uk_data"`
	MeanData         []float64   `json:"mean_data"`
	CoefficientsData [][]float64 `json:"coefficients_data"`
}

func SavePCAResult(result *PCAResult, fileMapping []string, filename string) error {
	pcaData := PCAData{
		FileMapping:  make([]string, len(fileMapping)),
		SingularVals: result.SingularVals,
		K:            result.K,
		Height:       result.Height,
		Width:        result.Width,
	}
	for i, filePath := range fileMapping {
		pcaData.FileMapping[i] = filepath.Base(filePath)
	}
	rows, cols := result.Uk.Dims()
	pcaData.UkData = make([][]float64, rows)
	for i := 0; i < rows; i++ {
		pcaData.UkData[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			pcaData.UkData[i][j] = result.Uk.At(i, j)
		}
	}
	pcaData.MeanData = make([]float64, result.Mean.Len())
	for i := 0; i < result.Mean.Len(); i++ {
		pcaData.MeanData[i] = result.Mean.AtVec(i)
	}
	pcaData.CoefficientsData = make([][]float64, len(result.Coefficients))
	for i, coeff := range result.Coefficients {
		pcaData.CoefficientsData[i] = make([]float64, coeff.Len())
		for j := 0; j < coeff.Len(); j++ {
			pcaData.CoefficientsData[i][j] = coeff.AtVec(j)
		}
	}

	jsonData, err := json.MarshalIndent(pcaData, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling JSON: %v", err)
	}
	jsonFile := filename + ".json"
	err = ioutil.WriteFile(jsonFile, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("error writing JSON file: %v", err)
	}
	// Coba optimalisasi
	binaryFile := filename + ".gob"
	file, err := os.Create(binaryFile)
	if err != nil {
		return fmt.Errorf("error creating binary file: %v", err)
	}
	defer file.Close()
	encoder := gob.NewEncoder(file)
	err = encoder.Encode(pcaData)
	if err != nil {
		return fmt.Errorf("error encoding binary data: %v", err)
	}
	fmt.Printf("  → Disimpan ke: %s (JSON)\n", jsonFile)
	fmt.Printf("  → Disimpan ke: %s (Binary)\n", binaryFile)

	return nil
}

func LoadPCAResult(binaryFile string) (*PCAResult, []string, error) {
	file, err := os.Open(binaryFile)
	if err != nil {
		return nil, nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()
	var pcaData PCAData
	decoder := gob.NewDecoder(file)
	err = decoder.Decode(&pcaData)
	if err != nil {
		return nil, nil, fmt.Errorf("error decoding data: %v", err)
	}
	rows := len(pcaData.UkData)
	k := pcaData.K
	ukData := make([]float64, 0, rows*k)
	for i := 0; i < rows; i++ {
		ukData = append(ukData, pcaData.UkData[i]...)
	}
	Uk := mat.NewDense(rows, k, ukData)
	Mean := mat.NewVecDense(len(pcaData.MeanData), pcaData.MeanData)
	coefficients := make([]*mat.VecDense, len(pcaData.CoefficientsData))
	for i, coeffData := range pcaData.CoefficientsData {
		coefficients[i] = mat.NewVecDense(len(coeffData), coeffData)
	}
	pcaResult := &PCAResult{
		Uk:           Uk,
		Mean:         Mean,
		SingularVals: pcaData.SingularVals,
		K:            k,
		Height:       pcaData.Height,
		Width:        pcaData.Width,
		FileMapping:  pcaData.FileMapping,
		Coefficients: coefficients,
	}
	return pcaResult, pcaData.FileMapping, nil
}

// Buat yang di pca_main.go
func ProcessImageDataset(dirPath string, k int, outputFile string) error {
	fmt.Println("=== Processing Image Dataset with PCA ===")
	fmt.Println()
	fmt.Printf("Loading images from: %s\n", dirPath)
	vectors, filePaths, height, width, err := LoadImageDataset(dirPath)
	if err != nil {
		return fmt.Errorf("error loading dataset: %v", err)
	}
	fmt.Printf("Loaded %d images (%d x %d pixels each)\n", len(vectors), height, width)
	fmt.Println()
	if k <= 0 {
		k = int(math.Min(100.0, math.Min(float64(height*width), float64(len(vectors)))))
	}
	if k > len(vectors) {
		k = len(vectors)
	}
	fmt.Printf("Using k = %d principal components\n", k)
	fmt.Println()
	fmt.Println("Performing PCA (SVD calculation)...")
	pcaResult, err := ProcPCA(vectors, k, height, width)
	if err != nil {
		return fmt.Errorf("error performing PCA: %v", err)
	}
	fmt.Printf("PCA completed (k=%d)\n", k)
	fmt.Println()
	fmt.Println("=== PCA Results ===")
	pcaResult.PrintPCAResult()
	fmt.Println()
	fmt.Println("=== Saving PCA Results ===")
	err = SavePCAResult(pcaResult, filePaths, outputFile)
	if err != nil {
		return fmt.Errorf("error saving results: %v", err)
	}
	fmt.Println("PCA results saved successfully!")
	fmt.Println()
	fmt.Println("=== Processing Complete ===")
	return nil
}
