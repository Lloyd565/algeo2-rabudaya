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

var (
	DataDir = "../../data"
	Books   []Book
)

// error handling
func main() {
	loadData()

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/api/books", HandleGetBooks)
	r.GET("/api/books/:id", HandleGetBook)
	r.Static("/api/data", DataDir)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to run server:", err)
	}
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

	if page < 1 { page = 1 }
	if limit < 1 { limit = 10 }

	start := (page - 1) * limit
	if start >= len(Books) {
		c.JSON(http.StatusOK, gin.H{
			"data": []Book{},
			"page": page,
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
		"data": Books[start:end],
		"page": page,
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
				"book": b,
				"recommendations": []Book{}, 
			})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}
