package main

import (
	"eigen-pustaka/LSA"
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"strconv"
	"strings"
)

// Program untuk menguji rekomendasi buku menggunakan LSA
// Program ini mempreprocess buku persis seperti yang dilakukan server,
// lalu menguji rekomendasi buku terkait

func main() {
	// Parse command line arguments
	dataPath := flag.String("data", "../../data", "Path ke folder data")
	preprocessedPath := flag.String("preprocessed", "../../data/preprocessed_lsa.json", "Path ke file hasil preprocessing")
	k := flag.Int("k", 100, "Jumlah dimensi untuk LSA (k)")
	bookID := flag.String("book-id", "", "ID buku untuk mencari rekomendasi (contoh: '38427')")
	bookIndex := flag.Int("book-index", -1, "Index buku untuk mencari rekomendasi (dimulai dari 0)")
	topK := flag.Int("top", 10, "Jumlah rekomendasi teratas yang ingin ditampilkan")
	listBooks := flag.Bool("list", false, "Tampilkan daftar semua buku dengan index dan ID")
	interactive := flag.Bool("interactive", false, "Mode interaktif untuk mencari rekomendasi beberapa buku")
	flag.Parse()

	// Resolve absolute paths
	absDataPath, err := filepath.Abs(*dataPath)
	if err != nil {
		log.Fatalf("Gagal resolve data path: %v", err)
	}

	absPreprocessedPath, err := filepath.Abs(*preprocessedPath)
	if err != nil {
		log.Fatalf("Gagal resolve preprocessed path: %v", err)
	}

	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("  TEST REKOMENDASI BUKU MENGGUNAKAN LSA (Latent Semantic Analysis)")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println()
	fmt.Printf("Data path: %s\n", absDataPath)
	fmt.Printf("Preprocessed path: %s\n", absPreprocessedPath)
	fmt.Printf("Dimensi LSA (k): %d\n", *k)
	fmt.Printf("Jumlah rekomendasi (top): %d\n", *topK)
	fmt.Println()

	// Inisialisasi model LSA (persis seperti server)
	// Fungsi ini akan:
	// 1. Cek apakah file preprocessing sudah ada
	// 2. Jika ada, load dari file (cepat)
	// 3. Jika belum, lakukan preprocessing dan simpan hasilnya
	fmt.Println("Memulai inisialisasi model LSA...")
	fmt.Println("(Ini akan mempreprocess buku-buku persis seperti yang dilakukan server)")
	fmt.Println()

	model, err := lsa.InitializeLSAModel(absDataPath, absPreprocessedPath, *k)
	if err != nil {
		log.Fatalf("Gagal inisialisasi model: %v", err)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("  MODEL LSA BERHASIL DIMUAT")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("Total dokumen (buku): %d\n", len(model.Data.Documents))
	fmt.Printf("Total terms (kata unik): %d\n", model.Data.NumTerms)
	fmt.Printf("Dimensi latent space (k): %d\n", model.Data.K)
	fmt.Println()

	// Mode list buku
	if *listBooks {
		printBookList(model)
		return
	}

	// Mode interaktif
	if *interactive {
		runInteractiveMode(model, *topK)
		return
	}

	// Mode single recommendation
	if *bookID != "" {
		testRecommendationByID(model, *bookID, *topK)
	} else if *bookIndex >= 0 {
		testRecommendationByIndex(model, *bookIndex, *topK)
	} else {
		// Default: test dengan buku pertama
		fmt.Println("Tidak ada buku yang ditentukan. Menggunakan buku pertama sebagai contoh...")
		fmt.Println()
		testRecommendationByIndex(model, 0, *topK)
	}
}

// printBookList menampilkan daftar semua buku dengan index dan ID
func printBookList(model *lsa.LSAModel) {
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("  DAFTAR SEMUA BUKU")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("Total buku: %d\n\n", len(model.Data.Documents))

	// Tampilkan dalam format tabel
	fmt.Printf("%-6s  %-15s  %s\n", "Index", "ID", "Judul")
	fmt.Println(strings.Repeat("-", 80))

	for i, doc := range model.Data.Documents {
		title := doc.Title
		if len(title) > 50 {
			title = title[:47] + "..."
		}
		fmt.Printf("%-6d  %-15s  %s\n", i, doc.ID, title)

		// Batasi output untuk tidak terlalu panjang
		if i >= 49 && i < len(model.Data.Documents)-1 {
			fmt.Printf("... (dan %d buku lainnya)\n", len(model.Data.Documents)-50)
			fmt.Printf("%-6d  %-15s  %s\n", len(model.Data.Documents)-1,
				model.Data.Documents[len(model.Data.Documents)-1].ID,
				model.Data.Documents[len(model.Data.Documents)-1].Title)
			break
		}
	}
	fmt.Println()
}

// testRecommendationByID menguji rekomendasi berdasarkan ID buku
func testRecommendationByID(model *lsa.LSAModel, bookID string, topK int) {
	_, idx, err := model.GetDocumentByID(bookID)
	if err != nil {
		log.Fatalf("Gagal menemukan buku dengan ID %s: %v", bookID, err)
	}

	testRecommendationByIndex(model, idx, topK)
}

// testRecommendationByIndex menguji rekomendasi berdasarkan index buku
func testRecommendationByIndex(model *lsa.LSAModel, bookIndex int, topK int) {
	if bookIndex < 0 || bookIndex >= len(model.Data.Documents) {
		log.Fatalf("Index buku di luar range: %d (range: 0-%d)",
			bookIndex, len(model.Data.Documents)-1)
	}

	queryDoc := model.Data.Documents[bookIndex]

	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("  REKOMENDASI BUKU")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println()
	fmt.Printf("Buku Query:")
	fmt.Printf("  Index: %d\n", bookIndex)
	fmt.Printf("  ID: %s\n", queryDoc.ID)
	fmt.Printf("  Judul: %s\n", queryDoc.Title)
	fmt.Println()

	fmt.Printf("Mencari %d buku paling serupa...\n", topK)
	fmt.Println()

	// Cari dokumen similar
	similarIndices, similarScores, err := model.FindSimilarDocuments(bookIndex, topK)
	if err != nil {
		log.Fatalf("Gagal mencari dokumen similar: %v", err)
	}

	if len(similarIndices) == 0 {
		fmt.Println("Tidak ada rekomendasi ditemukan.")
		return
	}

	// Tampilkan hasil
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("  HASIL REKOMENDASI (Top %d)\n", len(similarIndices))
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println()

	fmt.Printf("%-6s  %-15s  %-10s  %s\n", "Rank", "ID", "Similarity", "Judul")
	fmt.Println(strings.Repeat("-", 80))

	for i, idx := range similarIndices {
		doc := model.Data.Documents[idx]
		score := similarScores[i]

		title := doc.Title
		if len(title) > 45 {
			title = title[:42] + "..."
		}

		fmt.Printf("%-6d  %-15s  %-10.6f  %s\n", i+1, doc.ID, score, title)
	}

	fmt.Println()
	fmt.Printf("Similarity score berkisar antara 0 (tidak mirip) hingga 1 (sangat mirip)\n")
	fmt.Println()
}

// runInteractiveMode menjalankan mode interaktif
func runInteractiveMode(model *lsa.LSAModel, topK int) {
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("  MODE INTERAKTIF")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println()
	fmt.Println("Anda dapat mencari rekomendasi buku dengan:")
	fmt.Println("  - Mengetik ID buku (contoh: 38427)")
	fmt.Println("  - Mengetik index buku (contoh: #0 untuk index 0)")
	fmt.Println("  - Mengetik 'list' untuk melihat daftar buku")
	fmt.Println("  - Mengetik 'q' atau 'quit' untuk keluar")
	fmt.Println()

	for {
		fmt.Print("Masukkan ID/index buku (atau 'list' atau 'q'): ")

		var input string
		fmt.Scanln(&input)

		if input == "" {
			continue
		}

		if input == "q" || input == "quit" || input == "exit" {
			fmt.Println("Keluar dari mode interaktif.")
			break
		}

		if input == "list" {
			printBookList(model)
			continue
		}

		// Coba sebagai ID buku dulu
		var bookIdx int
		var err error
		_, bookIdx, err = model.GetDocumentByID(input)
		if err == nil {
			fmt.Println()
			testRecommendationByIndex(model, bookIdx, topK)
			fmt.Println()
			continue
		}

		// Coba sebagai index (dengan atau tanpa #)
		idxStr := input
		if len(idxStr) > 0 && idxStr[0] == '#' {
			idxStr = idxStr[1:]
		}

		bookIdx, err = strconv.Atoi(idxStr)
		if err == nil && bookIdx >= 0 && bookIdx < len(model.Data.Documents) {
			fmt.Println()
			testRecommendationByIndex(model, bookIdx, topK)
			fmt.Println()
			continue
		}

		fmt.Printf("Error: '%s' tidak valid. Masukkan ID buku, index (contoh: #0), 'list', atau 'q'.\n", input)
		fmt.Println()
	}
}
