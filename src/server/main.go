package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"strings"
	"io"

	"eigen-pustaka/LSA"
	"eigen-pustaka/PCA"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// book data from mapper.json
type Book struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Cover string `json:"cover"`
	Txt   string `json:"txt"`
}

// mapper.json
type MapperEntry struct {
	Title string `json:"title"`
	Cover string `json:"cover"`
	Txt   string `json:"txt"`
}

type PCAMatch struct {
	Filename string  `json:"filename"`
	ImageURL string  `json:"image_url"`
	Distance float64 `json:"distance"`
}

type LSAMatch struct {
	BookID     string  `json:"book_id"`
	Title      string  `json:"title"`
	Cover      string  `json:"cover"`
	Similarity float64 `json:"similarity"`
}

var (
	DataDir        = getDataDir()
	defaultImgDir  = filepath.Join(DataDir, "covers")
	defaultPCAOut  = filepath.Join(DataDir, "pca_cache", "pca_results")
	defaultLSAOut  = filepath.Join(DataDir, "lsa_cache", "lsa_results.json")
	defaultK       = 100
	defaultTopK    = 5
	Books          []Book
	cachedPCA      *pca.PCAResult
	cachedMapping  []string
	cachedLSA      *lsa.LSAModel
	bookIDToIndex  map[string]int // Maps book ID to LSA document index
	coverToBook    map[string]Book // Maps cover filename to Book
	defaultDataURL = "http://103.179.56.132:8080/api/data/covers"
)

// error handling
func main() {
	loadData()
	if err := initializePCA(); err != nil {
		log.Fatal("failed to initialize PCA:", err)
	}
	if err := initializeLSA(); err != nil {
		log.Fatal("failed to initialize LSA:", err)
	}

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/api/books", HandleGetBooks)
	r.GET("/api/books/:id", HandleGetBook)
	r.GET("/api/search/title", HandleSearchByTitle)
	r.POST("/api/search/document", HandleSearchByDocument)
	r.POST("/api/pca", HandleQueryPCA)
	r.GET("/api/lsa/query", HandleQueryLSAByID)
	r.POST("/api/lsa/document", HandleQueryLSAByDocument)
	r.Static("/api/data", DataDir)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}

func initializePCA() error {
	fmt.Println("Preparing PCA dataset...")
	if err := os.MkdirAll(filepath.Dir(defaultPCAOut), 0o755); err != nil {
		return fmt.Errorf("creating PCA cache folder: %w", err)
	}
	if err := pca.ProcessImageDataset(defaultImgDir, defaultK, defaultPCAOut); err != nil {
		return fmt.Errorf("processing PCA dataset: %w", err)
	}
	result, mapping, err := pca.LoadPCAResult(defaultPCAOut + ".gob")
	if err != nil {
		return fmt.Errorf("loading PCA result: %w", err)
	}
	cachedPCA = result
	cachedMapping = mapping
	fmt.Printf("PCA ready with %d reference images\n", len(cachedMapping))
	return nil
}

func initializeLSA() error {
	fmt.Println("Preparing LSA dataset...")
	if err := os.MkdirAll(filepath.Dir(defaultLSAOut), 0o755); err != nil {
		return fmt.Errorf("creating LSA cache folder: %w", err)
	}

	// Check if preprocessed data exists
	if _, err := os.Stat(defaultLSAOut); os.IsNotExist(err) {
		// Preprocess dataset if it doesn't exist
		fmt.Println("LSA preprocessed data not found. Preprocessing dataset...")
		documents, texts, err := lsa.LoadDataset(DataDir)
		if err != nil {
			return fmt.Errorf("loading dataset: %w", err)
		}

		preprocessed, err := lsa.PreprocessDataset(documents, texts, defaultK, filepath.Dir(defaultLSAOut))
		if err != nil {
			return fmt.Errorf("preprocessing dataset: %w", err)
		}

		if err := lsa.SavePreprocessedData(preprocessed, defaultLSAOut); err != nil {
			return fmt.Errorf("saving preprocessed data: %w", err)
		}
		fmt.Println("LSA preprocessing complete.")
	}

	// Load preprocessed data
	preprocessed, err := lsa.LoadPreprocessedData(defaultLSAOut)
	if err != nil {
		return fmt.Errorf("loading preprocessed data: %w", err)
	}

	// Create LSA model
	model, err := lsa.NewLSAModel(preprocessed)
	if err != nil {
		return fmt.Errorf("creating LSA model: %w", err)
	}

	cachedLSA = model

	// Build book ID to index mapping
	bookIDToIndex = make(map[string]int)
	for i, doc := range preprocessed.Documents {
		bookIDToIndex[doc.ID] = i
	}

	fmt.Printf("LSA ready with %d documents\n", len(preprocessed.Documents))
	return nil
}
func loadData() {
	fmt.Println("Loading data from " + DataDir + "...")

	mapperPath := filepath.Join(DataDir, "mapper.json")
	file, err := os.Open(mapperPath)
	if err != nil {
		log.Fatal("Failed to open mapper.json: ", err)
	}
	defer file.Close()

	var mapper map[string]MapperEntry
	if err := json.NewDecoder(file).Decode(&mapper); err != nil {
		log.Fatal("Failed to decode mapper.json: ", err)
	}

	Books = []Book{}
	coverToBook = make(map[string]Book)
	for id, entry := range mapper {
		book := Book{
			ID:    id,
			Title: entry.Title,
			Cover: "http://103.179.56.132:8080/api/data/" + entry.Cover,
			Txt:   "http://103.179.56.132:8080/api/data/" + entry.Txt,
		}
		Books = append(Books, book)
		coverToBook[filepath.Base(entry.Cover)] = book
	}

	// sort books by id
	sort.Slice(Books, func(i, j int) bool {
		return Books[i].ID < Books[j].ID
	})

	fmt.Printf("Loaded %d books.\n", len(Books))
}

// HandleGetBooks returns
func HandleGetBooks(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("page_size", "10")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	start := (page - 1) * limit
	if start >= len(Books) {
		c.JSON(http.StatusOK, gin.H{
			"data":  []Book{},
			"page":  page,
			"limit": limit,
			"total": len(Books),
		})
		return
	}

	end := start + limit
	if end > len(Books) {
		end = len(Books)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  Books[start:end],
		"page":  page,
		"limit": limit,
		"total": len(Books),
	})
}

// HandleGetBook returns a single book
func HandleGetBook(c *gin.Context) {
	id := c.Param("id")
	for _, b := range Books {
		if b.ID == id {
			recommendations := []Book{}
			if cachedLSA != nil {
				if docIdx, exists := bookIDToIndex[id]; exists {
					indices, _, err := cachedLSA.FindSimilarDocuments(docIdx, 6) 
					if err == nil {
						for _, idx := range indices {
							if idx < len(cachedLSA.Data.Documents) {
								doc := cachedLSA.Data.Documents[idx]
								// Skip if same book
								if doc.ID == id {
									continue
								}
								for _, existingBook := range Books {
									if existingBook.ID == doc.ID {
										recommendations = append(recommendations, existingBook)
										break
									}
								}
							}
						}
					} else {
						fmt.Println("Error finding similar documents:", err)
					}
				}
			}

			c.JSON(http.StatusOK, gin.H{
				"book":            b,
				"recommendations": recommendations,
			})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}

// HandleSearchByTitle searches books by title
func HandleSearchByTitle(c *gin.Context) {
	start := time.Now()
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing query parameter"})
		return
	}

	queryLower := strings.ToLower(query)
	var results []Book

	for _, b := range Books {
		if strings.Contains(strings.ToLower(b.Title), queryLower) {
			results = append(results, b)
		}
	}

	duration := time.Since(start).Seconds()

	c.JSON(http.StatusOK, gin.H{
		"data":           results,
		"execution_time": duration,
	})
}

func HandleQueryPCA(c *gin.Context) {
	start := time.Now()
	if cachedPCA == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "PCA has not been initialized"})
		return
	}
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing image file"})
		return
	}
	topK := defaultTopK
	if topKStr := c.DefaultPostForm("top_k", fmt.Sprintf("%d", defaultTopK)); topKStr != "" {
		if parsed, parseErr := strconv.Atoi(topKStr); parseErr == nil && parsed > 0 {
			topK = parsed
		}
	}
	tempFile, err := os.CreateTemp("", "pca-query-*"+filepath.Ext(file.Filename))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create temp file"})
		return
	}
	defer func() {
		tempFile.Close()
		os.Remove(tempFile.Name())
	}()
	if err := c.SaveUploadedFile(file, tempFile.Name()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save uploaded file"})
		return
	}
	indices, _, err := cachedPCA.QueryImageFile(tempFile.Name(), topK)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	var results []Book
	for _, idx := range indices {
		filename := cachedMapping[idx]
		// filename from PCA mapping is just the basename usually
		if book, ok := coverToBook[filename]; ok {
			results = append(results, book)
		}
	}
	
	duration := time.Since(start).Seconds()

	c.JSON(http.StatusOK, gin.H{
		"data":           results,
		"execution_time": duration,
	})
}

// HandleQueryLSAByID queries LSA by book ID (GET endpoint)
func HandleQueryLSAByID(c *gin.Context) {
	if cachedLSA == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA has not been initialized"})
		return
	}

	bookID := c.Query("book_id")
	if bookID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing book_id parameter"})
		return
	}

	// Find document index for this book ID
	docIdx, exists := bookIDToIndex[bookID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found in LSA dataset"})
		return
	}

	topK := defaultTopK
	if topKStr := c.DefaultQuery("top_k", fmt.Sprintf("%d", defaultTopK)); topKStr != "" {
		if parsed, parseErr := strconv.Atoi(topKStr); parseErr == nil && parsed > 0 {
			topK = parsed
		}
	}

	// Query LSA
	indices, scores, err := cachedLSA.FindSimilarDocuments(docIdx, topK)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert to matches with book information
	matches := make([]LSAMatch, len(indices))
	for i, idx := range indices {
		if idx < len(cachedLSA.Data.Documents) {
			doc := cachedLSA.Data.Documents[idx]
			matches[i] = LSAMatch{
				BookID:     doc.ID,
				Title:      doc.Title,
				Cover:      "http://103.179.56.132:8080/api/data/" + doc.Cover,
				Similarity: scores[i],
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"matches": matches,
	})
}

// HandleQueryLSAByDocument queries LSA by uploading a document file (POST endpoint)
func HandleQueryLSAByDocument(c *gin.Context) {
	if cachedLSA == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA has not been initialized"})
		return
	}
	// Masi ga ngerti aku dan
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "Query by document upload not yet implemented. Use GET /api/lsa/query?book_id=<id>",
	})
}

// HandleSearchByDocument 
func HandleSearchByDocument(c *gin.Context) {
	start := time.Now()
	if cachedLSA == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LSA has not been initialized"})
		return
	}

	fileHeader, err := c.FormFile("document")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing document file"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer file.Close()

	// Read file content
	buf := new(strings.Builder)
	_, err = io.Copy(buf, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read uploaded file"})
		return
	}
	content := buf.String()

	// Query LSA
	indices, _, err := cachedLSA.FindSimilarDocumentsByContent(content, defaultTopK)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Map indices to Books
	var results []Book
	for _, idx := range indices {
		if idx < len(cachedLSA.Data.Documents) {
			doc := cachedLSA.Data.Documents[idx]
			// Find book in Books slice
			for _, b := range Books {
				if b.ID == doc.ID {
					results = append(results, b)
					break
				}
			}
		}
	}

	duration := time.Since(start).Seconds()

	c.JSON(http.StatusOK, gin.H{
		"data":           results,
		"execution_time": duration,
	})
} 

