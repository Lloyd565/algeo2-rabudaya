package main

import (
	"eigen-pustaka/lsa"
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"os"
)

func main() {
	dataPath := flag.String("data", "../../data", "Path to data folder")
	preprocessedPath := flag.String("preprocessed", "../../data/preprocessed_lsa.json", "Path to preprocessed file")
	k := flag.Int("k", 100, "LSA dimensions (k)")
	queryFile := flag.String("query", "", "Path to query text file")
	queryText := flag.String("text", "", "Query text string")
	topK := flag.Int("top", 10, "Number of top results")
	flag.Parse()

	absDataPath, err := filepath.Abs(*dataPath)
	if err != nil {
		log.Fatalf("Failed to resolve data path: %v", err)
	}

	absPreprocessedPath, err := filepath.Abs(*preprocessedPath)
	if err != nil {
		log.Fatalf("Failed to resolve preprocessed path: %v", err)
	}

	fmt.Println("Initializing LSA model...")
	model, err := lsa.InitializeLSAModel(absDataPath, absPreprocessedPath, *k)
	if err != nil {
		log.Fatalf("Failed to initialize model: %v", err)
	}

	var content string
	if *queryFile != "" {
		bytes, err := os.ReadFile(*queryFile)
		if err != nil {
			log.Fatalf("Failed to read query file: %v", err)
		}
		content = string(bytes)
	} else if *queryText != "" {
		content = *queryText
	} else {
		// Default query: take a snippet from the first book if available
		if len(model.Data.Documents) > 0 {
			firstDoc := model.Data.Documents[0]
			txtPath := filepath.Join(absDataPath, firstDoc.Txt)
			bytes, err := os.ReadFile(txtPath)
			if err == nil {
				content = string(bytes)
				if len(content) > 500 {
					content = content[:500]
				}
				fmt.Printf("Using snippet from first book (%s) as query.\n", firstDoc.Title)
			} else {
				content = "computer science algorithm"
			}
		} else {
			content = "computer science algorithm"
		}
	}

	fmt.Printf("Query text (first 100 chars): %s...\n", content[:min(len(content), 100)])

	// Debug: check tokens
	tokens := lsa.ProcessDocument(content)
	fmt.Printf("Query tokens: %d\n", len(tokens))
	found := 0
	for _, token := range tokens {
		if _, ok := model.Data.TermIndex[token]; ok {
			found++
		}
	}
	fmt.Printf("Tokens found in vocabulary: %d\n", found)

	indices, scores, err := model.FindSimilarDocumentsByContent(content, *topK)
	if err != nil {
		log.Fatalf("Failed to find similar documents: %v", err)
	}

	fmt.Println("\nResults:")
	for i, idx := range indices {
		doc := model.Data.Documents[idx]
		fmt.Printf("%d. [%.4f] %s (%s)\n", i+1, scores[i], doc.Title, doc.ID)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
