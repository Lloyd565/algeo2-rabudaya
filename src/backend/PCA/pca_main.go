package backend

import (
	"fmt"
	"os"
)

// go run .\matrix_utils.go .\pca.go .\pca_main.go process ..\..\data\covers\ <k> hasil
// go run .\matrix_utils.go .\pca.go .\pca_main.go query .\pca50.gob ..\..\data\covers\100.jpg 3

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run pca.go pca_main.go <command>")
		fmt.Println("Commands:")
		fmt.Println("  process <image_dir> <k> <output_file>")
		fmt.Println("  query <pca_file.gob> <query_image> <top_k>")
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println("  go run pca.go pca_main.go process ../../data/covers 100 pca_results")
		return
	}
	command := os.Args[1]
	switch command {
	case "process":
		if len(os.Args) < 5 {
			fmt.Println("Usage: process <image_dir> <k> <output_file>")
			fmt.Println("Example: process ../../data/covers 100 pca_results")
			return
		}
		dirPath := os.Args[2]
		k := parseInt(os.Args[3])
		outputFile := os.Args[4]

		err := ProcessImageDataset(dirPath, k, outputFile)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}

	case "query":
		if len(os.Args) < 5 {
			fmt.Println("Usage: query <pca_file.gob> <query_image> <top_k>")
			fmt.Println("Example: query pca_results.gob query.jpg 5")
			return
		}
		pcaFile := os.Args[2]
		queryImage := os.Args[3]
		topK := parseInt(os.Args[4])
		pcaResult, fileMapping, err := LoadPCAResult(pcaFile)
		if err != nil {
			fmt.Printf("Error loading PCA results: %v\n", err)
			os.Exit(1)
		}
		indices, distances, err := pcaResult.QueryImageFile(queryImage, topK)
		if err != nil {
			fmt.Printf("Error querying image: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\n=== Top %d Most Similar Images ===\n", topK)
		for i, idx := range indices {
			fmt.Printf("%d. %s (distance: %.4f)\n", i+1, fileMapping[idx], distances[i])
		}
	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Use 'process' or 'query'")
		os.Exit(1)
	}
}

func parseInt(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}
