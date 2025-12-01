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

	backend "github.com/IRK-23/algeo2-rabudaya/src/backend/pca"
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

var (
	DataDir        = "../../data"
	defaultImgDir  = filepath.Join(DataDir, "covers")
	defaultPCAOut  = filepath.Join(DataDir, "pca_cache", "pca_results")
	defaultK       = 50
	defaultTopK    = 20
	Books          []Book
	cachedPCA      *backend.PCAResult
	cachedMapping  []string
	defaultDataURL = "/api/data/covers"
)

// error handling
func main() {
	loadData()
	if err := initializePCA(); err != nil {
		log.Fatal("failed to initialize PCA:", err)
	}

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/api/books", HandleGetBooks)
	r.GET("/api/books/:id", HandleGetBook)
	r.POST("/api/pca", HandleQueryPCA)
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
	if err := backend.ProcessImageDataset(defaultImgDir, defaultK, defaultPCAOut); err != nil {
		return fmt.Errorf("processing PCA dataset: %w", err)
	}
	result, mapping, err := backend.LoadPCAResult(defaultPCAOut + ".gob")
	if err != nil {
		return fmt.Errorf("loading PCA result: %w", err)
	}
	cachedPCA = result
	cachedMapping = mapping
	fmt.Printf("PCA ready with %d reference images\n", len(cachedMapping))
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
	for id, entry := range mapper {
		Books = append(Books, Book{
			ID:    id,
			Title: entry.Title,
			Cover: "http://localhost:8080/api/data/" + entry.Cover,
			Txt:   "http://localhost:8080/api/data/" + entry.Txt,
		})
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
			c.JSON(http.StatusOK, gin.H{
				"book":            b,
				"recommendations": []Book{},
			})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}

func HandleQueryPCA(c *gin.Context) {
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
	indices, distances, err := cachedPCA.QueryImageFile(tempFile.Name(), topK)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	matches := make([]PCAMatch, len(indices))
	for i, idx := range indices {
		filename := cachedMapping[idx]
		matches[i] = PCAMatch{
			Filename: filename,
			ImageURL: fmt.Sprintf("%s/%s", defaultDataURL, filename),
			Distance: distances[i],
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"matches": matches,
	})
}
